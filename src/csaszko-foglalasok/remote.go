package main

// The app's own password, asked on every address: the Umbrel one (admin port, behind Umbrel's
// login) and the remote one for a Cloudflare Tunnel hostname. Password: scrypt hash in
// settings.remote (same format as the Node.js version). Session: signed cookie
// "<version>.<expiry>.<hmac>"; bumping the version logs out every device.
// Only the Umbrel address may create the first password or reset a forgotten one.

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	cookieName  = "csaszko_remote"
	sessionDays = 60
	msgWeak     = "Ezt a jelszót könnyű kitalálni. Válassz mást, például három szót egymás után."
)

func hashPassword(pw, salt string) string {
	k, err := scryptKey([]byte(pw), []byte(salt), 16384, 8, 1, 64)
	if err != nil {
		return ""
	}
	return hex.EncodeToString(k)
}

// setRemotePassword: callers hold mu.
func setRemotePassword(pw string) {
	salt := randHex(16)
	ver := 1
	if settings.Remote != nil {
		ver = settings.Remote.Ver + 1
	}
	settings.Remote = &Remote{Hash: hashPassword(pw, salt), Salt: salt, Ver: ver, SetAt: isoNow()}
	saveSettings()
}

func checkPassword(pw string) bool {
	mu.Lock()
	if !remoteEnabled() || pw == "" || len([]rune(pw)) > 200 {
		mu.Unlock()
		return false
	}
	salt, want := settings.Remote.Salt, settings.Remote.Hash
	mu.Unlock()
	a, _ := hex.DecodeString(hashPassword(pw, salt))
	b, _ := hex.DecodeString(want)
	return len(a) == len(b) && len(a) > 0 && subtle.ConstantTimeCompare(a, b) == 1
}

func sign(v string) string {
	m := hmac.New(sha256.New, []byte(settings.Secret+"|remote"))
	m.Write([]byte(v))
	return hex.EncodeToString(m.Sum(nil))
}

// makeSession: callers hold mu.
func makeSession() string {
	v := strconv.Itoa(settings.Remote.Ver) + "." + strconv.FormatInt(time.Now().UnixMilli()+sessionDays*86400000, 10)
	return v + "." + sign(v)
}

func validSession(r *http.Request) bool {
	mu.Lock()
	defer mu.Unlock()
	if !remoteEnabled() {
		return false
	}
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return false
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 3 {
		return false
	}
	v := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(sign(v))) {
		return false
	}
	ver, err1 := strconv.Atoi(parts[0])
	exp, err2 := strconv.ParseInt(parts[1], 10, 64)
	return err1 == nil && err2 == nil && ver == settings.Remote.Ver && exp > time.Now().UnixMilli()
}

func isHTTPS(r *http.Request) bool {
	return r.Header.Get("X-Forwarded-Proto") == "https" || strings.Contains(r.Header.Get("Cf-Visitor"), `"scheme":"https"`)
}

func sessionCookie(r *http.Request, value string, maxAge int) string {
	// Lax (not Strict): the session must survive opening the app from the link in a notification.
	// Cross-site writes are still blocked by the X-Csaszko header check.
	c := cookieName + "=" + value + "; Path=/; HttpOnly; SameSite=Lax; Max-Age=" + strconv.Itoa(maxAge)
	if isHTTPS(r) {
		c += "; Secure"
	}
	return c
}

var logins tryLimit

// failPause: a wrong password is answered this late (the tests turn it off).
var failPause = 600 * time.Millisecond

const deviceDays = 365

// deviceCookie marks a browser that knew the password once: it has its own limit on wrong tries, and
// Bence hears about browsers without it. Callers hold mu.
func deviceCookie(r *http.Request, id string) string {
	v := "eszkoz." + strconv.Itoa(settings.Remote.Ver) + "." + id + "." + strconv.FormatInt(time.Now().AddDate(0, 0, deviceDays).Unix(), 10)
	c := cookieName + "_eszkoz=" + v + "." + sign(v) + "; Path=/; HttpOnly; SameSite=Lax; Max-Age=" + strconv.Itoa(deviceDays*86400)
	if isHTTPS(r) {
		c += "; Secure"
	}
	return c
}

// knownDevice: the id in that cookie, or "".
func knownDevice(r *http.Request) string {
	c, err := r.Cookie(cookieName + "_eszkoz")
	if err != nil {
		return ""
	}
	p := strings.Split(c.Value, ".")
	mu.Lock()
	defer mu.Unlock()
	if len(p) != 5 || !remoteEnabled() || !hmac.Equal([]byte(p[4]), []byte(sign(strings.Join(p[:4], ".")))) {
		return ""
	}
	exp, err := strconv.ParseInt(p[3], 10, 64)
	if err != nil || exp < time.Now().Unix() || p[1] != strconv.Itoa(settings.Remote.Ver) {
		return ""
	}
	return p[2]
}

// newDeviceAlert tells Bence that somebody logged in from a browser never seen before.
func newDeviceAlert(country string) {
	mu.Lock()
	topic, link := settings.NtfyURL, settings.AdminURL
	mu.Unlock()
	if topic == "" {
		return
	}
	where := ""
	if len(country) == 2 && country != "XX" {
		where = " Ország: " + country + "."
	}
	ntfyPrio(topic, "Új eszköz lépett be a Foglalásokba", "Az internet felől, "+fromMin(now().min)+"-kor."+where+
		" Ha nem te voltál: Beállítások, jelszó módosítása. Az mindenkit kiléptet.", link, "high", "lock")
}

