package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// What goes to ntfy must never hold a guest's name, phone or e-mail.
func TestPushHasNoPersonalData(t *testing.T) {
	freshStore(t)
	var m sync.Mutex
	var got []string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		q, _ := url.QueryUnescape(r.URL.String())
		m.Lock()
		got = append(got, q+"\n"+string(b))
		m.Unlock()
	}))
	defer srv.Close()
	old := httpc
	httpc = srv.Client()
	defer func() { httpc = old }()

	date, tm, svc := firstFree(t)
	mu.Lock()
	settings.NtfyURL, settings.AdminURL = srv.URL+"/titkos-tema", "https://foglalasok.example.com"
	mk := func(id, name, phone string) *Booking {
		return &Booking{ID: id, Status: "pending", Source: "web", Date: date, Time: tm, Minutes: svc.Minutes, Service: BService{Hu: svc.Name}, Name: name, Phone: phone, Email: id + "@example.com"}
	}
	a, b := mk("a1", "Kovács Béla", "+36 30 123 4567"), mk("b2", "Szabó Éva", "+36 20 765 4321")
	db.Bookings = append(db.Bookings, a, b)
	mu.Unlock()

	notifyAdmin(*a)
	checkConflicts()
	if len(got) != 2 {
		t.Fatalf("want a booking push and a double-booking push, got %d", len(got))
	}
	for _, s := range got {
		for _, bad := range []string{"Kovács", "Béla", "Szabó", "Éva", "123", "765", "@example"} {
			if strings.Contains(s, bad) {
				t.Errorf("%q is in the push: %s", bad, s)
			}
		}
		if !strings.Contains(s, strings.ReplaceAll(date, "-", ".")+". "+tm) {
			t.Errorf("the time is missing: %s", s)
		}
	}
}
