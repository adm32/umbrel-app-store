// Tükör – how many wrong passwords one address may try.
package main

import (
	"net"
	"net/http"
	"net/netip"
	"sync"
	"time"
)

const (
	tryWindow = 15 * time.Minute
	tryMax    = 8 // wrong passwords from one address in tryWindow
)

type limiter struct {
	mu    sync.Mutex
	tries map[string][]time.Time
}

// take reserves one try before the password is checked, so many guesses sent at the same moment
// count too. A right password gives every try of the address back with clear.
func (l *limiter) take(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.tries == nil {
		l.tries = map[string][]time.Time{}
	}
	for k, list := range l.tries {
		keep := list[:0]
		for _, t := range list {
			if now.Sub(t) < tryWindow {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(l.tries, k)
		} else {
			l.tries[k] = keep
		}
	}
	if len(l.tries[key]) >= tryMax {
		return false
	}
	l.tries[key] = append(l.tries[key], now)
	return true
}

func (l *limiter) clear(key string) {
	l.mu.Lock()
	delete(l.tries, key)
	l.mu.Unlock()
}

// addrKey: the caller's address; for IPv6 the /64 network, because one machine may use any address
// inside it. Forwarding headers are not believed: Tükör's page is opened directly.
func addrKey(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		h = r.RemoteAddr
	}
	if a, err := netip.ParseAddr(h); err == nil && a.Is6() && !a.Is4In6() {
		if p, err := a.WithZone("").Prefix(64); err == nil {
			return p.String()
		}
	}
	return h
}
