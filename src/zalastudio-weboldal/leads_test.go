package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// The short form: one field for phone or e-mail, one for the business name or its link; it works
// with JavaScript (JSON) and without it (a plain form).
func TestShortRequest(t *testing.T) {
	resetGuard(t)
	post := func(ctype, body, ip string) int {
		r := httptest.NewRequest("POST", "/api/ajanlatkeres", strings.NewReader(body))
		r.Header.Set("Content-Type", ctype)
		r.RemoteAddr = ip + ":1234"
		w := httptest.NewRecorder()
		handleLead(w, r)
		return w.Code
	}
	last := func() Lead {
		obMu.Lock()
		defer obMu.Unlock()
		if len(outbox) == 0 {
			t.Fatal("nothing was saved")
		}
		return outbox[len(outbox)-1].Lead
	}
	js := "application/json"
	if c := post(js, `{"forras":"urlap","src":"rovid","nev":"Kiss Anna","elerhetoseg":"06 30 123 4567","vallalkozas":"Kiss Pékség","adatkezeles":"igen"}`, "203.0.113.1"); c != 200 {
		t.Fatalf("phone and name: %d", c)
	}
	if l := last(); l.Phone != "06 30 123 4567" || l.Email != "" || l.Business != "Kiss Pékség" || l.Link != "" || l.Source != "urlap" || l.Entry != "rovid" {
		t.Errorf("%+v", l)
	}
	if c := post("application/x-www-form-urlencoded", "forras=urlap&src=rovid&nev=Nagy+Bela&elerhetoseg=Bela%40Example.com&vallalkozas=facebook.com%2Fnagypanzio&adatkezeles=igen", "203.0.113.2"); c != 303 {
		t.Fatalf("plain form with a link: %d", c)
	}
	if l := last(); l.Email != "bela@example.com" || l.Phone != "" || l.Link != "facebook.com/nagypanzio" || l.Business != "" {
		t.Errorf("%+v", l)
	}
	for name, body := range map[string]string{
		"no contact":  `{"forras":"urlap","nev":"Kiss Anna","elerhetoseg":"majd hívom","vallalkozas":"Valami","adatkezeles":"igen"}`,
		"bad e-mail":  `{"forras":"urlap","nev":"Kiss Anna","elerhetoseg":"anna@","vallalkozas":"Valami","adatkezeles":"igen"}`,
		"no business": `{"forras":"urlap","nev":"Kiss Anna","elerhetoseg":"06301234599","vallalkozas":"","adatkezeles":"igen"}`,
		"no consent":  `{"forras":"urlap","nev":"Kiss Anna","elerhetoseg":"06301234598","vallalkozas":"Valami"}`,
	} {
		if c := post(js, body, "203.0.113.3"); c != 422 {
			t.Errorf("%s: %d", name, c)
		}
	}
	for s, want := range map[string]bool{"nagypanzio.hu": true, "www.valami.com/x": true, "https://m.facebook.com/profile.php?id=1": true, "Dr. Kovács Kft.": false, "Kiss és Társa": false, "Fodrászat": false, "St. Hubertus": false} {
		if linkRe.MatchString(s) != want {
			t.Errorf("%q: link? want %v", s, want)
		}
	}
}
