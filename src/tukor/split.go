// Tükör – no split: the standby takes over only if the main server is really gone from the
// internet, not just unreachable over Tailscale. Both machines run the same Cloudflare tunnel,
// so if the standby served while the main still did, guests' orders would land on two machines
// and the kitchen would see only half of them.
//
// How: Tükör answers a signed "who are you" on every public host it proxies (/.tukor/who, only
// for a caller that knows the pairing secret). While the standby cannot reach the main over
// Tailscale, it pauses its own Cloudflare Tunnel app (it could only show a wait page anyway), so
// every public request goes to the main. If the main still answers from the internet, the
// standby does not take over. While the standby is in charge, the same check runs: once the
// main answers from the internet, the standby pauses its tunnel so new orders go to the main.
package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	whoPath       = "/.tukor/who"
	publicEvery   = 30 * time.Second // how often the standby asks the internet while the main is unreachable
	tunnelSettle  = 8 * time.Second  // Cloudflare drops a stopped connector within seconds
	hostKeepDays  = 30
	maxCheckHosts = 3
)

func sign(secret string, parts ...string) string {
	m := hmac.New(sha256.New, []byte(secret))
	io.WriteString(m, strings.Join(parts, "|"))
	return hex.EncodeToString(m.Sum(nil))
}

// publicHost: a host name visitors use (not an IP, not a local or Tailscale name).
func publicHost(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	if host, _, err := net.SplitHostPort(h); err == nil {
		h = host
	}
	if h == "" || !strings.Contains(h, ".") || net.ParseIP(strings.Trim(h, "[]")) != nil ||
		strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".ts.net") || strings.HasSuffix(h, ".internal") || h == "localhost" {
		return ""
	}
	return h
}

func (n *Node) noteHost(h string) {
	h = publicHost(h)
	if h == "" {
		return
	}
	n.mu.Lock()
	if n.st.Hosts == nil {
		n.st.Hosts = map[string]time.Time{}
	}
	if time.Since(n.st.Hosts[h]) > time.Hour {
		n.st.Hosts[h] = time.Now()
	}
	n.mu.Unlock()
}

// hostList: known public hosts, most recently seen first (n.mu held).
func (n *Node) hostListLocked() []string {
	type hs struct {
		h string
		t time.Time
	}
	var l []hs
	for h, t := range n.st.Hosts {
		if time.Since(t) < hostKeepDays*24*time.Hour {
			l = append(l, hs{h, t})
		}
	}
	sort.Slice(l, func(i, j int) bool { return l[i].t.After(l[j].t) })
	out := make([]string, 0, len(l))
	for _, x := range l {
		out = append(out, x.h)
	}
	return out
}

// serveWho answers the signed question; false = not for us, let the app have the request.
func (n *Node) serveWho(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != whoPath {
		return false
	}
	c, k := r.URL.Query().Get("c"), r.URL.Query().Get("k")
	n.mu.Lock()
	secret, role, mode := n.cfg.Secret, n.cfg.Role, n.st.Mode
	n.mu.Unlock()
	if secret == "" || len(c) < 16 || len(c) > 64 || !hmac.Equal([]byte(k), []byte(sign(secret, "who", c))) {
		return false
	}
	if role == "primary" {
		mode = "serving"
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, map[string]string{"role": role, "mode": mode, "sig": sign(secret, "me", c, role, mode)})
	return true
}

// The answer is signed, so the certificate need not be checked (the image has no CA list).
var publicClient = &http.Client{Timeout: 6 * time.Second, Transport: &http.Transport{
	TLSClientConfig:   &tls.Config{InsecureSkipVerify: true},
	DisableKeepAlives: true, // a new connection each time, so Cloudflare may pick another connector
	DialContext:       (&net.Dialer{Timeout: 4 * time.Second}).DialContext,
}}

// mainOnline: does the main server answer from the internet right now?
func (n *Node) mainOnline() bool {
	n.mu.Lock()
	secret, hosts := n.cfg.Secret, n.hostListLocked()
	n.mu.Unlock()
	if secret == "" {
		return false
	}
	if len(hosts) > maxCheckHosts {
		hosts = hosts[:maxCheckHosts]
	}
	for _, h := range hosts {
		for try := 0; try < 2; try++ {
			if who(h, secret) == "primary" {
				return true
			}
		}
	}
	return false
}

