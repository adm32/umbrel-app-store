package main

// Limit on wrong passwords, and who is really asking. The same file is in csaszko-foglalasok and
// szikra; change both.
//
//   - A try is reserved before the password is checked, so guesses sent at the same moment count too.
//   - Every address has its own limit, and all unknown devices share one. Devices that logged in
//     before have their own, and home and internet are counted apart, so a stranger who keeps
//     guessing can't lock the owner out.

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const (
	addrTries  = 8 // wrong tries from one address or known device in addrWindow
	addrWindow = 15 * time.Minute
	poolTries  = 40 // of all unknown devices together in poolWindow
	poolWindow = time.Hour
)

type tryLimit struct {
	mu sync.Mutex
	m  map[string][]time.Time
}

func countSince(list []time.Time, now time.Time, d time.Duration) (n int) {
	for _, t := range list {
		if now.Sub(t) < d {
			n++
		}
	}
	return
}

// take reserves a try. A good password gives it back with the returned function.
func (l *tryLimit) take(key, pool string, now time.Time) (giveBack func(), ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil {
		l.m = map[string][]time.Time{}
	}
	for k, list := range l.m {
		keep := list[:0]
		for _, t := range list {
			if now.Sub(t) < poolWindow {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(l.m, k)
		} else {
			l.m[k] = keep
		}
	}
	if countSince(l.m[key], now, addrWindow) >= addrTries || pool != "" && len(l.m[pool]) >= poolTries {
		return nil, false
	}
	keys := []string{key}
	if pool != "" {
		keys = append(keys, pool)
	}
	for _, k := range keys {
		l.m[k] = append(l.m[k], now)
	}
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		for _, k := range keys {
			if n := len(l.m[k]); n > 0 {
				l.m[k] = l.m[k][:n-1]
			}
		}
	}, true
}

// attempt: device is the id of a browser that logged in before, or "".
func (l *tryLimit) attempt(r *http.Request, device string) (giveBack func(), ok bool) {
	if device != "" {
		return l.take("dev:"+device, "", time.Now())
	}
	pool := "*home"
	if fromInternet(r) {
		pool = "*net"
	}
	return l.take(pool+":"+addrKey(clientIP(r)), pool, time.Now())
}

// dockerRange: where Docker puts its networks by default. Home routers don't use it.
var _, dockerRange, _ = net.ParseCIDR("172.16.0.0/12")

// ownNetwork: the address is this container or its neighbour (Umbrel's app proxy, Tükör, the
// tunnel). Only these may say in a header who the visitor is; a device on the Wi-Fi may not.
func ownNetwork(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || dockerRange.Contains(ip) {
		return true
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.Contains(ip) {
			return true
		}
	}
	return false
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		h = r.RemoteAddr
	}
	if !ownNetwork(net.ParseIP(h)) {
		return h
	}
	// Cloudflare always overwrites this one
	if v := strings.TrimSpace(r.Header.Get("Cf-Connecting-Ip")); v != "" {
		return v
	}
	// the last address is what our own proxy saw, the ones before it can be made up
	if v := r.Header.Values("X-Forwarded-For"); len(v) > 0 {
		all := strings.Split(strings.Join(v, ","), ",")
		if ip := strings.TrimSpace(all[len(all)-1]); ip != "" {
			return ip
		}
	}
	return h
}

// fromInternet: the visitor came through Cloudflare. Nobody outside can leave these headers out.
func fromInternet(r *http.Request) bool {
	return r.Header.Get("Cf-Connecting-Ip") != "" || r.Header.Get("Cf-Ray") != ""
}

// addrKey: one IPv6 customer has a whole /64 network, so that counts as one address.
func addrKey(ip string) string {
	if a, err := netip.ParseAddr(ip); err == nil && a.Is6() && !a.Is4In6() {
		if p, err := a.Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip
}

// weakPassword: the ones that are tried first by whoever wants to get in.
func weakPassword(pw string, names ...string) bool {
	p := strings.ToLower(strings.TrimSpace(pw))
	seen := map[rune]bool{}
	for _, c := range p {
		seen[c] = true
	}
	if len(seen) < 5 {
		return true
	}
	rest := p
	for _, w := range append(names, "jelszo", "jelszó", "password", "passwort", "qwertz", "qwerty", "asdfgh", "admin", "umbrel", "123456789", "12345678", "1234567", "123456", "12345", "1234", "abc", "2024", "2025", "2026", "2027") {
		rest = strings.ReplaceAll(rest, w, "")
	}
	return len([]rune(strings.Trim(rest, "0123456789 .,!?-_"))) < 4 && len([]rune(rest)) < 6
}
