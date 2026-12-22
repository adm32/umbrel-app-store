// Zala Studio Irányítópult – the password (PBKDF2 hash) and who is asking (address, internet or home).
// The login itself, the phone code and the limit on wrong tries are in gate.go.

package main

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

func hashPw(pw, salt string) string {
	k, _ := pbkdf2.Key(sha256.New, pw, []byte(salt), 210000, 32)
	return hex.EncodeToString(k)
}
func hasPassword() bool {
	mu.Lock()
	defer mu.Unlock()
	return auth.Hash != "" && auth.Algo == "pbkdf2"
}

// changeAuth saves a changed copy of the login data, and uses it only if the save worked.
func changeAuth(change func(*Auth)) error {
	mu.Lock()
	defer mu.Unlock()
	a := auth
	change(&a)
	if err := writeJSON("jelszo.json", a); err != nil {
		return err
	}
	auth = a
	return nil
}

// setPassword also makes a new signing secret, so every login made with the old password ends.
func setPassword(pw string) error {
	salt := randHex(16)
	hash := hashPw(pw, salt)
	return changeAuth(func(a *Auth) {
		a.Algo, a.Salt, a.Hash, a.Secret, a.Set = "pbkdf2", salt, hash, randHex(32), nowISO()
	})
}
func newSecret() error        { return changeAuth(func(a *Auth) { a.Secret = randHex(32) }) }
func saveTwoFA(t TwoFA) error { return changeAuth(func(a *Auth) { a.TwoFA = t }) }
func checkPassword(pw string) bool {
	mu.Lock()
	a := auth
	mu.Unlock()
	if a.Hash == "" || a.Algo != "pbkdf2" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(hashPw(pw, a.Salt)), []byte(a.Hash)) == 1
}

func secure(r *http.Request) bool {
	return r.Header.Get("X-Forwarded-Proto") == "https" || r.Header.Get("Cf-Connecting-Ip") != ""
}

// clientIP: forwarded addresses are only believed from inside the Umbrel (app proxy, Cloudflare
// Tunnel). Cloudflare always overwrites its own header. In X-Forwarded-For only the last address was
// written by our own proxy; the ones before it are whatever the caller sent.
func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		h = r.RemoteAddr
	}
	if p := net.ParseIP(h); p == nil || !(p.IsLoopback() || p.IsPrivate()) {
		return h
	}
	if v := strings.TrimSpace(r.Header.Get("Cf-Connecting-Ip")); v != "" {
		return v
	}
	if l := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ","); strings.TrimSpace(l[len(l)-1]) != "" {
		return strings.TrimSpace(l[len(l)-1])
	}
	return h
}

// addrKey: what the tries are counted by. For IPv6 the /64 network, because one machine may use any
// address inside it.
func addrKey(ip string) string {
	if a, err := netip.ParseAddr(ip); err == nil && a.Is6() && !a.Is4In6() {
		if p, err := a.WithZone("").Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip
}

// Requests from the public internet carry a header that the visitor can't remove (Cloudflare Tunnel,
// Tailscale Funnel). The first password may only be set from home, and only these need a phone code.
func fromInternet(r *http.Request) bool {
	return r.Header.Get("Cf-Connecting-Ip") != "" || r.Header.Get("Tailscale-Funnel-Request") != ""
}
