// Hub shows everything Ádám owns in one place: the PC, this Umbrel, the batteries and lights from
// Home Assistant, the websites and what is being played. The program on the PC is in adm32/hub.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

const version = "1.3.1"

//go:embed web
var webFiles embed.FS

type Hub struct {
	store    *Store
	home     *Home
	pc       *PC
	remote   *Remote
	sites    *Sites
	machine  *Machine
	lastSeen atomic.Int64 // When someone last looked at the page
}

func newHub(folder string) (*Hub, error) {
	store, err := openStore(folder)
	if err != nil {
		return nil, err
	}
	h := &Hub{store: store, home: newHome(store), sites: newSites(store), machine: &Machine{folder: folder}}
	h.pc = newPC(store, h.readings, h.home.Do)
	h.remote = newRemote(h.pc)
	return h, nil
}

// readings are for the desktop of the PC, without what was hidden on the page.
func (h *Hub) readings() Readings {
	home, hidden := h.home.State(), h.store.Settings().Hidden
	var r Readings
	r.Home.Problem, r.Home.Batteries, r.Home.Things = home.Problem, home.Batteries, []Thing{}
	for _, thing := range home.Things {
		if !slices.Contains(hidden, thing.ID) {
			r.Home.Things = append(r.Home.Things, thing)
		}
	}
	r.Machine, r.Play.Days = h.machine.State(), h.store.Play(time.Now()).Days
	return r
}

func (h *Hub) watching() bool { return time.Since(time.Unix(h.lastSeen.Load(), 0)) < 15*time.Second }

// page is behind Umbrel's login.
func (h *Hub) page() http.Handler {
	mux := http.NewServeMux()
	files, _ := fs.Sub(webFiles, "web")
	mux.Handle("GET /", http.FileServerFS(files))
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		h.lastSeen.Store(time.Now().Unix())
		settings := h.store.Settings()
		writeJSON(w, map[string]any{
			"version":  version,
			"home":     h.home.State(),
			"pc":       h.pc.State(),
			"play":     h.store.Play(time.Now()),
			"machine":  h.machine.State(),
			"sites":    h.sites.State(),
			"hidden":   settings.Hidden,
			"order":    settings.Order,
			"paper":    h.store.PaperHash(),
			"agent":    "4841",
			"homeURL":  settings.HomeURL,
			"homeSet":  settings.HomeToken != "",
			"wake":     settings.Wake,
			"allSites": settings.Sites,
		})
	})
	mux.HandleFunc("GET /api/icon/{id}", func(w http.ResponseWriter, r *http.Request) {
		serveBlob(w, r, h.store.Icon(r.PathValue("id")))
	})
	mux.HandleFunc("GET /api/paper", func(w http.ResponseWriter, r *http.Request) { serveBlob(w, r, h.store.Paper()) })

	action(mux, "home", h.home.Do)
	action(mux, "pc", func(in struct{ Command string }) error { return h.pc.Send(in.Command) })
	action(mux, "wake", func(struct{}) error { return h.home.Wake(h.pc.MAC()) })
	action(mux, "order", func(in struct{ Order []string }) error {
		return h.store.Change(func(s *Settings) { s.Order = in.Order })
	})
	action(mux, "hidden", func(in struct{ Hidden []string }) error {
		return h.store.Change(func(s *Settings) { s.Hidden = in.Hidden })
	})
	action(mux, "sites", func(in struct{ Sites []Site }) error {
		sites, err := cleanSites(in.Sites)
		if err != nil {
			return err
		}
		defer h.sites.Check()
		return h.store.Change(func(s *Settings) { s.Sites = sites })
	})
	action(mux, "homeassistant", func(in struct{ URL, Token, Wake string }) error { return h.home.Setup(in.URL, in.Token, in.Wake) })
	mux.HandleFunc("POST /api/pair", guard(func(w http.ResponseWriter, r *http.Request) {
		key := h.pc.Pair()
		h.remote.Forget()
		writeJSON(w, map[string]string{"key": key})
	}))
	mux.HandleFunc("POST /api/remote", guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"ticket": h.remote.ticket()})
	}))
	mux.HandleFunc("GET /api/remote/{ticket}", h.remote.phone)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self' ws: wss:; frame-ancestors 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if w.Header().Set("Cache-Control", "no-cache"); strings.HasPrefix(r.URL.Path, "/api/state") {
			w.Header().Set("Cache-Control", "no-store")
		}
		mux.ServeHTTP(w, r)
	})
}

// guard only lets the page itself in. Other websites can't send this header.
func guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Hub") != "1" {
			http.Error(w, "Only the page can do that", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func action[T any](mux *http.ServeMux, name string, do func(T) error) {
	mux.HandleFunc("POST /api/"+name, guard(func(w http.ResponseWriter, r *http.Request) {
		var in T
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
			http.Error(w, "That isn't valid", http.StatusBadRequest)
			return
		}
		if err := do(in); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	}))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}

func serveBlob(w http.ResponseWriter, r *http.Request, content []byte) {
	kind := http.DetectContentType(content)
	if content == nil || !strings.HasPrefix(kind, "image/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable") // The address changes with the picture
	w.Write(content)
}

func environment(name, otherwise string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return otherwise
}

func main() {
	hub, err := newHub(environment("DATA_DIR", "data"))
	if err != nil {
		log.Fatal(err)
	}
	go hub.home.Run(context.Background(), hub.watching, hub.pc.Desktop)
	go hub.sites.Run(context.Background())
	agent := &http.Server{Addr: ":" + environment("AGENT_PORT", "8082"), Handler: hub.pc.Handler(hub.watching, hub.remote), ReadTimeout: time.Minute, WriteTimeout: time.Minute}
	page := &http.Server{Addr: ":" + environment("PORT", "8080"), Handler: hub.page(), ReadHeaderTimeout: 5 * time.Second}
	go func() { log.Fatal(agent.ListenAndServe()) }()
	log.Printf("Hub %s", version)
	log.Fatal(page.ListenAndServe())
}
