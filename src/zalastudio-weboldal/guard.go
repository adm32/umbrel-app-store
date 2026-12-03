// Zala Studio weboldal – protection against floods of fake requests (the same rules as the
// Vadvirág ordering app, src/rendelesek/guard.go in umbrel_vadvirag):
//
//   - Counted per guest: phone number, e-mail, browser (cookie, only if accepted) and device
//     (IP address). One phone / e-mail / browser may send at most 3 requests in 10 minutes and
//     6 in a day; one IP address 5 and 15 (on mobile data many people share one address).
//     All together at most 30 an hour, so a flood can never bury the Irányítópult.
//   - The same request twice (double tap, resend) is only saved once.
//   - An unwanted sender can be blocked for 30 days with one button in the Irányítópult; it sends
//     the list here in POST /config ("blocks").
//   - When someone hits a limit we say so once (at most every 30 minutes): through the
//     Irányítópult's ntfy, or this app's ntfy fallback when the Irányítópult can't be reached.
//
// IP addresses are never stored, only a short hash (clientKey). Forwarded addresses are only
// believed when the request comes from inside the Umbrel (Cloudflare Tunnel, app proxy, Tükör).
// The legally required withdrawal form (/elallas) is never blocked, only rate limited.

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ---------- who is sending ----------

func internalIP(ip net.IP) bool { return ip != nil && (ip.IsLoopback() || ip.IsPrivate()) }

// realIP: the visitor's address. Headers set by a proxy are only trusted from inside the Umbrel,
// so nobody can dodge the limits by sending a made-up X-Forwarded-For from outside.
func realIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if !internalIP(net.ParseIP(host)) {
		return host
	}
	if v := strings.TrimSpace(r.Header.Get("Cf-Connecting-Ip")); v != "" {
		return v
	}
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		return strings.TrimSpace(strings.Split(v, ",")[0])
	}
	return host
}

func shortHash(kind, v string) string {
	h := sha256.Sum256([]byte("zalastudio-" + kind + "|" + v))
	return hex.EncodeToString(h[:8])
}

// clientKey: hash of the visitor's public IP address ("" for addresses inside the network, so
// they are never all lumped together).
func clientKey(r *http.Request) string {
	ip := realIP(r)
	if p := net.ParseIP(ip); p == nil || internalIP(p) {
		return ""
	}
	return shortHash("client", ip)
}

// visitorKey: hash of the website cookie (only when the visitor accepted cookies).
func visitorKey(r *http.Request) string {
	if id := visitorID(r); id != "" {
		return shortHash("visitor", id)
	}
	return ""
}

// phoneKey: the last 9 digits ("+36 30 123 4567" and "06301234567" are the same); "" if too short.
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

type guest struct{ tel, mail, client, visitor string }

func guestOf(r *http.Request, phone, email string) guest {
	return guest{phoneKey(phone), strings.ToLower(strings.TrimSpace(email)), clientKey(r), visitorKey(r)}
}

func (g guest) keys() []string {
	var out []string
	for _, k := range [][2]string{{"tel", g.tel}, {"mail", g.mail}, {"client", g.client}, {"visitor", g.visitor}} {
		if k[1] != "" {
			out = append(out, k[0]+":"+k[1])
		}
	}
	return out
}

// ---------- limits ----------

type window struct {
	d time.Duration
	n int
}

var (
	guestLimits = []window{{10 * time.Minute, 3}, {24 * time.Hour, 6}}
	ipLimits    = []window{{10 * time.Minute, 5}, {24 * time.Hour, 15}} // looser: shared mobile addresses
	totalLimit  = window{time.Hour, 30}
)

type guard struct {
	mu    sync.Mutex
	hits  map[string][]time.Time
	all   []time.Time
	dups  map[string]time.Time
	alert time.Time
	last  time.Time
}

var gd = &guard{hits: map[string][]time.Time{}, dups: map[string]time.Time{}}

// over: has any of the guest's keys reached its limit? (does not count)
func (g *guard) over(keys []string, now time.Time) bool {
	for _, k := range keys {
		ws := guestLimits
		if strings.HasPrefix(k, "client:") {
			ws = ipLimits
		}
		for _, w := range ws {
			n := 0
			for _, t := range g.hits[k] {
				if now.Sub(t) < w.d {
					n++
				}
			}
			if n >= w.n {
				return true
			}
		}
	}
	return false
}

