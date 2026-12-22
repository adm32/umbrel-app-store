package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func freshStore(t *testing.T) {
	t.Helper()
	if loc == nil {
		var err error
		if loc, err = time.LoadLocation("Europe/Budapest"); err != nil {
			t.Fatal(err)
		}
	}
	dataDir, _ = os.MkdirTemp("", "csaszko-test-")
	t.Cleanup(func() { os.RemoveAll(dataDir) })
	mu.Lock()
	db = &DB{Bookings: []*Booking{}, Blocks: []*Block{}}
	settings = defaultSettings()
	settings.AutoConfirm = false
	mu.Unlock()
}

// firstFree: the first bookable time a few days ahead for the first service.
func firstFree(t *testing.T) (string, string, Service) {
	t.Helper()
	svc := settings.Services[0]
	for i := 2; i < 14; i++ {
		d := addDays(now().date, i)
		if s := freeStarts(d, svc.Minutes, false, ""); len(s) > 0 {
			return d, s[0], svc
		}
	}
	t.Fatal("no free time in the next two weeks")
	return "", "", svc
}

// Many guests press "Foglalás" for the same time at the same moment: exactly one gets it.
func TestSameTimeOnlyOnce(t *testing.T) {
	freshStore(t)
	date, tm, svc := firstFree(t)
	var wg sync.WaitGroup
	var okMu sync.Mutex
	ok, taken := 0, 0
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body, _ := json.Marshal(obj{"service": svc.ID, "date": date, "time": tm, "name": "Vendég " + strconv.Itoa(i),
				"phone": "+36 30 123 45" + strconv.Itoa(10+i), "email": "v" + strconv.Itoa(i) + "@example.com"})
			r := httptest.NewRequest("POST", "/api/bookings", strings.NewReader(string(body)))
			r.RemoteAddr = "203.0.113." + strconv.Itoa(i+1) + ":1234"
			w := httptest.NewRecorder()
			createWebBooking(w, r)
			okMu.Lock()
			defer okMu.Unlock()
			switch w.Code {
			case 201:
				ok++
			case 409:
				taken++
			default:
				t.Errorf("guest %d: unexpected %d %s", i, w.Code, w.Body)
			}
		}(i)
	}
	wg.Wait()
	if ok != 1 || taken != 29 {
		t.Fatalf("one time, 30 guests: %d got it, %d were told it's taken (want 1 and 29)", ok, taken)
	}
	// and the accepted booking keeps the time closed
	mu.Lock()
	b := db.Bookings[0]
	b.Status = "confirmed"
	still := contains(freeStarts(date, svc.Minutes, false, ""), tm)
	mu.Unlock()
	if still {
		t.Fatal("an accepted booking's time is still offered")
	}
	if len(conflicts()) != 0 {
		t.Fatal("no double booking expected")
	}
}

// Bookings merged from two machines (failover) can overlap: the alarm must see them once.
func TestConflictAlarm(t *testing.T) {
	freshStore(t)
	date, tm, svc := firstFree(t)
	mk := func(id, at string, st string) *Booking {
		return &Booking{ID: id, Status: st, Source: "web", Date: date, Time: at, Minutes: svc.Minutes, Name: "Vendég " + id, Phone: "+36301234567"}
	}
	later := fromMin(toMin(tm) + svc.Minutes) // back to back: fine
	half := fromMin(toMin(tm) + svc.Minutes/2)
	mu.Lock()
	db.Bookings = append(db.Bookings, mk("a1", tm, "confirmed"), mk("b2", tm, "pending"), mk("c3", later, "confirmed"), mk("d4", half, "declined"))
	n := len(conflicts())
	mu.Unlock()
	if n != 1 {
		t.Fatalf("want exactly 1 clash (a1+b2), got %d", n)
	}
	checkConflicts()
	checkConflicts() // second run: already reported, nothing new
	mu.Lock()
	warned := append([]string{}, db.Warned...)
	mu.Unlock()
	if len(warned) != 1 || warned[0] != "a1|b2" {
		t.Fatalf("reported pairs: %v", warned)
	}
	// Bence moves b2 away: the pair is solved and forgotten
	mu.Lock()
	db.Bookings[1].Time = later
	db.Bookings[1].Date = addDays(date, 1)
	mu.Unlock()
	checkConflicts()
	mu.Lock()
	left := len(db.Warned)
	mu.Unlock()
	if left != 0 {
		t.Fatalf("solved clash still listed: %d", left)
	}
	// saved on purpose with "Mégis mented?": no alarm
	mu.Lock()
	f := mk("e5", tm, "confirmed")
	f.Forced = true
	db.Bookings = append(db.Bookings, f)
	n = len(conflicts())
	mu.Unlock()
	if n != 0 {
		t.Fatalf("a forced booking raised the alarm (%d)", n)
	}
}
