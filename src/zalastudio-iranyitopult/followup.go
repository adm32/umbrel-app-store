// Zala Studio Irányítópult – the next step: every open request has a day when Ádám has to do something
// with it, so nobody is left waiting. A new status sets the next day by itself (steps), he can change it,
// and once a day an ntfy message says how many people are due. Also: adding many names at once.

package main

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"
)

type step struct {
	days int
	what string
}

// Days until the next step after a status change. Statuses that are not here are closed or have no day.
var steps = map[string]step{
	"uj":       {0, "Válaszolni neki"},
	"hivtam":   {2, "Elkezdeni a bemutatót"},
	"bemutato": {2, "Elküldeni a bemutatót"},
	"elkuldve": {3, "Megkérdezni, mit szól hozzá"},
}

const dayFmt = "2006-01-02"

func dayOf(t time.Time) string { return t.In(budapestTZ()).Format(dayFmt) }

// setNext plans the next step for the request's status, counted from the given time. Call with mu held.
func (l *Lead) setNext(from time.Time) {
	s, ok := steps[l.Status]
	if !ok {
		l.Next, l.NextWhat = "", ""
		return
	}
	l.Next, l.NextWhat = dayOf(from.In(budapestTZ()).AddDate(0, 0, s.days)), s.what
}

// cleanDay accepts a day from today to a year ahead; an earlier one becomes today.
func cleanDay(s string) (string, bool) {
	if _, err := time.Parse(dayFmt, s); err != nil {
		return "", false
	}
	now := time.Now()
	if t := dayOf(now); s < t {
		return t, true
	}
	return s, s <= dayOf(now.AddDate(1, 0, 0))
}

// planOld gives a next step to open requests saved before this feature, counted from their last status change.
func planOld() {
	n := 0
	for _, l := range leads {
		if _, open := steps[l.Status]; !open || l.Next != "" {
			continue
		}
		at := l.Created
		if len(l.History) > 0 {
			at = l.History[len(l.History)-1].At
		}
		t, err := time.Parse(time.RFC3339, at)
		if err != nil {
			t = time.Now()
		}
		l.setNext(t)
		n++
	}
	if n > 0 {
		saveLeads()
	}
}

// ---------- daily reminder ----------

var reminded struct {
	Day string `json:"day"`
}

// dueCount: how many open requests are due by the given day, and how many days the oldest one is late.
func dueCount(today string) (n, late int) {
	t0, _ := time.Parse(dayFmt, today)
	for _, l := range leads {
		if l.Next == "" || l.Next > today {
			continue
		}
		n++
		if t, err := time.Parse(dayFmt, l.Next); err == nil {
			late = max(late, int(t0.Sub(t).Hours()/24))
		}
	}
	return n, late
}

func dueMessage(n, late int) string {
	msg := fmt.Sprintf("Ma %d érdeklődőnél van teendőd.", n)
	if late > 0 {
		msg += fmt.Sprintf(" A legrégebbi %d napja vár.", late)
	}
	return msg
}

// remind sends the day's message once, between the chosen hour and nine in the evening. No names in it.
func remind(now time.Time, send func(ntfyMsg) error) {
	now = now.In(budapestTZ())
	today := now.Format(dayFmt)
	mu.Lock()
	s, done := settings, reminded.Day == today
	n, late := dueCount(today)
	mu.Unlock()
	if done || !s.NotifyNext || s.NtfyURL == "" || now.Hour() < s.NextHour || now.Hour() >= 21 {
		return
	}
	if n > 0 {
		m := ntfyMsg{Title: "Mai teendők", Message: dueMessage(n, late), Tags: []string{"bell"}, Priority: 4}
		if s.DashURL != "" {
			m.Click = strings.TrimRight(s.DashURL, "/") + "/#teendo"
		}
		if err := send(m); err != nil {
			log.Print("reminder: ", err) // tried again in ten minutes
			return
		}
	}
	mu.Lock()
	reminded.Day = today
	writeJSON("emlekezteto.json", reminded)
	mu.Unlock()
}

func remindLoop() {
	time.Sleep(30 * time.Second)
	for {
		remind(time.Now(), ntfy)
		time.Sleep(10 * time.Minute)
	}
}

// ---------- many names at once ----------

var (
	bulkMail  = regexp.MustCompile(`[^\s,;<>()]+@[^\s,;<>()]+\.[A-Za-z]{2,}`)
	bulkLink  = regexp.MustCompile(`(?i)\b(?:https?://|www\.|(?:m\.)?facebook\.com/|instagram\.com/)[^\s,;]+`)
	bulkPhone = regexp.MustCompile(`(?:\+|\b0)\d[\d /()-]{6,}\d`)
	bulkLead  = regexp.MustCompile(`^\s*(?:[-*•–]|\d{1,3}[.)])\s+`)
	bulkSep   = regexp.MustCompile(`\s*[,;\t|]\s*|\s+[-–]\s+`)
)

// parseLine reads one line such as "Kiss Pékség, Kiss Anna, Zalaszentgrót, 06 30 123 4567": phone, e-mail and
// link are found anywhere, the rest is business, name and town in this order.
func parseLine(s string) (d leadIn, ok bool) {
	s = bulkLead.ReplaceAllString(clean(s, 400), "")
	take := func(re *regexp.Regexp) string {
		m := re.FindString(s)
		if m != "" {
			s = strings.Replace(s, m, ",", 1)
		}
		return strings.TrimSpace(m)
	}
	d.Email, d.Link, d.Phone = take(bulkMail), take(bulkLink), take(bulkPhone)
	var rest []string
	for _, p := range bulkSep.Split(s, -1) {
		if p = strings.Trim(p, " .:"); p != "" {
			rest = append(rest, p)
		}
	}
	for i, to := range []*string{&d.Business, &d.Name, &d.City} {
		if i < len(rest) {
			*to = rest[i]
		}
	}
	if d.Business == "" {
		d.Business = firstNonEmpty(d.Email, d.Phone, d.Link)
	}
	d.Status = "terv"
	return d, d.Business != ""
}

func digitsOf(s string) string {
	s = regexp.MustCompile(`\D`).ReplaceAllString(s, "")
	return s[max(0, len(s)-8):] // +36 30…, 06 30… and 30… are the same number
}

// addMany adds a request per line and skips who is already there. Call with mu held.
func addMany(text string) (added []*Lead, skipped int) {
	same := func(a, b *Lead) bool {
		return strings.EqualFold(a.Business, b.Business) || (a.Email != "" && strings.EqualFold(a.Email, b.Email)) ||
			(len(digitsOf(a.Phone)) == 8 && digitsOf(a.Phone) == digitsOf(b.Phone))
	}
	for _, line := range strings.Split(text, "\n") {
		d, ok := parseLine(line)
		if !ok || len(added) >= 200 {
			continue
		}
		l, dup := sanitize(d, true), false
		for _, x := range append(added, leads...) {
			dup = dup || same(l, x)
		}
		if dup {
			skipped++
			continue
		}
		added = append(added, l)
	}
	if len(added) > 0 {
		leads = append(append([]*Lead{}, added...), leads...)
		saveLeads()
	}
	return added, skipped
}
