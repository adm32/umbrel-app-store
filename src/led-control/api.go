// LED Control – the JSON API the page uses, and the guard in front of it.
package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

type server struct {
	m          *Manager
	auth       *Auth
	port       string
	remotePort string
	start      autostarter
}

func (s *server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("POST /api/scan", s.startScan)
	mux.HandleFunc("POST /api/strips", s.addStrip)
	mux.HandleFunc("POST /api/strips/{id}", s.updateStrip)
	mux.HandleFunc("POST /api/strips/{id}/remove", s.removeStrip)
	mux.HandleFunc("POST /api/strips/{id}/set", s.set)
	mux.HandleFunc("POST /api/strips/{id}/identify", s.identify)
	mux.HandleFunc("POST /api/strips/{id}/connect", s.connect)
	mux.HandleFunc("POST /api/strips/{id}/try", s.tryModel)
	mux.HandleFunc("GET /api/strips/{id}/report", s.report)
	mux.HandleFunc("POST /api/autostart", s.setAutostart)
	mux.HandleFunc("POST /api/scenes", s.saveScene)
	mux.HandleFunc("POST /api/scenes/{id}/apply", s.applyScene)
	mux.HandleFunc("POST /api/scenes/{id}/remove", s.removeScene)
	mux.HandleFunc("POST /api/schedule", s.setSchedule)
	mux.HandleFunc("POST /api/sleep", s.setSleep)
	mux.HandleFunc("POST /api/sunrise", s.testSunrise)
}

func (s *server) saveScene(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name string }
	if !readJSON(w, r, &req) {
		return
	}
	sc, err := s.m.SaveScene(req.Name)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"id": sc.ID})
}

