package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func secReset(t *testing.T) {
	t.Helper()
	freshStore(t)
	failPause = 0
	hits, logins = map[string][]int64{}, tryLimit{}
	mu.Lock()
	setRemotePassword("három kék csésze")
	mu.Unlock()
}

func call(h http.HandlerFunc, method, path, body, peer string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.RemoteAddr = peer + ":5555"
	r.Header.Set("X-Csaszko", "1")
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Add(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

const wrong, right = `{"password":"rossz"}`, `{"password":"három kék csésze"}`

func TestParallelGuessesCount(t *testing.T) {
	secReset(t)
	var wg sync.WaitGroup
	var m sync.Mutex
	checked := 0
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if call(guarded(true), "POST", "/api/login", wrong, "127.0.0.1", "Cf-Connecting-Ip", "203.0.113.9").Code == 401 {
				m.Lock()
				checked++
				m.Unlock()
			}
		}()
	}
	wg.Wait()
	if checked != addrTries {
		t.Fatalf("%d guesses were checked at once, want %d", checked, addrTries)
	}
}

func TestStrangerCantLockOutOwner(t *testing.T) {
	secReset(t)
	w := call(guarded(true), "POST", "/api/login", right, "127.0.0.1", "Cf-Connecting-Ip", "198.51.100.1")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	var cookies []string
	for _, c := range w.Result().Cookies() {
		cookies = append(cookies, c.Name+"="+c.Value)
	}
	now := time.Now()
	for i := 0; i < 200; i++ { // a botnet: every guess from another address
		logins.take(fmt.Sprintf("*net:203.0.%d.%d", i/250, i%250), "*net", now)
	}
	if c := call(guarded(true), "POST", "/api/login", right, "127.0.0.1", "Cf-Connecting-Ip", "198.51.100.77").Code; c != 429 {
		t.Fatal("the shared limit doesn't hold: ", c)
	}
	if c := call(guarded(true), "POST", "/api/login", right, "127.0.0.1", "Cf-Connecting-Ip", "198.51.100.1", "Cookie", strings.Join(cookies, "; ")).Code; c != 200 {
		t.Fatal("a known device is locked out: ", c)
	}
	if c := call(guarded(false), "POST", "/api/login", right, "127.0.0.1").Code; c != 200 {
		t.Fatal("home is locked out: ", c)
	}
}

func TestForgedAddressIsIgnored(t *testing.T) {
	secReset(t)
	n := 0
	for i := 0; i < 30; i++ { // a device on the Wi-Fi that writes a new address in the header every time
		if call(guarded(true), "POST", "/api/login", wrong, "100.99.7.50", "Cf-Connecting-Ip", fmt.Sprintf("203.0.113.%d", i), "X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i)).Code == 401 {
			n++
		}
	}
	if n != addrTries {
		t.Fatalf("%d guesses with forged addresses, want %d", n, addrTries)
	}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "127.0.0.1:1"
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 192.168.0.20")
	if ip := clientIP(r); ip != "192.168.0.20" {
		t.Fatal(ip)
	}
	if a, b := addrKey("2001:db8:1:2::1"), addrKey("2001:db8:1:2:ffff::9"); a != b {
		t.Fatal(a, b)
	}
}

func TestPasswordOnlyFromHome(t *testing.T) {
	secReset(t)
	for _, p := range []string{"/api/setup", "/api/reset"} {
		if c := call(guarded(true), "POST", p, `{"password":"valami egészen más"}`, "127.0.0.1").Code; c != 403 {
			t.Fatal(p, " on the remote port: ", c)
		}
		if c := call(guarded(false), "POST", p, `{"password":"valami egészen más"}`, "127.0.0.1", "Cf-Connecting-Ip", "203.0.113.4").Code; c != 403 {
			t.Fatal(p, " from the internet on the Umbrel port: ", c)
		}
	}
	if c := call(guarded(false), "POST", "/api/reset", `{"password":"csaszko2026"}`, "127.0.0.1").Code; c != 400 {
		t.Fatal("weak password accepted: ", c)
	}
	if c := call(guarded(false), "POST", "/api/reset", `{"password":"valami egészen más"}`, "127.0.0.1").Code; c != 200 {
		t.Fatal("reset from home: ", c)
	}
	// every admin address needs the login
	for _, p := range []string{"/", "/api/admin/state", "/api/admin/stats", "/api/admin/settings", "/admin.js", "/index.html"} {
		if c := call(guarded(true), "GET", p, "", "127.0.0.1").Code; c != 401 && c != 302 {
			t.Fatal(p, " without login: ", c)
		}
	}
}

func TestWeakPassword(t *testing.T) {
	for _, p := range []string{"csaszko1", "Csaszko2026!", "12345678", "aaaaaaaa", "jelszo123", "bence2024", "bencecsaszko"} {
		if !weakPassword(p, "csaszko", "bence") {
			t.Error("accepted: ", p)
		}
	}
	for _, p := range []string{"három kék csésze", "k9#Lp2xQ", "piros-traktor-7", "Tavasz a kertben"} {
		if weakPassword(p, "csaszko", "bence") {
			t.Error("refused: ", p)
		}
	}
}

func TestBookingFlood(t *testing.T) {
	secReset(t)
	svc := settings.Services[0]
	book := func(i int, phone, mail string) int {
		// a new address every time, like a botnet
		for d := 1; d < 40; d++ {
			mu.Lock()
			day := addDays(now().date, d)
			free := freeStarts(day, svc.Minutes, false, "")
			mu.Unlock()
			if len(free) == 0 {
				continue
			}
			return call(publicAPI, "POST", "/api/bookings", fmt.Sprintf(`{"service":%q,"date":%q,"time":%q,"name":"Teszt Elek","phone":%q,"email":%q,"elapsed":9000}`,
				svc.ID, day, free[0], phone, mail), "127.0.0.1", "Cf-Connecting-Ip", fmt.Sprintf("203.0.%d.%d", i/250, i%250)).Code
		}
		return 0
	}
	settings.NtfyURL = ""
	got := []int{}
	for i := 0; i < 5; i++ {
		got = append(got, book(i, "+36 30 123 456"+fmt.Sprint(i), "Aldozat@example.com"))
	}
	if fmt.Sprint(got) != "[201 201 201 429 429]" {
		t.Fatal("same e-mail address: ", got)
	}
	if c := book(9, "06 30 123 4560", "mas@example.com"); c != 201 { // one booking with this number so far
		t.Fatal("another guest is refused: ", c)
	}
	n := 0
	for i := 0; i < 300; i++ {
		hits = map[string][]int64{} // as if hours passed, only the daily limit is left
		if book(20+i, fmt.Sprintf("+36 70 %07d", i), fmt.Sprintf("v%d@example.com", i)) == 201 {
			n++
		}
	}
	if n > webPerDay-4 {
		t.Fatalf("%d bookings in a day", n)
	}
}
