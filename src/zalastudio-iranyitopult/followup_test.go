package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNextStep(t *testing.T) {
	dataDir = t.TempDir()
	at := time.Date(2026, 12, 23, 23, 30, 0, 0, budapestTZ()) // late evening: the Hungarian day counts, not UTC
	for st, want := range map[string]string{"uj": "2026-12-23", "hivtam": "2026-12-25", "bemutato": "2026-12-25", "elkuldve": "2026-12-26", "megrendelte": "", "elutasitotta": "", "terv": ""} {
		l := &Lead{Status: st, Next: "2020-01-01", NextWhat: "régi"}
		if l.setNext(at); l.Next != want || (want == "") != (l.NextWhat == "") {
			t.Errorf("%s: %q %q, want %q", st, l.Next, l.NextWhat, want)
		}
	}
	today := dayOf(time.Now())
	for in, want := range map[string]string{"2020-02-02": today, today: today, "2026-13-01": "", "holnap": "", "": ""} {
		if got, _ := cleanDay(in); got != want {
			t.Errorf("cleanDay(%q) = %q, want %q", in, got, want)
		}
	}
	if _, ok := cleanDay("2199-01-01"); ok {
		t.Error("a day far away was accepted")
	}
	leads = []*Lead{{Status: "elkuldve", History: []Hist{{At: "2026-12-01T10:00:00.000Z"}}}, {Status: "megrendelte", Created: "2026-12-01T10:00:00.000Z"}, {Status: "uj", Next: "2027-01-05"}}
	planOld()
	if leads[0].Next != "2026-12-04" || leads[1].Next != "" || leads[2].Next != "2027-01-05" {
		t.Errorf("old requests: %q %q %q", leads[0].Next, leads[1].Next, leads[2].Next)
	}
}

func TestRemind(t *testing.T) {
	dataDir = t.TempDir()
	old := settings
	defer func() { settings, leads, reminded.Day = old, nil, "" }()
	settings = Settings{NotifyNext: true, NextHour: 16, NtfyURL: "https://ntfy.example/x", DashURL: "https://k.example"}
	leads = []*Lead{{Status: "uj", Next: "2026-12-23", Name: "Titkos Név"}, {Status: "elkuldve", Next: "2026-12-20"}, {Status: "hivtam", Next: "2026-12-24"}, {Status: "megrendelte"}}
	var got []ntfyMsg
	fail := false
	send := func(m ntfyMsg) error {
		if fail {
			return errors.New("offline")
		}
		got = append(got, m)
		return nil
	}
	h := func(d, h int) time.Time { return time.Date(2026, 12, d, h, 5, 0, 0, budapestTZ()) }
	remind(h(23, 15), send) // too early
	remind(h(23, 21), send) // too late
	fail = true
	remind(h(23, 16), send)
	fail = false
	remind(h(23, 17), send) // tried again after the failure
	remind(h(23, 18), send) // only once a day
	if len(got) != 1 || !strings.Contains(got[0].Message, "2 érdeklődőnél") || !strings.Contains(got[0].Message, "3 napja") || got[0].Click != "https://k.example/#teendo" {
		t.Fatalf("%+v", got)
	}
	if strings.Contains(got[0].Title+got[0].Message, "Titkos") {
		t.Error("a name went to the outside notification service")
	}
	remind(h(24, 16), send)
	if len(got) != 2 {
		t.Error("no reminder on the next day")
	}
	leads = nil
	if remind(h(25, 16), send); len(got) != 2 {
		t.Error("a message without anything to do")
	}
	settings.NotifyNext = false
	leads = []*Lead{{Status: "uj", Next: "2026-12-23"}}
	if remind(h(26, 16), send); len(got) != 2 {
		t.Error("a message although it is switched off")
	}
}

func TestAddMany(t *testing.T) {
	dataDir = t.TempDir()
	defer func() { leads = nil }()
	leads = []*Lead{{ID: "1", Business: "Régi Pékség", Phone: "+36 30 123 4567"}}
	added, skipped := addMany("1. Kiss Pékség, Kiss Anna, Zalaszentgrót, 06 30 765 4321\n- Fodrász Zsuzsi – zsuzsi@example.com\n\nrégi pékség\nMásik név; 0630/123-4567\nVirágbolt, facebook.com/viragbolt.zala\n   \n06 20 555 1234")
	if len(added) != 4 || skipped != 2 {
		t.Fatalf("added %d, skipped %d", len(added), skipped)
	}
	a := added[0]
	if a.Business != "Kiss Pékség" || a.Name != "Kiss Anna" || a.City != "Zalaszentgrót" || a.Phone != "06 30 765 4321" || a.Status != "terv" || a.Next != "" || !a.Seen {
		t.Errorf("%+v", a)
	}
	if b := added[1]; b.Business != "Fodrász Zsuzsi" || b.Email != "zsuzsi@example.com" || b.Name != "" {
		t.Errorf("%+v", b)
	}
	if c := added[2]; c.Business != "Virágbolt" || c.Link != "facebook.com/viragbolt.zala" {
		t.Errorf("%+v", c)
	}
	if d := added[3]; d.Business != "06 20 555 1234" || d.Phone != "06 20 555 1234" {
		t.Errorf("%+v", d)
	}
	if len(leads) != 5 || leads[0].Business != "Kiss Pékség" {
		t.Error("order or count of the list")
	}
}
