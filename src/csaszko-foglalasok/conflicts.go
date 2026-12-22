// Csaszko Foglalások – double-booking alarm.
//
// The website can't give one time to two guests: the last check and the save share one lock
// (createWebBooking). Two bookings for the same chair can still appear when bookings from two
// machines are put together after a failover (Tükör), or if a second machine took bookings at the
// same time as this one. So every 30 seconds (and right after start) we look for overlapping
// active bookings from today on. A new pair gets an urgent ntfy push and an e-mail to Bence, and
// the admin app shows a red banner on top until it is sorted out. Pairs Bence saved on purpose
// ("Mégis mented?") are marked Forced and never raise the alarm.

package main

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
)

type clash struct{ A, B *Booking }

func (c clash) key() string {
	ids := []string{c.A.ID, c.B.ID}
	sort.Strings(ids)
	return strings.Join(ids, "|")
}

// conflicts: overlapping active bookings from today on (call with mu held).
func conflicts() []clash {
	today := now().date
	byDay := map[string][]*Booking{}
	for _, b := range db.Bookings {
		if active(b.Status) && b.Date >= today && isTime(b.Time) {
			byDay[b.Date] = append(byDay[b.Date], b)
		}
	}
	var out []clash
	days := make([]string, 0, len(byDay))
	for d := range byDay {
		days = append(days, d)
	}
	sort.Strings(days)
	for _, d := range days {
		list := byDay[d]
		sort.SliceStable(list, func(i, j int) bool { return toMin(list[i].Time) < toMin(list[j].Time) })
		for i := 0; i < len(list); i++ {
			a := list[i]
			for j := i + 1; j < len(list); j++ {
				b := list[j]
				if toMin(b.Time) >= toMin(a.Time)+max(a.Minutes, 1) {
					break // sorted by start: nothing later can overlap a
				}
				if a.Forced || b.Forced {
					continue
				}
				out = append(out, clash{a, b})
			}
		}
	}
	return out
}

// conflictList: what the admin app shows.
func conflictList() []obj {
	out := []obj{}
	for _, c := range conflicts() {
		who := c.A.Name + " és " + c.B.Name
		if c.A.Time != c.B.Time {
			who = c.A.Name + " (" + c.A.Time + ") és " + c.B.Name + " (" + c.B.Time + ")"
		}
		out = append(out, obj{"a": c.A.ID, "b": c.B.ID, "date": c.A.Date, "text": dateLong(c.A.Date) + ", " + c.A.Time + ": " + who})
	}
	return out
}

// checkConflicts raises the alarm once per new pair.
func checkConflicts() {
	mu.Lock()
	cs := conflicts()
	seen := map[string]bool{}
	for _, k := range db.Warned {
		seen[k] = true
	}
	var fresh []clash
	keep := []string{}
	for _, c := range cs {
		k := c.key()
		keep = append(keep, k)
		if !seen[k] {
			a, b := *c.A, *c.B // copies, used after unlock
			fresh = append(fresh, clash{&a, &b})
		}
	}
	changed := len(fresh) > 0 || len(keep) != len(db.Warned)
	db.Warned = keep // pairs that were solved drop out, so a new clash at the same time alarms again
	if changed {
		saveDB()
	}
	s := *settings
	mu.Unlock()

	for _, c := range fresh {
		when := strings.ReplaceAll(c.A.Date, "-", ".") + ". " + c.A.Time
		msg := fmt.Sprintf("%s (%s, %s) és %s (%s, %s) ugyanarra az időre van beírva. Nyisd meg a Foglalásokat, és telefonálj az egyiküknek, hogy áttegyétek.",
			c.A.Name, c.A.Time, c.A.Phone, c.B.Name, c.B.Time, c.B.Phone)
		log.Printf("[clash] %s: %s + %s", when, c.A.ID, c.B.ID)
		if s.NtfyURL != "" {
			// no names or phone numbers here, see notifyAdmin
			ntfyPrio(s.NtfyURL, "Dupla foglalás! "+when, "Két vendég került ugyanarra az időre. Nyisd meg a Foglalásokat, és telefonálj az egyiküknek, hogy áttegyétek.", s.AdminURL, "urgent", "warning")
		}
		if s.SMTP.Host != "" && s.SMTP.User != "" && s.SMTP.Pass != "" && s.NotifyEmail != "" {
			m := &Mail{From: s.SMTP.User, FromName: "Csaszko · Foglalás", To: s.NotifyEmail,
				Subject: "Dupla foglalás: " + when, Text: msg + "\n\n" + s.AdminURL,
				HTML: "<p>" + esc(msg) + "</p>"}
			if s.AdminURL != "" {
				m.HTML += `<p><a href="` + esc(s.AdminURL) + `">Foglalások megnyitása</a></p>`
			}
			if err := sendMail(s.SMTP, m); err != nil {
				log.Print("[mail] clash alarm failed: ", err)
			}
		}
	}
}

func conflictLoop() {
	checkConflicts()
	for range time.Tick(30 * time.Second) {
		checkConflicts()
	}
}