var loginFiles = map[string]string{
	"/login": "login.html", "/login.js": "login.js", "/admin.css": "admin.css", "/icon.svg": "icon.svg",
	"/icon-192.png": "icon-192.png", "/icon-512.png": "icon-512.png", "/manifest.webmanifest": "manifest.webmanifest",
}

func guarded(remote bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { guardedAPI(w, r, remote) }
}

func guardedAPI(w http.ResponseWriter, r *http.Request, remote bool) {
	if remote {
		w.Header().Set("Strict-Transport-Security", "max-age=15552000")
	}
	p := strings.TrimRight(r.URL.Path, "/")
	if p == "" {
		p = "/"
	}

	if p == "/api/login-info" && r.Method == "GET" {
		mu.Lock()
		en := remoteEnabled()
		mu.Unlock()
		send(w, 200, obj{"enabled": en, "setup": !remote && !en, "canReset": !remote && en})
		return
	}
	// first password, or a new one when it was forgotten: only on the Umbrel address
	if (p == "/api/setup" || p == "/api/reset") && r.Method == "POST" {
		if r.Header.Get("X-Csaszko") != "1" {
			send(w, 403, obj{"error": "forbidden"})
			return
		}
		if remote || fromInternet(r) {
			send(w, 403, obj{"error": "Új jelszót csak az Umbrelen keresztül lehet megadni."})
			return
		}
		body, _, err := readBody(w, r, 4096)
		if err != nil {
			send(w, 400, obj{"error": "invalid"})
			return
		}
		pw := asStr(body["password"])
		if n := len([]rune(pw)); n < 8 || n > 200 {
			send(w, 400, obj{"error": "A jelszó legyen legalább 8 karakter."})
			return
		}
		if weakPassword(pw, "csaszko", "barber", "shop", "bence") {
			send(w, 400, obj{"error": msgWeak})
			return
		}
		mu.Lock()
		if p == "/api/setup" && remoteEnabled() {
			mu.Unlock()
			send(w, 409, obj{"error": "Már van jelszó. Frissítsd az oldalt."})
			return
		}
		setRemotePassword(pw) // a reset also logs out every other device
		s, dev := makeSession(), deviceCookie(r, randHex(9))
		mu.Unlock()
		w.Header().Add("Set-Cookie", sessionCookie(r, s, sessionDays*86400))
		w.Header().Add("Set-Cookie", dev)
		send(w, 200, obj{"ok": true})
		return
	}
	if p == "/api/login" && r.Method == "POST" {
		if r.Header.Get("X-Csaszko") != "1" {
			send(w, 403, obj{"error": "forbidden"})
			return
		}
		mu.Lock()
		en := remoteEnabled()
		mu.Unlock()
		if !en {
			send(w, 403, obj{"error": "Még nincs jelszó. Nyisd meg az appot az Umbrelen, és ott adj meg egyet."})
			return
		}
		body, _, err := readBody(w, r, 4096)
		if err != nil {
			send(w, 400, obj{"error": "invalid"})
			return
		}
		device := knownDevice(r)
		giveBack, ok := logins.attempt(r, device)
		if !ok {
			send(w, 429, obj{"error": "Túl sok sikertelen próbálkozás. Próbáld újra 15 perc múlva."})
			return
		}
		pw, _ := body["password"].(string)
		if !checkPassword(pw) {
			time.Sleep(failPause)
			send(w, 401, obj{"error": "Hibás jelszó."})
			return
		}
		giveBack()
		if device == "" && fromInternet(r) {
			go newDeviceAlert(r.Header.Get("Cf-Ipcountry"))
		}
		if device == "" {
			device = randHex(9)
		}
		mu.Lock()
		s, dev := makeSession(), deviceCookie(r, device)
		mu.Unlock()
		w.Header().Add("Set-Cookie", sessionCookie(r, s, sessionDays*86400))
		w.Header().Add("Set-Cookie", dev)
		send(w, 200, obj{"ok": true})
		return
	}
	if p == "/api/logout" && r.Method == "POST" {
		if r.Header.Get("X-Csaszko") != "1" {
			send(w, 403, obj{"error": "forbidden"})
			return
		}
		w.Header().Add("Set-Cookie", sessionCookie(r, "", 0))
		send(w, 200, obj{"ok": true})
		return
	}
	valid := validSession(r)
	if f, ok := loginFiles[p]; ok && (r.Method == "GET" || r.Method == "HEAD") && (p != "/login" || !valid) {
		serveStatic(w, r, "/"+f)
		return
	}
	if !valid {
		if strings.HasPrefix(p, "/api/") {
			send(w, 401, obj{"error": "Jelentkezz be újra.", "login": true})
			return
		}
		w.Header().Set("Location", "/login")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(302)
		return
	}
	if p == "/login" {
		w.Header().Set("Location", "/")
		w.WriteHeader(302)
		return
	}
	adminAPI(w, r, remote)
}
