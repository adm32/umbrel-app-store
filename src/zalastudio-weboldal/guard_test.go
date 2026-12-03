package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func resetGuard(t *testing.T) {
	t.Helper()
	// not t.TempDir(): the background flush may still be writing the outbox when a test ends
	dataDir, _ = os.MkdirTemp("", "zs-guard-")
	dashIngest = "http://127.0.0.1:1/ingest"
	gd = &guard{hits: map[string][]time.Time{}, dups: map[string]time.Time{}, alert: time.Now()}
	formLimit = newLimiter(1000, time.Minute)
	cfgMu.Lock()
	config.Blocks = nil
	cfgMu.Unlock()
	obMu.Lock()
	outbox = nil
	obMu.Unlock()
}

func sendLead(remote, phone, email, msg string, hdr map[string]string) (int, string) {
	body, _ := json.Marshal(map[string]any{"nev": "Teszt Elek", "telefon": phone, "email": email, "vallalkozas": "Teszt Bt", "uzenet": msg, "adatkezeles": true, "t": time.Now().Add(-time.Minute).UnixMilli()})
	r := httptest.NewRequest("POST", "/api/ajanlatkeres", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = remote
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	handleLead(w, r)
	var j struct {
		Message string `json:"message"`
	}
	json.Unmarshal(w.Body.Bytes(), &j)
	return w.Code, j.Message
}

func outboxLen() int { obMu.Lock(); defer obMu.Unlock(); return len(outbox) }

func TestPhoneKey(t *testing.T) {
	if phoneKey("+36 30 123 4567") != phoneKey("06301234567") || phoneKey("123") != "" {
		t.Fatal("phone numbers in different formats must match")
	}
}

func TestRealIPTrustsProxyOnlyFromInside(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "203.0.113.9:1234"
	r.Header.Set("X-Forwarded-For", "198.51.100.1")
	if realIP(r) != "203.0.113.9" {
		t.Fatal("a forwarded address from outside must be ignored")
	}
	r.RemoteAddr = "172.17.0.5:1234"
	r.Header.Set("Cf-Connecting-Ip", "198.51.100.7")
	if realIP(r) != "198.51.100.7" {
		t.Fatal("the tunnel's address must be believed from inside the Umbrel")
	}
}

func TestDuplicateSavedOnce(t *testing.T) {
	resetGuard(t)
	for i := 0; i < 3; i++ {
		if c, m := sendLead("203.0.113.1:1", "06301234567", "", "ugyanaz", nil); c != 200 {
			t.Fatalf("try %d: %d %s", i, c, m)
		}
	}
	if n := outboxLen(); n != 1 {
		t.Fatalf("double send saved %d times", n)
	}
}

func TestGuestLimit(t *testing.T) {
	resetGuard(t)
	for i := 0; i < 3; i++ {
		// a different address each time: the phone number alone must stop the 4th
		if c, m := sendLead("203.0.113."+strconv.Itoa(i+1)+":1", "+36 30 123 4567", "", "kérés "+strconv.Itoa(i), nil); c != 200 {
			t.Fatalf("request %d refused: %d %s", i, c, m)
		}
	}
	if c, _ := sendLead("203.0.113.9:1", "06 30 123 4567", "", "még egy", nil); c != 429 {
		t.Fatalf("4th request from the same phone: got %d, want 429", c)
	}
	// someone else can still send
	if c, m := sendLead("203.0.113.10:1", "06 20 555 1234", "", "más vendég", nil); c != 200 {
		t.Fatalf("another guest refused: %d %s", c, m)
	}
}

func TestIPLimitIsLooser(t *testing.T) {
	resetGuard(t)
	for i := 0; i < 5; i++ {
		if c, m := sendLead("203.0.113.1:1", "0630555000"+strconv.Itoa(i), "", "x", nil); c != 200 {
			t.Fatalf("request %d from one address refused: %d %s", i, c, m)
		}
	}
	if c, _ := sendLead("203.0.113.1:1", "06305550099", "", "x", nil); c != 429 {
		t.Fatalf("6th request from one address: got %d, want 429", c)
	}
}

func TestBlockedSender(t *testing.T) {
	resetGuard(t)
	cfgMu.Lock()
	config.Blocks = cleanBlocks([]Block{{Kind: "mail", Value: "Spam@Example.com", Until: time.Now().Add(time.Hour)}, {Kind: "tel", Value: "301234567", Until: time.Now().Add(-time.Hour)}})
	cfgMu.Unlock()
	if c, m := sendLead("203.0.113.1:1", "", "spam@example.com", "x", nil); c != 403 || m != msgBlocked {
		t.Fatalf("blocked e-mail: got %d %q", c, m)
	}
	if c, m := sendLead("203.0.113.2:1", "06301234567", "", "x", nil); c != 200 {
		t.Fatalf("expired block still applied: %d %s", c, m)
	}
	if outboxLen() != 1 {
		t.Fatal("the blocked request must not be saved")
	}
}

func TestBlocksFromConfig(t *testing.T) {
	resetGuard(t)
	body := `{"blocks":[{"kind":"client","value":"0123456789abcdef","until":"` + time.Now().Add(time.Hour).Format(time.RFC3339) + `"},{"kind":"evil","value":"x","until":"2999-01-01T00:00:00Z"}]}`
	w := httptest.NewRecorder()
	internal(w, httptest.NewRequest("POST", "/config", strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("config: %d %s", w.Code, w.Body)
	}
	cfgMu.Lock()
	n := len(config.Blocks)
	cfgMu.Unlock()
	if n != 1 {
		t.Fatalf("want 1 valid block, got %d", n)
	}
}

func TestTotalCap(t *testing.T) {
	resetGuard(t)
	for i := 0; i < totalLimit.n; i++ {
		gd.all = append(gd.all, time.Now())
	}
	if c, m := sendLead("203.0.113.1:1", "06301234567", "", "x", nil); c != 429 || m != msgTotal {
		t.Fatalf("over the hourly total: got %d %q", c, m)
	}
}
