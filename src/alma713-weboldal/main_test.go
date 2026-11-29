package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, p string, hdr ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("GET", p, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	static(w, r)
	return w
}

func TestSite(t *testing.T) {
	load()
	w := get(t, "/")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Alma 713") {
		t.Fatalf("front page: %d", w.Code)
	}
	body := w.Body.String()
	for _, a := range []string{"assets/css/site.css?v=", "assets/js/app.js?v=", "assets/js/lang.js?v="} {
		if !strings.Contains(body, a) {
			t.Errorf("no cache-busted %s", a)
		}
	}
	if w.Header().Get("Content-Security-Policy") == "" {
		t.Error("no CSP")
	}
	if g := get(t, "/assets/css/site.css", "Accept-Encoding", "gzip"); g.Header().Get("Content-Encoding") != "gzip" {
		t.Error("css not gzipped")
	}
	if g := get(t, "/nincs-ilyen"); g.Code != http.StatusFound {
		t.Errorf("unknown path: %d", g.Code)
	}
	// every file the page refers to must exist
	for _, ref := range []string{"assets/img/logo.svg", "assets/img/foto/01-terasz.jpg", "assets/fonts/lora.woff", "favicon.svg"} {
		if files["/"+ref] == nil {
			t.Errorf("missing %s", ref)
		}
	}
}
