// Zala Studio Bemutatók – the demo sites we show to people before they decide.
//
// Every folder in www/ is one demo: www/<name>/index.html is served at /<name>/. All of them share one
// program and one public address, so a new demo needs only an update, no new app and no new Cloudflare
// hostname. The bare address leads to zalastudio.hu and an unknown one says nothing about the others, so
// nobody finds another business's demo. Search engines are kept out.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

//go:embed www
var wwwFS embed.FS

const home = "https://zalastudio.hu/"

const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self' mailto:; frame-ancestors 'self'"

var types = map[string]string{
	".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8",
	".svg": "image/svg+xml", ".woff": "font/woff", ".woff2": "font/woff2", ".webp": "image/webp", ".jpg": "image/jpeg", ".png": "image/png",
	".txt": "text/plain; charset=utf-8",
}

type file struct {
	body, gz []byte
	ctype    string
	etag     string
	long     bool // fonts and images: cached for a week
}

var files = map[string]*file{} // "/name/assets/site.css"
var demos = map[string]bool{}  // "name"

func load(fsys fs.FS) error {
	files, demos = map[string]*file{}, map[string]bool{}
	err := fs.WalkDir(fsys, "www", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		ext := strings.ToLower(path.Ext(p))
		f := &file{ctype: types[ext], long: ext == ".woff" || ext == ".woff2" || ext == ".webp" || ext == ".jpg" || ext == ".png" || ext == ".svg"}
		if f.ctype == "" {
			f.ctype = "application/octet-stream"
		}
		f.set(b)
		name := strings.TrimPrefix(p, "www")
		files[name] = f
		if dir, base := path.Split(name); base == "index.html" && strings.Count(dir, "/") == 2 {
			demos[strings.Trim(dir, "/")] = true
		}
		return nil
	})
	if err != nil {
		return err
	}
	// Cache busting: a page asks for its .css and .js as name?v=<hash>, so a new page is never shown
	// with an old copy of them.
	for d := range demos {
		idx := files["/"+d+"/index.html"]
		b := string(idx.body)
		for name, f := range files {
			if rel, ok := strings.CutPrefix(name, "/"+d+"/"); ok && (strings.HasSuffix(rel, ".css") || strings.HasSuffix(rel, ".js")) {
				b = strings.ReplaceAll(b, `"`+rel+`"`, `"`+rel+`?v=`+strings.Trim(f.etag, `"`)+`"`)
			}
		}
		idx.set([]byte(b))
	}
	return nil
}

func (f *file) set(b []byte) {
	f.body, f.gz = b, nil
	sum := sha256.Sum256(b)
	f.etag = `"` + hex.EncodeToString(sum[:8]) + `"`
	if !strings.HasPrefix(f.ctype, "text/") && f.ctype != "image/svg+xml" {
		return
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	zw.Write(b)
	zw.Close()
	if buf.Len() < len(b) {
		f.gz = buf.Bytes()
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	h.Set("Content-Security-Policy", csp)
	h.Set("X-Robots-Tag", "noindex, nofollow")
	if r.Method != "GET" && r.Method != "HEAD" {
		h.Set("Allow", "GET, HEAD")
		w.WriteHeader(405)
		return
	}
	p := r.URL.Path
	switch {
	case p == "/":
		http.Redirect(w, r, home, http.StatusFound)
		return
	case p == "/healthz":
		w.Write([]byte("ok"))
		return
	case p == "/robots.txt":
		h.Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("User-agent: *\nDisallow: /\n"))
		return
	case demos[strings.Trim(p, "/")] && !strings.HasSuffix(p, "/"):
		w.Header().Set("Location", "/"+strings.Trim(p, "/")+"/") // relative links need the slash
		w.WriteHeader(http.StatusMovedPermanently)
		return
	case strings.HasSuffix(p, "/"):
		p += "index.html"
	}
	f := files[p]
	if f == nil {
		h.Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(404)
		w.Write([]byte(`<!doctype html><html lang="hu"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Nincs ilyen bemutató</title><body style="font:18px/1.6 system-ui;margin:15vh auto;max-width:420px;padding:0 24px"><h1 style="font-size:28px">Ez a bemutató nem elérhető</h1><p>Nézd meg, hogy a teljes linket másoltad-e be. Ha igen, írj nekünk: <a href="mailto:info@zalastudio.hu">info@zalastudio.hu</a></p>`))
		return
	}
	h.Set("Content-Type", f.ctype)
	h.Set("ETag", f.etag)
	h.Set("Vary", "Accept-Encoding")
	switch {
	case r.URL.Query().Get("v") != "" && !strings.HasSuffix(p, ".html"):
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	case f.long:
		h.Set("Cache-Control", "public, max-age=604800")
	default:
		h.Set("Cache-Control", "no-cache") // always asked again (cheap 304), so a change shows at once
	}
	if m := r.Header.Get("If-None-Match"); m != "" && strings.Contains(m, f.etag) {
		w.WriteHeader(304)
		return
	}
	body := f.body
	if f.gz != nil && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		body = f.gz
	}
	if r.Method != "HEAD" {
		w.Write(body)
	}
}

func main() {
	if err := load(wwwFS); err != nil {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr: ":" + port, Handler: http.HandlerFunc(handler),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 120 * time.Second,
	}
	log.Printf("Zala Studio Bemutatók on :%s, %d demo(s)", port, len(demos))
	log.Fatal(srv.ListenAndServe())
}