func who(host, secret string) string {
	b := make([]byte, 16)
	rand.Read(b)
	c := hex.EncodeToString(b)
	u := "https://" + host + whoPath + "?c=" + c + "&k=" + sign(secret, "who", c)
	resp, err := publicClient.Get(u)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var a struct{ Role, Mode, Sig string }
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&a) != nil {
		return ""
	}
	if !hmac.Equal([]byte(a.Sig), []byte(sign(secret, "me", c, a.Role, a.Mode))) {
		return ""
	}
	return a.Role
}

// tunnelApps: the Cloudflare Tunnel app(s) installed on this machine.
func tunnelApps() []string {
	var out []string
	for id, a := range scanApps() {
		if strings.Contains(strings.ToLower(id+" "+a.Name), "cloudflare") {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// pauseTunnel stops this machine's tunnel; true if it was running and is stopped now.
func (n *Node) pauseTunnel(why string) bool {
	n.mu.Lock()
	paused := len(n.st.TunnelPaused) > 0
	n.mu.Unlock()
	if paused {
		return false
	}
	apps := tunnelApps()
	if len(apps) == 0 {
		return false
	}
	var done []string
	for _, a := range apps {
		if err := n.ctl.Stop(a); err == nil {
			done = append(done, a)
		}
	}
	if len(done) == 0 {
		return false
	}
	n.mu.Lock()
	n.st.TunnelPaused = done
	n.mu.Unlock()
	n.save()
	n.event("warn", why+" Szüneteltetem ezen a gépen a Cloudflare Tunnelt, így minden látogató a fő szerverre fut.")
	return true
}

func (n *Node) resumeTunnel(why string) {
	n.mu.Lock()
	apps := n.st.TunnelPaused
	n.mu.Unlock()
	if len(apps) == 0 {
		return
	}
	var failed []string
	for _, a := range apps {
		if err := n.ctl.Start(a); err != nil {
			failed = append(failed, a+": "+err.Error())
		}
	}
	n.mu.Lock()
	n.st.TunnelPaused = nil
	n.mu.Unlock()
	n.save()
	if len(failed) > 0 {
		n.event("bad", "A Cloudflare Tunnel nem indult újra: "+strings.Join(failed, "; "))
		return
	}
	n.event("ok", why+" A Cloudflare Tunnel újra fut ezen a gépen.")
}

// mayTakeOver: called when the main has not answered over Tailscale for a while.
func (n *Node) mayTakeOver() bool {
	n.mu.Lock()
	last := n.lastPublic
	n.mu.Unlock()
	if time.Since(last) < publicEvery {
		return false
	}
	if n.pauseTunnel("Nem érem el a fő szervert a Tailscale-en.") {
		time.Sleep(tunnelSettle)
	}
	online := n.mainOnline()
	n.mu.Lock()
	n.lastPublic = time.Now()
	was := n.mainSeenOnline
	n.mainSeenOnline = online
	n.mu.Unlock()
	if online && !was {
		n.event("bad", "A fő szerver az interneten működik, csak a két gép közti kapcsolat (Tailscale) szakadt meg. Nem veszem át az oldalakat, hogy ne váljanak ketté a rendelések. Nézd meg a Tailscale-t mindkét gépen.")
	}
	return !online
}

// splitCheck: while we serve and the main is unreachable over Tailscale, make sure it is not
// serving too. If it is, step aside: new guests go to the main, what we have is merged at hand-back.
func (n *Node) splitCheck() {
	n.mu.Lock()
	last, paused := n.lastPublic, len(n.st.TunnelPaused) > 0
	n.mu.Unlock()
	if time.Since(last) < publicEvery {
		return
	}
	online := n.mainOnline()
	n.mu.Lock()
	n.lastPublic = time.Now()
	n.mu.Unlock()
	switch {
	case online && !paused:
		n.pauseTunnel("A fő szerver is fogad látogatókat, de a Tailscale-en nem érem el.")
		n.event("bad", "Amit eddig én kaptam (rendelések, üzenetek), megvan nálam; amint a Tailscale újra összeköti a gépeket, visszaadom és összefésülöm.")
	case !online && paused:
		n.resumeTunnel("A fő szerver az interneten sem érhető el, újra én viszem az oldalakat.")
	}
}