// tidy drops old entries now and then (call with mu held).
func (g *guard) tidy(now time.Time) {
	if now.Sub(g.last) < 10*time.Minute {
		return
	}
	g.last = now
	for k, ts := range g.hits {
		keep := ts[:0]
		for _, t := range ts {
			if now.Sub(t) < 24*time.Hour {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(g.hits, k)
		} else {
			g.hits[k] = keep
		}
	}
	for k, t := range g.dups {
		if now.Sub(t) > 10*time.Minute {
			delete(g.dups, k)
		}
	}
}

// Answers for the visitor. The page and the no-JS error page add "Írj nekünk: info@zalastudio.hu" after them.
const (
	msgBlocked = "Online most nem tudjuk fogadni a kérésedet."
	msgGuest   = "Rövid időn belül már több kérésed is beérkezett, ezeket megkaptuk."
	msgTotal   = "Most nagyon sok kérés érkezik, próbáld újra kicsit később."
)

// admit decides about a request that passed validation.
// dup=true: the same request arrived in the last 10 minutes, answer "ok" and don't save it again.
// code>0: refuse with this status and message.
func admit(g guest, content string) (dup bool, code int, msg string) {
	if blocked(g) {
		return false, 403, msgBlocked
	}
	now := time.Now()
	dk := shortHash("dup", g.tel+"|"+g.mail+"|"+g.client+"|"+g.visitor+"|"+content)
	gd.mu.Lock()
	defer gd.mu.Unlock()
	gd.tidy(now)
	if t, ok := gd.dups[dk]; ok && now.Sub(t) < 10*time.Minute {
		return true, 0, ""
	}
	keys := g.keys()
	if gd.over(keys, now) {
		gd.alertLocked(now)
		return false, 429, msgGuest
	}
	keep := gd.all[:0]
	for _, t := range gd.all {
		if now.Sub(t) < totalLimit.d {
			keep = append(keep, t)
		}
	}
	gd.all = keep
	if len(gd.all) >= totalLimit.n {
		gd.alertLocked(now)
		return false, 429, msgTotal
	}
	gd.all = append(gd.all, now)
	for _, k := range keys {
		gd.hits[k] = append(gd.hits[k], now)
	}
	gd.dups[dk] = now
	return false, 0, ""
}

// alertLocked: someone hit a limit – tell Ádám once (at most every 30 minutes).
func (g *guard) alertLocked(now time.Time) {
	if now.Sub(g.alert) < 30*time.Minute {
		return
	}
	g.alert = now
	log.Print("guard: too many requests from one source – limited")
	go func() {
		u := strings.TrimSuffix(dashIngest, "/ingest") + "/alert"
		b, _ := json.Marshal(map[string]string{"kind": "flood"})
		if resp, err := httpc.Post(u, "application/json", bytes.NewReader(b)); err == nil {
			resp.Body.Close()
			if resp.StatusCode < 300 {
				return
			}
		}
		notifyText("Gyanúsan sok ajánlatkérés", "Valaki rövid idő alatt sok kérést küldene a zalastudio.hu-n. A weboldal korlátozza. Ha kéretlen kéréseket látsz, az Irányítópultban a kérésnél a „Kéretlen – letiltás” gombbal eltüntetheted és letilthatod.")
	}()
}

// ---------- blocked senders (list kept by the Irányítópult) ----------

type Block struct {
	Kind  string    `json:"kind"` // tel | mail | client | visitor
	Value string    `json:"value"`
	Until time.Time `json:"until"`
}

// cleanBlocks keeps valid, unexpired entries (at most 2000).
func cleanBlocks(in []Block) []Block {
	now := time.Now()
	out := []Block{}
	for _, b := range in {
		b.Value = cut(strings.ToLower(strings.TrimSpace(b.Value)), 120)
		switch b.Kind {
		case "tel", "mail", "client", "visitor":
		default:
			continue
		}
		if b.Value != "" && now.Before(b.Until) && len(out) < 2000 {
			out = append(out, b)
		}
	}
	return out
}

func blocked(g guest) bool {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	now := time.Now()
	for _, b := range config.Blocks {
		if now.After(b.Until) {
			continue
		}
		switch {
		case b.Kind == "tel" && g.tel != "" && b.Value == g.tel,
			b.Kind == "mail" && g.mail != "" && b.Value == g.mail,
			b.Kind == "client" && g.client != "" && b.Value == g.client,
			b.Kind == "visitor" && g.visitor != "" && b.Value == g.visitor:
			return true
		}
	}
	return false
}