func (s *server) applyScene(w http.ResponseWriter, r *http.Request) {
	if err := s.m.ApplyScene(r.PathValue("id")); err != nil {
		writeJSON(w, 404, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) removeScene(w http.ResponseWriter, r *http.Request) {
	if err := s.m.RemoveScene(r.PathValue("id")); err != nil {
		writeJSON(w, 404, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) setSchedule(w http.ResponseWriter, r *http.Request) {
	var sc Schedule
	if !readJSON(w, r, &sc) {
		return
	}
	if err := s.m.SetSchedule(sc); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) setSleep(w http.ResponseWriter, r *http.Request) {
	var req struct{ Minutes int }
	if !readJSON(w, r, &req) {
		return
	}
	s.m.StartSleep(time.Duration(clamp(req.Minutes, 0, 180)) * time.Minute)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// testSunrise plays the wake-up light quickly, to see what it looks like.
func (s *server) testSunrise(w http.ResponseWriter, r *http.Request) {
	s.m.StartSunrise(time.Minute)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid request"})
		return false
	}
	return true
}

type stripOut struct {
	Strip
	Online     bool     `json:"online"`
	Connecting bool     `json:"connecting"`
	Error      string   `json:"error,omitempty"`
	NotStrip   string   `json:"notStrip,omitempty"` // answered, but isn't an LED strip: what it looks like
	Effects    []Effect `json:"effects"`
}

func (s *server) state(w http.ResponseWriter, r *http.Request) {
	strips := []stripOut{}
	for _, st := range s.m.store.list() {
		o := stripOut{Strip: st}
		if wk := s.m.worker(st.ID); wk != nil {
			o.Online, o.Connecting, o.Error = wk.status()
			o.NotStrip = wk.isNotStrip()
		}
		md, _ := modelByID(st.Model)
		o.Effects = effectSets[md.Effects]
		strips = append(strips, o)
	}
	running, scanErr, seen := s.m.scanSnapshot()
	if seen == nil {
		seen = []seenOut{}
	}
	local := !isRemote(r, s.remotePort)
	out := map[string]any{
		"version":   version,
		"bluetooth": map[string]any{"ok": s.m.btErr == "", "error": s.m.btErr},
		"strips":    strips,
		"scan":      map[string]any{"running": running, "error": scanErr, "devices": seen, "seconds": int(scanTime / time.Second)},
		"models":    modelList(),
		"live":      liveEffects,
		"scenes":    s.m.sceneList(),
		"timers":    s.m.scheduleInfo(time.Now()),
		"local":     local,
		"remote":    map[string]any{"port": s.remotePort, "password": s.auth.enabled()},
	}
	if local {
		// Only the home address learns the PC's addresses and the start-up setting.
		out["urls"] = lanURLs(s.port)
		out["autostart"] = map[string]any{"supported": s.start.supported(), "on": s.start.enabled()}
	}
	writeJSON(w, 200, out)
}

func (s *server) startScan(w http.ResponseWriter, r *http.Request) {
	if s.m.btErr != "" {
		writeJSON(w, 503, map[string]string{"error": s.m.btErr})
		return
	}
	s.m.StartScan(scanTime)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) addStrip(w http.ResponseWriter, r *http.Request) {
	var req struct{ Addr, Name, AdvName string }
	if !readJSON(w, r, &req) {
		return
	}
	st, err := s.m.Add(r.Context(), req.Addr, req.Name, req.AdvName)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, st)
}

func (s *server) updateStrip(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name, Model string
		Tune        *Tune
	}
	if !readJSON(w, r, &req) {
		return
	}
	if err := s.m.Update(r.PathValue("id"), req.Name, req.Model, req.Tune); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) removeStrip(w http.ResponseWriter, r *http.Request) {
	if err := s.m.Remove(r.PathValue("id")); err != nil {
		writeJSON(w, 404, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) set(w http.ResponseWriter, r *http.Request) {
	var c SetCmd
	if !readJSON(w, r, &c) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	errs := s.m.Set(ctx, r.PathValue("id"), c, r.URL.Query().Get("nowait") == "")
	code := 200
	if len(errs) > 0 {
		code = 502
	}
	writeJSON(w, code, map[string]any{"ok": len(errs) == 0, "errors": errs})
}

func (s *server) identify(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if err := s.m.Identify(ctx, r.PathValue("id")); err != nil {
		writeJSON(w, 502, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) connect(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if err := s.m.Connect(ctx, r.PathValue("id")); err != nil {
		writeJSON(w, 502, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) tryModel(w http.ResponseWriter, r *http.Request) {
	var req struct{ Model string }
	if !readJSON(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if err := s.m.TryModel(ctx, r.PathValue("id"), req.Model); err != nil {
		writeJSON(w, 502, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) report(w http.ResponseWriter, r *http.Request) {
	text, err := s.m.Report(r.PathValue("id"))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"text": text})
}

func (s *server) setAutostart(w http.ResponseWriter, r *http.Request) {
	if isRemote(r, s.remotePort) {
		writeJSON(w, 403, map[string]string{"error": "Change this on the PC itself."})
		return
	}
	var req struct{ On bool }
	if !readJSON(w, r, &req) {
		return
	}
	if err := s.start.set(req.On); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- guard ----------

// isRemote: the request came in on the remote listener, or through a Cloudflare tunnel.
func isRemote(r *http.Request, remotePort string) bool {
	if r.Header.Get("Cf-Connecting-Ip") != "" || r.Header.Get("Cf-Ray") != "" {
		return true
	}
	if a, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok && remotePort != "" {
		if _, p, err := net.SplitHostPort(a.String()); err == nil && p == remotePort {
			return true
		}
	}
	return false
}

// homeHost tells whether the Host header is a home-network name, so a web page on the internet
// can't reach the password-free port by pointing its own domain at the PC (DNS rebinding).
func homeHost(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	if net.ParseIP(host) != nil || host == "localhost" || (host != "" && !strings.Contains(host, ".")) {
		return true
	}
	for _, suf := range []string{".local", ".lan", ".home", ".internal", ".home.arpa", ".localdomain", ".ts.net"} {
		if strings.HasSuffix(host, suf) {
			return true
		}
	}
	return false
}

func (s *server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remote := isRemote(r, s.remotePort)
		if remote && isHTTPS(r) {
			w.Header().Set("Strict-Transport-Security", "max-age=15552000")
		}
		if !remote && !homeHost(r.Host) {
			http.Error(w, "Use the PC's home-network address, or the remote address.", http.StatusForbidden)
			return
		}
		// A page on another site can't send this header, so it can't press buttons here.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-LED") != "1" {
			writeJSON(w, 403, map[string]string{"error": "forbidden"})
			return
		}
		p := r.URL.Path
		switch {
		case p == "/api/auth" && r.Method == http.MethodGet:
			writeJSON(w, 200, map[string]bool{"remote": remote, "enabled": s.auth.enabled(), "loggedIn": !remote || s.auth.valid(r)})
			return
		case p == "/api/login" && r.Method == http.MethodPost:
			s.login(w, r)
			return
		case p == "/api/logout" && r.Method == http.MethodPost:
			w.Header().Add("Set-Cookie", sessionCookie(r, "", 0))
			writeJSON(w, 200, map[string]bool{"ok": true})
			return
		case p == "/api/password" && r.Method == http.MethodPost:
			if remote {
				writeJSON(w, 403, map[string]string{"error": "The password can only be set at home (on the PC or your Wi-Fi)."})
				return
			}
			s.setPassword(w, r)
			return
		}
		if remote && strings.HasPrefix(p, "/api/") && !s.auth.valid(r) {
			writeJSON(w, 401, map[string]string{"error": "login"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	if !s.auth.enabled() {
		writeJSON(w, 403, map[string]string{"error": "No password yet. Open LED Control at home and set one under Settings."})
		return
	}
	ip := clientIP(r)
	if s.auth.tooMany("ip:"+ip, 8, 15*time.Minute) || s.auth.tooMany("all", 40, time.Hour) {
		writeJSON(w, 429, map[string]string{"error": "Too many wrong tries. Try again in 15 minutes."})
		return
	}
	var req struct{ Password string }
	if !readJSON(w, r, &req) {
		return
	}
	if !s.auth.check(req.Password) {
		s.auth.fail("ip:" + ip)
		s.auth.fail("all")
		time.Sleep(400 * time.Millisecond)
		writeJSON(w, 401, map[string]string{"error": "Wrong password."})
		return
	}
	w.Header().Add("Set-Cookie", sessionCookie(r, s.auth.newSession(), sessionDays*86400))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *server) setPassword(w http.ResponseWriter, r *http.Request) {
	var req struct{ Password string }
	if !readJSON(w, r, &req) {
		return
	}
	if n := utf8.RuneCountInString(req.Password); n < minPassword || n > 200 {
		writeJSON(w, 400, map[string]string{"error": "Use at least 6 characters."})
		return
	}
	if err := s.auth.setPassword(req.Password); err != nil {
		writeJSON(w, 500, map[string]string{"error": "Could not save the password."})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// lanURLs lists the addresses other devices at home can open.
func lanURLs(port string) []string {
	var out []string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		ipn, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipn.IP.To4()
		if ip == nil || !ip.IsPrivate() {
			continue
		}
		out = append(out, "http://"+ip.String()+":"+port)
	}
	if out == nil {
		out = []string{}
	}
	return out
}
