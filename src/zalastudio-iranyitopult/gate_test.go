package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestTOTPVectors(t *testing.T) { // RFC 6238, appendix B (SHA-1), last six digits
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037"} {
		if got := totpCode(secret, at/totpStep); got != want {
			t.Errorf("%d: %s, want %s", at, got, want)
		}
	}
}

func TestQR(t *testing.T) { // QR_OUT=folder writes the picture, to read it with an outside decoder
	uri := totpURI(appName, newTOTPSecret())
	b, err := qrPNG(uri, 6)
	if err != nil || len(b) < 500 {
		t.Fatal(err, len(b))
	}
	if dir := os.Getenv("QR_OUT"); dir != "" {
		os.WriteFile(dir+"/qr.png", b, 0o600)
		os.WriteFile(dir+"/qr.txt", []byte(uri), 0o600)
	}
}

const pw = "jojelszo1"

var alerts struct {
	sync.Mutex
	list []string
}

func newWorld(t *testing.T) {
	t.Helper()
	failPause = 0
	dataDir = t.TempDir()
	mu.Lock()
	auth, leads = Auth{}, []*Lead{}
	mu.Unlock()
	alerts.list = nil
	gate = &Gate{alert: func(title, _ string) { alerts.Lock(); alerts.list = append(alerts.list, title); alerts.Unlock() }}
	if err := setPassword(pw); err != nil {
		t.Fatal(err)
	}
}

