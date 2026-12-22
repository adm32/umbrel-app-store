// Zala Studio Irányítópult – the login gate. First step the password, second step (if switched on)
// a code from the phone. The same model as in the Vadvirág apps.
//
//   - A code is asked only from the internet, and once per remembered device. At home (local network,
//     Tailscale) the password is enough, so a lost phone can't lock Ádám out.
//   - The login is a signed cookie for 90 days; whoever uses the app gets it renewed.
//   - Wrong tries are counted per address. Known devices have their own quota, and home and internet are
//     counted apart, so strangers guessing on the public address can't lock Ádám out.

package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Gate struct {
	mu        sync.Mutex
	tries     map[string][]time.Time
	lastStep  int64  // newest phone code used: the same code never works twice
	pending   string // secret of a setup that is under way
	pendingAt time.Time
	alertAt   time.Time
	alert     func(title, msg string)
}

var gate = &Gate{alert: loginAlert}

const (
	appName    = "Zala Studio" // as the authenticator app shows it (short, so the QR code stays easy to read)
	cookieName = "core_dash"

	sessionFor = 90 * 24 * time.Hour
	deviceFor  = 365 * 24 * time.Hour
	stepFor    = 10 * time.Minute
	renewAfter = 24 * time.Hour

	tryWindow  = 15 * time.Minute
	perAddr    = 8  // wrong tries from one address / one known device
	allUnknown = 60 // wrong tries of all unknown devices together, from the internet and from home each

	kindSession = "be"
	kindStep    = "kod"
	kindKnown   = "ismert"     // logged in once
	kindTrusted = "megbizhato" // gave a phone code too
)

// oldCookieUntil: the cookie from before 2.3.0 is accepted until then (it is swapped on first use).
var oldCookieUntil = time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC)

// failPause: a wrong try is answered this late (the tests turn it off).
var failPause = 900 * time.Millisecond

// ---------- signed cookies ----------

func authSecret() string { mu.Lock(); defer mu.Unlock(); return auth.Secret }
func authTwoFA() TwoFA   { mu.Lock(); defer mu.Unlock(); return auth.TwoFA }

func mac(secret, body string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(body))
	return hex.EncodeToString(m.Sum(nil))
}

func signCookie(secret, kind, id string, until time.Time) string {
	body := kind + "." + strconv.FormatInt(until.Unix(), 10) + "." + id
	return body + "." + mac(secret, "core-gate|"+body)
}

func verifyCookie(secret, tok string, now time.Time) (kind, id string, until time.Time, ok bool) {
	p := strings.Split(tok, ".")
	if secret == "" || len(p) != 4 || subtle.ConstantTimeCompare([]byte(mac(secret, "core-gate|"+strings.Join(p[:3], "."))), []byte(p[3])) != 1 {
		return
	}
	n, err := strconv.ParseInt(p[1], 10, 64)
	if err != nil || now.Unix() >= n {
		return
	}
	return p[0], p[2], time.Unix(n, 0), true
}

