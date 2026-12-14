package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPublicHost(t *testing.T) {
	for in, want := range map[string]string{
		"vadviragetterem.com":     "vadviragetterem.com",
		"WWW.Zalastudio.hu:443":   "www.zalastudio.hu",
		"100.82.237.74:14747":     "",
		"umbrel.local:4747":       "",
		"localhost:4747":          "",
		"umbrel.tail1234.ts.net":  "",
		"host.docker.internal:80": "",
		"[::1]:80":                "",
	} {
		if got := publicHost(in); got != want {
			t.Errorf("publicHost(%q) = %q, várt: %q", in, got, want)
		}
	}
}

// The standby sees the main through the internet only with the right secret, and the who-path
// is invisible to everyone else.
func TestMainOnline(t *testing.T) {
	main := &Node{cfg: Config{Role: "primary", Secret: "titok"}, st: State{Routes: []Route{{4747, "vadvirag-rendelesek", "sync"}}},
		endpoints: map[int]string{4747: "127.0.0.1:1"}, hits: map[int]int64{}}
	srv := httptest.NewTLSServer(main.proxyHandler(4747))
	defer srv.Close()
	host := srv.Listener.Addr().String()

	sb := &Node{cfg: Config{Role: "standby", Secret: "titok"}, st: State{Hosts: map[string]time.Time{host: time.Now()}}}
	if !sb.mainOnline() {
		t.Fatal("a tartaléknak látnia kell, hogy a fő szerver az interneten válaszol")
	}
	other := &Node{cfg: Config{Role: "standby", Secret: "masik"}, st: State{Hosts: map[string]time.Time{host: time.Now()}}}
	if other.mainOnline() {
		t.Fatal("rossz titokkal nem szabad válaszolnia")
	}
	// without the key the request goes on to the app (here: unreachable → wait page), no JSON answer
	resp, err := srv.Client().Get(srv.URL + whoPath + "?c=0123456789abcdef0123")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("a /.tukor/who kulcs nélkül nem árulhat el semmit")
	}
	// a standby that serves answers "standby": that is not the main
	sbSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		(&Node{cfg: Config{Role: "standby", Secret: "titok"}, st: State{Mode: "active"}}).serveWho(w, r)
	}))
	defer sbSrv.Close()
	if who(sbSrv.Listener.Addr().String(), "titok") != "standby" {
		t.Fatal("a tartalék a saját szerepét mondja")
	}
}

func TestNoteHost(t *testing.T) {
	n := &Node{}
	n.noteHost("vadviragetterem.com")
	n.noteHost("100.82.237.74:14747")
	n.mu.Lock()
	l := n.hostListLocked()
	n.mu.Unlock()
	if strings.Join(l, ",") != "vadviragetterem.com" {
		t.Fatalf("hosts: %v", l)
	}
}
