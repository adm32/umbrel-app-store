// Apartman Alma 713 – website server (Go, standard library only).
//
// Serves the site compiled into the program from www/. The booking request on the page is
// a demo for now; when the booking app is ready, /api/ will be passed through to it here
// (same as the Csaszko website).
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

const csp = "default-src 'self'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'"

var types = map[string]string{
	".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".js": "application/javascript; charset=utf-8",
	".svg": "image/svg+xml", ".woff": "font/woff", ".woff2": "font/woff2", ".webp": "image/webp", ".jpg": "image/jpeg",
	".jpeg": "image/jpeg", ".png": "image/png", ".txt": "text/plain; charset=utf-8", ".ico": "image/x-icon",
}

type file struct {
	body, gz []byte
	ctype    string
	etag     string
	long     bool // fonts and images: cached for a week
}

var files = map[string]*file{}

func load() {
	err := fs.WalkDir(wwwFS, "www", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(wwwFS, p)
		if err != nil {
			return err
		}
		ext := strings.ToLower(path.Ext(p))
		f := &file{ctype: types[ext]}
		if f.ctype == "" {
			f.ctype = "application/octet-stream"
		}
		f.long = !(ext == ".html" || ext == ".css" || ext == ".js" || ext == ".txt")
		setBody(f, b)
		files["/"+strings.TrimPrefix(p, "www/")] = f
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	// Cache busting: the page asks for assets/css/site.css?v=<hash> (and the same for every .css
	// and .js), so an older browser or Cloudflare copy is never combined with a newer page.
	if idx := files["/index.html"]; idx != nil {
		b := string(idx.body)
		for name, f := range files {
			if ext := path.Ext(name); ext == ".css" || ext == ".js" {
				rel := strings.TrimPrefix(name, "/")
				b = strings.ReplaceAll(b, `"`+rel+`"`, `"`+rel+`?v=`+strings.Trim(f.etag, `"`)+`"`)
			}
		}
		setBody(idx, []byte(b))
	}
}

func setBody(f *file, b []byte) {
	f.body = b
	sum := sha256.Sum256(b)
	f.etag = `"` + hex.EncodeToString(sum[:8]) + `"`
	f.gz = nil
	if !strings.HasPrefix(f.ctype, "text/") && !strings.Contains(f.ctype, "javascript") && f.ctype != "image/svg+xml" && f.ctype != "font/woff" {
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

func securityHeaders(h http.Header) {
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), interest-cohort=()")
	h.Set("Content-Security-Policy", csp)
}

func static(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(405)
		return
	}
	p := r.URL.Path
	if p == "/" || p == "" {
		p = "/index.html"
	}
	f := files[path.Clean(p)]
	if f == nil {
		// unknown addresses go to the front page
		w.Header().Set("Location", "/")
		w.WriteHeader(302)
		return
	}
	h := w.Header()
	securityHeaders(h)
	h.Set("Content-Type", f.ctype)
	h.Set("ETag", f.etag)
	h.Set("Vary", "Accept-Encoding")
	if r.URL.Query().Get("v") != "" && p != "/index.html" {
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else if f.long {
		h.Set("Cache-Control", "public, max-age=604800")
	} else {
		h.Set("Cache-Control", "no-cache") // always revalidate (cheap 304), so an update shows at once
	}
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, f.etag) {
		w.WriteHeader(304)
		return
	}
	body := f.body
	if f.gz != nil && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		h.Set("Content-Encoding", "gzip")
		body = f.gz
	}
	w.WriteHeader(200)
	if r.Method != "HEAD" {
		w.Write(body)
	}
}

func main() {
	load()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", static)
	srv := &http.Server{
		Addr: ":" + port, Handler: mux,
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 120 * time.Second,
	}
	log.Printf("Apartman Alma 713 on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