func setCookie(w http.ResponseWriter, r *http.Request, name, val string, d time.Duration) {
	c := &http.Cookie{Name: name, Value: val, Path: "/", HttpOnly: true, Secure: secure(r), SameSite: http.SameSiteLaxMode, MaxAge: int(d / time.Second)}
	if val == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func readCookie(r *http.Request, name string, kinds ...string) (kind, id string, until time.Time, ok bool) {
	c, err := r.Cookie(name)
	if err != nil {
		return
	}
	if kind, id, until, ok = verifyCookie(authSecret(), c.Value, time.Now()); !ok {
		return
	}
	for _, k := range kinds {
		if k == kind {
			return
		}
	}
	return "", "", until, false
}

// device: a browser that has logged in before, and whether it gave a phone code too.
func device(r *http.Request) (id string, trusted bool) {
	kind, id, _, ok := readCookie(r, cookieName+"_eszkoz", kindKnown, kindTrusted)
	if !ok {
		return "", false
	}
	return id, kind == kindTrusted
}

// oldCookie: "<time>.<signature>", valid for 180 days, used up to version 2.2.0.
func oldCookie(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil || !hasPassword() || time.Now().After(oldCookieUntil) {
		return false
	}
	ts, sig, ok := strings.Cut(c.Value, ".")
	n, err := strconv.ParseInt(ts, 10, 64)
	if !ok || err != nil || time.Now().Unix()-n > 180*24*3600 {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(mac(authSecret(), "core-dash|"+ts)), []byte(sig)) == 1
}

func authed(r *http.Request) bool {
	if !hasPassword() {
		return false
	}
	_, _, _, ok := readCookie(r, cookieName, kindSession)
	return ok || oldCookie(r)
}

// renewSession prolongs the login of a device in use (at most once a day) and swaps the old cookie.
func renewSession(w http.ResponseWriter, r *http.Request) {
	_, _, until, ok := readCookie(r, cookieName, kindSession)
	if ok && time.Until(until) > sessionFor-renewAfter {
		return
	}
	if ok || oldCookie(r) {
		_, trusted := device(r)
		setSession(w, r, trusted)
	}
}

func setSession(w http.ResponseWriter, r *http.Request, trusted bool) {
	id, _ := device(r)
	if id == "" {
		id = randHex(9)
	}
	kind := kindKnown
	if trusted {
		kind = kindTrusted
	}
	setLogin(w, r, kind, id)
}

func setLogin(w http.ResponseWriter, r *http.Request, kind, id string) {
	now, secret := time.Now(), authSecret()
	setCookie(w, r, cookieName, signCookie(secret, kindSession, randHex(9), now.Add(sessionFor)), sessionFor)
	setCookie(w, r, cookieName+"_eszkoz", signCookie(secret, kind, id, now.Add(deviceFor)), deviceFor)
}

// rekey runs change (which makes a new signing secret, so every other device is out) and keeps this
// device logged in.
func rekey(w http.ResponseWriter, r *http.Request, change func() error) error {
	id, trusted := device(r)
	if err := change(); err != nil {
		return err
	}
	if id == "" {
		id = randHex(9)
	}
	kind := kindKnown
	if trusted {
		kind = kindTrusted
	}
	setLogin(w, r, kind, id)
	return nil
}

// ---------- limit on wrong tries ----------

// take reserves a try before anything is checked, so tries sent at the same moment count too.
// A good try is given back with the returned function.
func (g *Gate) take(key, pool string, now time.Time) (release func(), ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.tries == nil {
		g.tries = map[string][]time.Time{}
	}
	for k, list := range g.tries {
		keep := list[:0]
		for _, t := range list {
			if now.Sub(t) < tryWindow {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(g.tries, k)
		} else {
			g.tries[k] = keep
		}
	}
	if len(g.tries[key]) >= perAddr || pool != "" && len(g.tries[pool]) >= allUnknown {
		return nil, false
	}
	keys := []string{key}
	if pool != "" {
		keys = append(keys, pool)
	}
	for _, k := range keys {
		g.tries[k] = append(g.tries[k], now)
	}
	return func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		for _, k := range keys {
			if n := len(g.tries[k]); n > 0 {
				g.tries[k] = g.tries[k][:n-1]
			}
		}
	}, true
}

func (g *Gate) attempt(r *http.Request) (release func(), ok bool) {
	if dev, _ := device(r); dev != "" {
		return g.take("dev:"+dev, "", time.Now())
	}
	pool := "*home"
	if fromInternet(r) {
		pool = "*net"
	}
	return g.take(pool+":"+addrKey(clientIP(r)), pool, time.Now())
}

// useCode accepts the six digits from the phone, or a backup code (which works once).
func (g *Gate) useCode(code string) bool {
	code = digits(code)
	g.mu.Lock()
	defer g.mu.Unlock()
	t := authTwoFA()
	if !t.On() {
		return false
	}
	if s, ok := checkTOTP(t.Secret, code, g.lastStep, time.Now()); ok {
		g.lastStep = s
		return true
	}
	if len(code) != backupLen {
		return false
	}
	h := backupHash(t.Secret, code)
	for i, c := range t.Codes {
		if subtle.ConstantTimeCompare([]byte(c), []byte(h)) == 1 {
			t.Codes = append(append([]string{}, t.Codes[:i]...), t.Codes[i+1:]...)
			if err := saveTwoFA(t); err != nil { // can't mark it used, so don't accept it
				log.Print("backup code: could not save: ", err)
				return false
			}
			return true
		}
	}
	return false
}

// ---------- login and logout ----------

// needsCode: the password was right, now the code is asked.
func needsCode(r *http.Request) bool {
	_, _, _, ok := readCookie(r, cookieName+"_lepes", kindStep)
	return ok && authTwoFA().On()
}

func loginPage(w http.ResponseWriter, r *http.Request, code int, msg string) {
	file := "login.html"
	if needsCode(r) {
		file = "kod.html"
	}
	page(w, r, code, file, map[string]string{"error": msg})
}

// login: POST /login with jelszo, or in the second step with kod (and megjegyez).
func (g *Gate) login(w http.ResponseWriter, r *http.Request) {
	f := formValues(r)
	release, ok := g.attempt(r)
	if !ok {
		loginPage(w, r, 429, "Túl sok hibás próbálkozás. Próbáld újra 15 perc múlva.")
		return
	}
	if f.Has("kod") {
		if !needsCode(r) {
			release()
			loginPage(w, r, 200, "Lejárt az idő. Add meg újra a jelszót.")
			return
		}
		if !g.useCode(f.Get("kod")) {
			g.codeAlert()
			time.Sleep(failPause)
			loginPage(w, r, 200, "Ez a kód nem jó. Írd be azt, amit most mutat az app.")
			return
		}
		release()
		g.enter(w, r, f.Get("megjegyez") != "")
		return
	}
	if !checkPassword(f.Get("jelszo")) {
		time.Sleep(failPause)
		page(w, r, 200, "login.html", map[string]string{"error": "Hibás jelszó."})
		return
	}
	release()
	_, trusted := device(r)
	if authTwoFA().On() && fromInternet(r) && !trusted {
		setCookie(w, r, cookieName+"_lepes", signCookie(authSecret(), kindStep, randHex(9), time.Now().Add(stepFor)), stepFor)
		redirect(w, "/login")
		return
	}
	g.enter(w, r, trusted)
}

var countryRe = regexp.MustCompile(`^[A-Z]{2}$`)

func (g *Gate) enter(w http.ResponseWriter, r *http.Request, trusted bool) {
	dev, _ := device(r)
	setSession(w, r, trusted)
	setCookie(w, r, cookieName+"_lepes", "", 0)
	if dev == "" && fromInternet(r) {
		where := ""
		if c := r.Header.Get("CF-IPCountry"); countryRe.MatchString(c) {
			where = " Ország: " + c + "."
		}
		go g.alert("Új eszköz lépett be az Irányítópultra", "Az internet felől, "+time.Now().Format("15:04")+"-kor."+where+
			"\nHa nem te voltál: Beállítások → „Minden más eszköz kiléptetése”, utána új jelszó.")
	}
	redirect(w, "/")
}

// codeAlert: whoever gets as far as the code knows the password. Five wrong codes send a warning
// (at most once an hour).
func (g *Gate) codeAlert() {
	g.mu.Lock()
	now := time.Now()
	g.tries["kod"] = append(g.tries["kod"], now) // old ones are dropped in take
	send := len(g.tries["kod"]) >= 5 && now.Sub(g.alertAt) > time.Hour
	if send {
		g.alertAt = now
	}
	g.mu.Unlock()
	if send {
		go g.alert("Valaki tudja a jelszavad", "Az Irányítópult jelszava jó volt, de a kód ötször rossz. Ha nem te próbálkozol, cserélj jelszót.")
	}
}

func loginAlert(title, msg string) {
	mu.Lock()
	on, link := settings.NtfyURL != "", settings.DashURL
	mu.Unlock()
	if !on {
		return
	}
	if err := ntfy(ntfyMsg{Title: title, Message: msg, Tags: []string{"lock"}, Priority: 5, Click: link}); err != nil {
		log.Print("ntfy: ", err)
	}
}

// logout on this device. It stays a known device, so next time the password is enough.
func logout(w http.ResponseWriter, r *http.Request) {
	setCookie(w, r, cookieName, "", 0)
	setCookie(w, r, cookieName+"_lepes", "", 0)
	redirect(w, "/login")
}

// ---------- settings (only when logged in) ----------

// api: GET /api/2fa, POST /api/2fa/start {password}, /on {code}, /off {password, code}, /logout-others
func (g *Gate) api(w http.ResponseWriter, r *http.Request, p string) {
	fail := func(code int, msg string) { sendJSON(w, code, map[string]any{"ok": false, "error": msg}) }
	what := strings.TrimPrefix(p, "/api/2fa")
	if r.Method == "GET" && what == "" {
		t := authTwoFA()
		sendJSON(w, 200, map[string]any{"ok": true, "on": t.On(), "codesLeft": len(t.Codes), "remote": fromInternet(r)})
		return
	}
	var in struct{ Password, Code string }
	if r.Method != "POST" || !readBody(r, 4<<10, &in) {
		fail(400, "Hibás kérés.")
		return
	}
	if what == "/logout-others" {
		if err := rekey(w, r, newSecret); err != nil {
			fail(500, "Nem sikerült menteni.")
			return
		}
		log.Print("every other device was logged out")
		sendJSON(w, 200, map[string]any{"ok": true})
		return
	}
	// passwords and codes can't be guessed here either
	release, ok := g.attempt(r)
	if !ok {
		fail(429, "Túl sok hibás próbálkozás. Próbáld újra 15 perc múlva.")
		return
	}
	password := func() bool {
		if checkPassword(in.Password) {
			return true
		}
		time.Sleep(failPause)
		fail(403, "A jelszó nem jó.")
		return false
	}
	switch what {
	case "/start":
		if authTwoFA().On() {
			release()
			fail(409, "A telefonos kód már be van kapcsolva.")
			return
		}
		if !password() {
			return
		}
		release()
		secret := newTOTPSecret()
		g.mu.Lock()
		g.pending, g.pendingAt = secret, time.Now()
		g.mu.Unlock()
		uri := totpURI(appName, secret)
		png, err := qrPNG(uri, 6)
		if err != nil {
			fail(500, "Nem sikerült a QR-kód.")
			return
		}
		sendJSON(w, 200, map[string]any{"ok": true, "secret": secret, "uri": uri, "qr": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)})
	case "/on":
		g.mu.Lock()
		secret := g.pending
		if time.Since(g.pendingAt) > 30*time.Minute {
			secret = ""
		}
		g.mu.Unlock()
		if secret == "" {
			release()
			fail(409, "Kezdd elölről a beállítást.")
			return
		}
		step, ok := checkTOTP(secret, digits(in.Code), 0, time.Now())
		if !ok {
			time.Sleep(failPause)
			fail(403, "Ez a kód nem jó. Írd be azt, amit most mutat az app.")
			return
		}
		release()
		plain, hashed := newBackupCodes(secret)
		if err := saveTwoFA(TwoFA{Secret: secret, Codes: hashed}); err != nil {
			fail(500, "Nem sikerült menteni.")
			return
		}
		g.mu.Lock()
		g.pending, g.lastStep = "", step
		g.mu.Unlock()
		log.Print("phone-code login switched on")
		setSession(w, r, true) // this device has just given a good code
		sendJSON(w, 200, map[string]any{"ok": true, "codes": plain})
	case "/off":
		if !password() {
			return
		}
		if fromInternet(r) && !g.useCode(in.Code) {
			time.Sleep(failPause)
			fail(403, "Ez a kód nem jó.")
			return
		}
		release()
		if err := saveTwoFA(TwoFA{}); err != nil {
			fail(500, "Nem sikerült menteni.")
			return
		}
		log.Print("phone-code login switched off")
		sendJSON(w, 200, map[string]any{"ok": true})
	default:
		release()
		fail(404, "Nincs ilyen végpont.")
	}
}
