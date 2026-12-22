package main

import (
	"io/fs"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func get(p string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", p, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	handler(w, r)
	return w
}

func TestRouting(t *testing.T) {
	if err := load(fstest.MapFS{
		"www/elso/index.html":        {Data: []byte(`<link href="assets/a.css"><script src="assets/b.js"></script>`)},
		"www/elso/assets/a.css":      {Data: []byte("a{}")},
		"www/elso/assets/b.js":       {Data: []byte("1")},
		"www/masodik/index.html":     {Data: []byte("masodik")},
		"www/masodik/al/index.html":  {Data: []byte("aloldal")},
		"www/masodik/assets/k.webp":  {Data: []byte("kep")},
		"www/masodik/assets/ur.json": {Data: []byte("{}")},
	}); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]struct {
		code int
		loc  string
	}{
		"/": {302, home}, "/elso": {301, "/elso/"}, "/elso/": {200, ""}, "/masodik/al/": {200, ""}, "/masodik/assets/k.webp": {200, ""},
		"/healthz": {200, ""}, "/robots.txt": {200, ""}, "/harmadik/": {404, ""}, "/harmadik": {404, ""}, "/elso/../masodik/x": {404, ""}, "//elso": {301, "/elso/"},
	} {
		w := get(p)
		if w.Code != want.code || w.Header().Get("Location") != want.loc {
			t.Errorf("%s: %d %q, want %d %q", p, w.Code, w.Header().Get("Location"), want.code, want.loc)
		}
		if !strings.Contains(w.Header().Get("X-Robots-Tag"), "noindex") {
			t.Errorf("%s: search engines are not kept out", p)
		}
	}
	// an unknown address must not tell which demos exist
	if b := get("/harmadik/").Body.String(); strings.Contains(b, "elso") || strings.Contains(b, "masodik") {
		t.Error("the not-found page names a demo")
	}
	page := get("/elso/").Body.String()
	m := regexp.MustCompile(`assets/a\.css\?v=[0-9a-f]{16}`).FindString(page)
	if m == "" || !strings.Contains(page, "assets/b.js?v=") {
		t.Fatalf("no version on the page's files: %s", page)
	}
	if c := get("/elso/" + m).Header().Get("Cache-Control"); !strings.Contains(c, "immutable") {
		t.Errorf("versioned file: %q", c)
	}
	w := get("/elso/")
	if w.Header().Get("Cache-Control") != "no-cache" || get("/elso/", "If-None-Match", w.Header().Get("ETag")).Code != 304 {
		t.Error("a page has to be asked again, and answered with 304")
	}
	r := httptest.NewRequest("POST", "/elso/", nil)
	pw := httptest.NewRecorder()
	if handler(pw, r); pw.Code != 405 {
		t.Errorf("POST: %d", pw.Code)
	}
}

// Every demo: noindex, says it is a demo, loads nothing from outside, and every file it names exists.
func TestDemos(t *testing.T) {
	if err := load(wwwFS); err != nil {
		t.Fatal(err)
	}
	if len(demos) == 0 {
		t.Fatal("no demo compiled in")
	}
	src := regexp.MustCompile(`(?:src|href|srcset|data-big)="([^"#]+)"`)
	css := regexp.MustCompile(`url\(["']?([^"')]+)`)
	for d := range demos {
		b, _ := fs.ReadFile(wwwFS, "www/"+d+"/index.html")
		page := string(b)
		if !strings.Contains(page, `name="robots" content="noindex`) || !strings.Contains(strings.ToLower(page), "bemutató") {
			t.Errorf("%s: must be noindex and must say that it is a demo", d)
		}
		for _, tag := range regexp.MustCompile(`<(?:script|link|img|iframe|source)[^>]*>`).FindAllString(page, -1) {
			if strings.HasPrefix(tag, "<img") && !strings.Contains(tag, "alt=") {
				t.Errorf("%s: picture without a description: %s", d, tag)
			}
			if strings.Contains(tag, "//") {
				t.Errorf("%s: loads from outside: %s", d, tag)
			}
		}
		for _, m := range src.FindAllStringSubmatch(page, -1) {
			if strings.Contains(m[1], ":") {
				continue // tel:, mailto:, https:, data:
			}
			for _, one := range strings.Split(m[1], ",") { // srcset names several files
				if p := strings.Fields(one)[0]; files[path.Join("/", d, p)] == nil {
					t.Errorf("%s: missing file %s", d, p)
				}
			}
		}
		for name, f := range files {
			if strings.HasPrefix(name, "/"+d+"/") && strings.HasSuffix(name, ".css") {
				for _, m := range css.FindAllStringSubmatch(string(f.body), -1) {
					if !strings.HasPrefix(m[1], "data:") && files[path.Join(path.Dir(name), m[1])] == nil {
						t.Errorf("%s: missing file %s", name, m[1])
					}
				}
			}
		}
	}
}

// The texts of the Aqua Head Spa demo: German and English have every key of the page.
func TestAquaTexts(t *testing.T) {
	page, err := fs.ReadFile(wwwFS, "www/aqua-head-spa-keszthely/index.html")
	if err != nil {
		t.Skip("demo removed")
	}
	js, _ := fs.ReadFile(wwwFS, "www/aqua-head-spa-keszthely/assets/js/nyelv.js")
	_, rest, _ := strings.Cut(string(js), "\nde: {")
	de, en, ok := strings.Cut(rest, "\nen: {")
	if !ok {
		t.Fatal("de and en blocks not found")
	}
	for _, m := range regexp.MustCompile(`data-i(?:-aria|-alt)?="([^"]+)"`).FindAllStringSubmatch(string(page), -1) {
		for l, s := range map[string]string{"de": de, "en": en} {
			if !strings.Contains(s, `"`+m[1]+`": "`) {
				t.Errorf("%s: %s is missing", l, m[1])
			}
		}
	}
}
