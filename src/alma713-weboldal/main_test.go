package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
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
	// every file the page and the stylesheet refer to must exist (src, srcset, data-big, url())
	refs := regexp.MustCompile(`(?:assets/[\w./-]+|favicon\.svg)`).FindAllString(body, -1)
	for _, u := range regexp.MustCompile(`url\("\.\./([\w./-]+)"\)`).FindAllStringSubmatch(string(files["/assets/css/site.css"].body), -1) {
		refs = append(refs, "assets/"+u[1])
	}
	if len(refs) < 20 {
		t.Errorf("only %d asset references found", len(refs))
	}
	for _, ref := range refs {
		if files["/"+ref] == nil {
			t.Errorf("missing %s", ref)
		}
	}
}

// German and English have every key that the page asks for, and no key is left over from an older page.
func TestTexts(t *testing.T) {
	load()
	page, js := string(files["/index.html"].body), string(files["/assets/js/lang.js"].body)
	_, rest, _ := strings.Cut(js, "\n  de: {")
	de, rest, _ := strings.Cut(rest, "\n  en: {")
	en, _, ok := strings.Cut(rest, "\n  js: {")
	if !ok {
		t.Fatal("de, en and js blocks not found")
	}
	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`data-i(?:-aria|-alt|-ph)?="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		used[m[1]] = true
	}
	for l, s := range map[string]string{"de": de, "en": en} {
		have := map[string]bool{}
		for _, m := range regexp.MustCompile(`"([a-z][\w.]*)": "`).FindAllStringSubmatch(s, -1) {
			if have[m[1]] {
				t.Errorf("%s: %s is there twice", l, m[1])
			}
			have[m[1]] = true
			if !used[m[1]] {
				t.Errorf("%s: %s is not used", l, m[1])
			}
		}
		for k := range used {
			if !have[k] {
				t.Errorf("%s: %s is missing", l, k)
			}
		}
	}
}