func alertCount(want int) int { // alerts are sent in the background
	for i := 0; ; i++ {
		alerts.Lock()
		n := len(alerts.list)
		alerts.Unlock()
		if n >= want || i > 50 {
			return n
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// browser: one device with its cookies. An empty ip is the home network (behind the Umbrel app proxy).
type browser struct {
	ip  string
	jar map[string]string
}

func dev(ip string) *browser { return &browser{ip, map[string]string{}} }

func (b *browser) do(method, path, ctype, body string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = "172.18.0.5:4000"
	r.Header.Set("Content-Type", ctype)
	if b.ip != "" {
		r.Header.Set("Cf-Connecting-Ip", b.ip)
	} else {
		r.Header.Set("X-Forwarded-For", "192.168.1.20")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	for k, v := range b.jar {
		r.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	w := httptest.NewRecorder()
	handler(w, r)
	for _, c := range w.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.jar, c.Name)
		} else {
			b.jar[c.Name] = c.Value
		}
	}
	return w
}

// login sends the form and returns the answer's code and page.
func (b *browser) login(kv ...string) (int, string) {
	v := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	w := b.do("POST", "/login", "application/x-www-form-urlencoded", v.Encode())
	return w.Code, w.Body.String()
}
func (b *browser) in() bool { return b.do("GET", "/api/me", "", "").Code == 200 }
func (b *browser) asksCode() bool {
	return strings.Contains(b.do("GET", "/login", "", "").Body.String(), `name="kod"`)
}
func (b *browser) logout() { b.do("POST", "/logout", "", "") }

func (b *browser) api(path, body string) (int, map[string]any) {
	w := b.do("POST", path, "application/json", body, "X-Core", "1")
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func enable(t *testing.T, b *browser) (secret string, codes []any) {
	t.Helper()
	if c, _ := b.api("/api/2fa/start", `{"password":"rossz"}`); c != 403 {
		t.Fatalf("starts with a wrong password: %d", c)
	}
	_, d := b.api("/api/2fa/start", `{"password":"`+pw+`"}`)
	secret, _ = d["secret"].(string)
	if secret == "" || !strings.HasPrefix(d["qr"].(string), "data:image/png;base64,") || !strings.Contains(d["uri"].(string), secret) || authTwoFA().On() {
		t.Fatalf("start: %v", d)
	}
	if c, _ := b.api("/api/2fa/on", `{"code":"12345"}`); c != 403 || authTwoFA().On() {
		t.Fatalf("switched on with a wrong code: %d", c)
	}
	c, d := b.api("/api/2fa/on", `{"code":"`+totpCode(secret, time.Now().Unix()/totpStep)+`"}`)
	codes, _ = d["codes"].([]any)
	if c != 200 || len(codes) != backupCodes || !authTwoFA().On() {
		t.Fatalf("on: %d %v", c, d)
	}
	return secret, codes
}

func TestTwoStep(t *testing.T) {
	newWorld(t)
	home := dev("")
	if c, _ := home.login("jelszo", pw); c != 303 || !home.in() {
		t.Fatal("plain login")
	}
	ipad := dev("198.51.100.1")
	ipad.login("jelszo", pw)
	secret, codes := enable(t, home)
	if !ipad.in() {
		t.Error("switching it on logged the iPad out")
	}
	// it survives a restart
	mu.Lock()
	auth = Auth{}
	readJSON("jelszo.json", &auth)
	mu.Unlock()
	if !authTwoFA().On() || !home.in() {
		t.Fatal("not saved")
	}

	// a new device from the internet: the password alone is not enough
	b := dev("203.0.113.5")
	if b.login("kod", codes[0].(string)); b.in() {
		t.Fatal("got in with a code and no password")
	}
	if c, _ := b.login("jelszo", pw); c != 303 || b.in() || !b.asksCode() {
		t.Fatal("the code must be asked after the password")
	}
	if _, body := b.login("kod", "123"); b.in() || !strings.Contains(body, "Ez a kód nem jó") || !strings.Contains(body, `name="kod"`) {
		t.Fatal("wrong code")
	}
	next := totpCode(secret, gate.lastStep+1) // the code used for switching on must not work again
	if used := totpCode(secret, gate.lastStep); used != next {
		if b.login("kod", used); b.in() {
			t.Fatal("one code works twice")
		}
	}
	if b.login("kod", next[:3]+" "+next[3:], "megjegyez", "1"); !b.in() {
		t.Fatal("a good code is refused")
	}
	b.logout()
	if b.in() {
		t.Error("logout")
	}
	if b.login("jelszo", pw); !b.in() {
		t.Error("asks the code again on a remembered device")
	}

	// a backup code works once; without "remember" the next login asks again
	c := dev("203.0.113.6")
	c.login("jelszo", pw)
	if c.login("kod", codes[1].(string)); !c.in() || len(authTwoFA().Codes) != backupCodes-1 {
		t.Error("backup code")
	}
	c.logout()
	c.login("jelszo", pw)
	if c.in() {
		t.Error("no code asked on a device that wasn't remembered")
	}
	if c.login("kod", codes[1].(string)); c.in() {
		t.Error("a backup code works twice")
	}
	if c.logout(); c.asksCode() {
		t.Error("„Vissza” must lead back to the password")
	}

	// at home the password is enough
	h := dev("")
	if h.login("jelszo", pw); !h.in() {
		t.Error("asks a code at home")
	}
	// new password: the phone code stays on, this device stays in, the others are out
	if code, d := b.api("/api/password", `{"old":"`+pw+`","new":"masikjelszo"}`); code != 200 || !b.in() || home.in() || ipad.in() || !authTwoFA().On() {
		t.Errorf("password change: %d %v", code, d)
	}
	b.api("/api/password", `{"old":"masikjelszo","new":"`+pw+`"}`)
	home.login("jelszo", pw)
	if b.api("/api/2fa/logout-others", `{}`); !b.in() || home.in() {
		t.Error("„Minden más eszköz kiléptetése”")
	}
	// switching off needs a code from the internet, only the password at home
	if code, _ := b.api("/api/2fa/off", `{"password":"`+pw+`"}`); code != 403 || !authTwoFA().On() {
		t.Error("switched off from the internet without a code")
	}
	home.login("jelszo", pw)
	if code, _ := home.api("/api/2fa/off", `{"password":"`+pw+`"}`); code != 200 || authTwoFA().On() {
		t.Error("can't be switched off at home")
	}
	if n := alertCount(3); n != 3 { // ipad, b, c: first login from the internet
		t.Errorf("alerts: %d %q", n, alerts.list)
	}
}

// Strangers guessing must not lock the owner out, and can't try without a limit.
func TestTryLimits(t *testing.T) {
	newWorld(t)
	ipad := dev("198.51.100.1")
	ipad.login("jelszo", pw)
	ipad.logout()
	n := 0
	for i := 0; i < 20; i++ {
		if c, _ := dev("203.0.113.7").login("jelszo", "talalgatas"); c == 200 {
			n++
		}
	}
	if n != perAddr {
		t.Errorf("one address: %d tries, want %d", n, perAddr)
	}
	if c, _ := dev("203.0.113.7").login("jelszo", pw); c != 429 {
		t.Error("a blocked address must not get in with the right password either")
	}
	for i := 0; i < 200; i++ {
		if c, _ := dev(fmt.Sprintf("2001:db8:%x::1", i)).login("jelszo", "talalgatas"); c == 200 {
			n++
		}
	}
	if n != allUnknown {
		t.Errorf("many addresses: %d tries, want %d", n, allUnknown)
	}
	if ipad.login("jelszo", pw); !ipad.in() {
		t.Error("the attack locked a known device out")
	}
	h := dev("")
	if h.login("jelszo", pw); !h.in() {
		t.Error("the attack locked the home network out")
	}
}

// Guesses sent at the same moment count too, and a made-up X-Forwarded-For doesn't give new tries.
func TestParallelGuesses(t *testing.T) {
	newWorld(t)
	var wg sync.WaitGroup
	var m sync.Mutex
	got := map[int]int{}
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := dev("")
			c := b.do("POST", "/login", "application/x-www-form-urlencoded", "jelszo=talalgatas", "X-Forwarded-For", fmt.Sprintf("10.9.8.%d, 192.168.1.66", i)).Code
			m.Lock()
			got[c]++
			m.Unlock()
		}()
	}
	wg.Wait()
	if got[200] != perAddr || got[429] != 40-perAddr {
		t.Fatalf("40 guesses at once: %v", got)
	}
}

func TestCodeAlert(t *testing.T) {
	newWorld(t)
	home := dev("")
	home.login("jelszo", pw)
	enable(t, home)
	for i := 0; i < 7; i++ {
		b := dev("203.0.113.9")
		b.login("jelszo", pw)
		b.login("kod", "12345")
	}
	time.Sleep(20 * time.Millisecond)
	if n := alertCount(1); n != 1 || !strings.Contains(alerts.list[0], "tudja a jelszavad") {
		t.Errorf("alerts: %q", alerts.list)
	}
}

func TestCookies(t *testing.T) {
	newWorld(t)
	old := func(at time.Time, secret string) string {
		ts := strconv.FormatInt(at.Unix(), 10)
		return ts + "." + mac(secret, "core-dash|"+ts)
	}
	b := dev("203.0.113.5")
	b.jar[cookieName] = old(time.Now().Add(-40*24*time.Hour), authSecret()) // from before the update
	if !b.in() {
		t.Fatal("the update logged the device out")
	}
	if b.do("GET", "/", "", ""); strings.Count(b.jar[cookieName], ".") != 3 || b.jar[cookieName+"_eszkoz"] == "" || !b.in() {
		t.Error("the old cookie was not swapped")
	}
	far := time.Now().Add(time.Hour)
	sec := authSecret()
	for name, tok := range map[string]string{
		"other secret":    signCookie("masik", kindSession, "x", far),
		"expired":         signCookie(sec, kindSession, "x", time.Now().Add(-time.Second)),
		"device cookie":   signCookie(sec, kindTrusted, "x", far),
		"step cookie":     signCookie(sec, kindStep, "x", far),
		"changed expiry":  strings.Replace(signCookie(sec, kindSession, "x", far), "be.1", "be.9", 1),
		"empty":           "",
		"no signature":    "be.9999999999.x.",
		"old, too old":    old(time.Now().Add(-181*24*time.Hour), sec),
		"old, bad secret": old(time.Now(), "masik"),
	} {
		b.jar[cookieName] = tok
		if b.in() {
			t.Errorf("%s: let in", name)
		}
	}
	keep := oldCookieUntil
	defer func() { oldCookieUntil = keep }()
	oldCookieUntil = time.Now().Add(-time.Hour)
	b.jar[cookieName] = old(time.Now(), sec)
	if b.in() {
		t.Error("the old cookie works after its end date")
	}
}

func TestAPIGuards(t *testing.T) {
	newWorld(t)
	b := dev("203.0.113.5")
	for _, p := range []string{"/start", "/on", "/off", "/logout-others"} {
		if c, _ := b.api("/api/2fa"+p, `{"password":"`+pw+`"}`); c != 401 {
			t.Errorf("%s without a login: %d", p, c)
		}
	}
	b.login("jelszo", pw)
	if c := b.do("POST", "/api/2fa/logout-others", "text/plain", "{}").Code; c != 403 {
		t.Errorf("without the app's own header: %d", c) // another site's form can't send it
	}
	for i := 0; i < perAddr; i++ {
		b.api("/api/password", `{"old":"rossz","new":"ujjelszo99"}`)
	}
	if c, _ := b.api("/api/password", `{"old":"`+pw+`","new":"ujjelszo99"}`); c != 429 {
		t.Errorf("the old password can be guessed on the settings page: %d", c)
	}
}
