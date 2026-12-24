package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Headers about the visitor's origin only pass when the tunnel or the other Umbrel sends them.
func TestOnlyTunnelSaysOrigin(t *testing.T) {
	var got http.Header
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.Header.Clone() }))
	defer app.Close()
	_, docker, _ := net.ParseCIDR("10.21.0.0/16")
	n := &Node{cfg: Config{Role: "primary"}, st: State{StandbyIP: "100.92.1.1", Writes: map[int64]int{}, Routes: []Route{{4761, "adam-core-iranyitopult", "sync"}}},
		endpoints: map[int]string{4761: app.Listener.Addr().String()}, hits: map[int]int64{}, dockerNets: []*net.IPNet{docker}}
	h := n.proxyHandler(4761)
	send := func(peer string) http.Header {
		got = nil
		r := httptest.NewRequest("POST", "http://kezelo.example.hu/login", nil)
		r.RemoteAddr = net.JoinHostPort(peer, "40000")
		for _, k := range []string{"Cf-Connecting-Ip", "Cf-Ray", "X-Forwarded-For", "X-Real-Ip"} {
			r.Header.Set(k, "203.0.113.7")
		}
		r.Header.Set("X-Tukor-Hop", "1")
		h.ServeHTTP(httptest.NewRecorder(), r)
		if got == nil {
			t.Fatal(peer, ": the request didn't arrive")
		}
		return got
	}
	for _, ok := range []string{"10.21.0.17", "127.0.0.1", "100.92.1.1"} {
		if g := send(ok); g.Get("Cf-Connecting-Ip") != "203.0.113.7" || g.Get("Cf-Ray") == "" {
			t.Errorf("%s: a real visitor's address got lost: %v", ok, g)
		}
	}
	for _, bad := range []string{"192.168.0.44", "100.70.3.4", "2001:db8::5"} {
		if g := send(bad); g.Get("Cf-Connecting-Ip") != "" || g.Get("Cf-Ray") != "" || g.Get("X-Real-Ip") != "" || g.Get("X-Forwarded-For") != bad {
			t.Errorf("%s: a made-up address passed: %v", bad, g)
		}
	}
	n.dockerNets = nil
	if g := send("10.21.0.17"); g.Get("Cf-Connecting-Ip") == "" {
		t.Error("without Docker's answer nothing may be removed")
	}
}

func TestPrivateAppsStayHome(t *testing.T) {
	for _, id := range []string{"adam-hub", "adam-voice", "adam-tv-remote", "adam-router", "home-assistant", "nextcloud"} {
		if m := defaultMode(id); m != "off" {
			t.Errorf("%s: %s", id, m)
		}
	}
	for _, id := range []string{"adam-admcore", "adam-csaszko-foglalasok", "vadvirag-rendelesek", "adm-esszencia"} {
		if m := defaultMode(id); m != "sync" {
			t.Errorf("%s: %s", id, m)
		}
	}
	n := &Node{cfg: Config{Apps: map[string]string{"adam-hub": "sync", "adam-voice": "sync", "adam-szikra": "sync", "adam-tv-remote": "forward"}}}
	if !n.keepHome() || n.cfg.Apps["adam-hub"] != "off" || n.cfg.Apps["adam-voice"] != "off" || n.cfg.Apps["adam-szikra"] != "sync" || n.cfg.Apps["adam-tv-remote"] != "off" {
		t.Fatal(n.cfg.Apps)
	}
	n.cfg.Apps["adam-hub"] = "sync" // chosen by hand later: stays
	if n.keepHome() || n.cfg.Apps["adam-hub"] != "sync" {
		t.Fatal(n.cfg.Apps)
	}
}

func TestOwnPortsStayClosed(t *testing.T) {
	compose := "    ports:\n      - \"127.0.0.1:10300:10300\"\n      - \"4773:8082\"\n      - 0.0.0.0:4781:8082\n"
	var got []string
	for _, m := range reMapped.FindAllStringSubmatch(compose, -1) {
		got = append(got, m[1])
	}
	if len(got) != 2 || got[0] != "4773" || got[1] != "4781" {
		t.Fatal(got)
	}
}
