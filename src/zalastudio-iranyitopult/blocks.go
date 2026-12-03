// Zala Studio Irányítópult – blocking unwanted senders (the same idea as the Vadvirág ordering app):
//
//   - "Kéretlen – letiltás" on a request: it disappears together with the sender's other new,
//     untouched requests, and for 30 days the website refuses requests from the same phone
//     number, e-mail, device (IP hash) or browser (cookie hash).
//   - The list is kept here (data/tiltott.json) and sent to the website with the rest of its
//     settings (pushConfig), on every change and every 5 minutes. The website checks it.
//   - POST /alert on the internal port: the website reports that someone hit its limits; we pass it
//     on through ntfy (at most every 30 minutes).

package main

import (
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Block struct {
	Kind  string    `json:"kind"`  // tel | mail | client | visitor
	Value string    `json:"value"` // phone (last 9 digits) / e-mail are shown in the list; client/visitor are hashes
	Label string    `json:"label"` // whose request it was
	At    time.Time `json:"at"`
	Until time.Time `json:"until"`
}

const blockDays = 30

var (
	blockMu sync.Mutex
	hashRe  = regexp.MustCompile(`^[0-9a-f]{16}$`)
)

// guestHash: the website's client / visitor hash, or "" if it doesn't look like one.
func guestHash(s string) string {
	if s = strings.ToLower(strings.TrimSpace(s)); hashRe.MatchString(s) {
		return s
	}
	return ""
}

// phoneKey: last 9 digits, like the website (guard.go) – "" if too short.
func phoneKey(p string) string {
	var d []byte
	for i := 0; i < len(p); i++ {
		if p[i] >= '0' && p[i] <= '9' {
			d = append(d, p[i])
		}
	}
	if len(d) < 6 {
		return ""
	}
	if len(d) > 9 {
		d = d[len(d)-9:]
	}
	return string(d)
}

type guestKeys struct{ tel, mail, client, visitor string }

func keysOf(l *Lead) guestKeys {
	return guestKeys{phoneKey(l.Phone), strings.ToLower(strings.TrimSpace(l.Email)), l.Client, l.Visitor}
}

func (g guestKeys) same(o guestKeys) bool {
	return (g.tel != "" && g.tel == o.tel) || (g.mail != "" && g.mail == o.mail) ||
		(g.client != "" && g.client == o.client) || (g.visitor != "" && g.visitor == o.visitor)
}

// call with blockMu held
func loadBlocks() []Block {
	var bs []Block
	readJSON("tiltott.json", &bs)
	now := time.Now()
	keep := []Block{}
	for _, b := range bs {
		if now.Before(b.Until) {
			keep = append(keep, b)
		}
	}
	return keep
}

// call with blockMu held
func saveBlocks(bs []Block) {
	if len(bs) > 1000 {
		bs = bs[len(bs)-1000:]
	}
	if err := writeJSON("tiltott.json", bs); err != nil {
		log.Print("blocks: could not save: ", err)
	}
}

func addBlocks(g guestKeys, label string) {
	blockMu.Lock()
	defer blockMu.Unlock()
	bs := loadBlocks()
	now := time.Now()
	for _, kv := range [][2]string{{"tel", g.tel}, {"mail", g.mail}, {"client", g.client}, {"visitor", g.visitor}} {
		if kv[1] != "" {
			bs = append(bs, Block{Kind: kv[0], Value: kv[1], Label: label, At: now, Until: now.Add(blockDays * 24 * time.Hour)})
		}
	}
	saveBlocks(bs)
}

// blocksForSite: what the website needs (no labels).
func blocksForSite() []map[string]any {
	blockMu.Lock()
	defer blockMu.Unlock()
	out := []map[string]any{}
	for _, b := range loadBlocks() {
		out = append(out, map[string]any{"kind": b.Kind, "value": b.Value, "until": b.Until})
	}
	return out
}

type blockRow struct {
	Label string    `json:"label"`
	Tel   string    `json:"tel,omitempty"`
	Mail  string    `json:"mail,omitempty"`
	At    time.Time `json:"at"`
	Until time.Time `json:"until"`
}

// blockList: one row per blocked sender, newest first (for the Settings tab).
func blockList() []blockRow {
	blockMu.Lock()
	bs := loadBlocks()
	blockMu.Unlock()
	by := map[string]*blockRow{}
	var order []string
	for _, b := range bs {
		x := by[b.Label]
		if x == nil {
			x = &blockRow{Label: b.Label, At: b.At, Until: b.Until}
			by[b.Label] = x
			order = append(order, b.Label)
		}
		switch b.Kind {
		case "tel":
			x.Tel = b.Value
		case "mail":
			x.Mail = b.Value
		}
	}
	out := make([]blockRow, 0, len(order))
	for i := len(order) - 1; i >= 0; i-- {
		out = append(out, *by[order[i]])
	}
	return out
}

// blockLead: call with mu held. Removes the request and the sender's other new, untouched
// requests (never one with a payment), then blocks the sender. Returns how many were removed.
func blockLead(l *Lead) (int, string) {
	g := keysOf(l)
	label := firstNonEmpty(l.Business, l.Name, "névtelen")
	if l.Business != "" && l.Name != "" {
		label = l.Business + " (" + l.Name + ")"
	}
	label = cut(label, 80) + " · " + time.Now().In(budapestTZ()).Format("01.02. 15:04")
	n := 0
	out := leads[:0]
	for _, x := range leads {
		if x == l || (x.Status == "uj" && x.Pay == nil && x.Source != "kezi" && g.same(keysOf(x))) {
			n++
			continue
		}
		out = append(out, x)
	}
	leads = out
	saveLeads()
	return n, label
}

func unblock(label string) bool {
	blockMu.Lock()
	defer blockMu.Unlock()
	bs := loadBlocks()
	keep := bs[:0]
	for _, b := range bs {
		if b.Label != label {
			keep = append(keep, b)
		}
	}
	found := len(keep) != len(bs)
	saveBlocks(keep)
	return found
}

// ---------- flood alert from the website ----------

var (
	alertMu   sync.Mutex
	alertLast time.Time
)

func floodAlert(w http.ResponseWriter) {
	alertMu.Lock()
	if time.Since(alertLast) < 30*time.Minute {
		alertMu.Unlock()
		w.WriteHeader(204)
		return
	}
	alertLast = time.Now()
	alertMu.Unlock()
	log.Print("alert: the website is limiting a flood of requests")
	m := ntfyMsg{Title: "Gyanúsan sok ajánlatkérés", Message: "Valaki rövid idő alatt sok kérést küldene a zalastudio.hu-n. A weboldal korlátozza. Ha kéretlen kéréseket látsz, a kérésnél a „Kéretlen – letiltás” gombbal eltüntetheted és letilthatod.", Tags: []string{"warning"}, Priority: 4}
	mu.Lock()
	if settings.DashURL != "" {
		m.Click = strings.TrimRight(settings.DashURL, "/") + "/"
	}
	mu.Unlock()
	if err := ntfy(m); err != nil {
		log.Print("ntfy: ", err)
		w.WriteHeader(502) // the website then tries its own ntfy
		return
	}
	w.WriteHeader(204)
}
