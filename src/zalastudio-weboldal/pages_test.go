package main

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// szallas.html repeats two plan prices; they must match PLANS in preview.js.
func TestSzallasPrices(t *testing.T) {
	js, _ := wwwFS.ReadFile("www/assets/js/preview.js")
	html, _ := wwwFS.ReadFile("www/szallas.html")
	page := strings.ReplaceAll(string(html), "&nbsp;", "")
	for plan, want := range map[string]string{"vallalkozas": `data-p="vallalkozas">%m<`, "rendeles": `data-p="rendeles">%m<`} {
		m := regexp.MustCompile(plan + `: \{ name: [^}]*? m: (\d+), y: (\d+)`).FindStringSubmatch(string(js))
		if m == nil {
			t.Fatal("plan not found in preview.js: ", plan)
		}
		if !strings.Contains(page, strings.Replace(want, "%m", m[1], 1)) {
			t.Errorf("%s: szallas.html does not show %s Ft", plan, m[1])
		}
		if plan == "vallalkozas" && (!strings.Contains(page, `data-year="`+m[2]+`"`) || !strings.Contains(page, "egy évre "+m[2]+" Ft")) {
			t.Errorf("szallas.html: yearly price is not %s Ft", m[2])
		}
	}
}

func TestSzallasRoute(t *testing.T) {
	loadFiles()
	for _, p := range []string{"/szallas", "/szallas/", "/szallas?ej=60&ar=34000"} {
		w := httptest.NewRecorder()
		public(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `id="calcForm"`) {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
}
