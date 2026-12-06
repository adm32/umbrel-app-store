package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func hx(b []byte) string { return hex.EncodeToString(b) }

func TestStandardFrames(t *testing.T) {
	m, _ := modelByID("elk")
	cases := map[string][]byte{
		"7e0004f00001ff00ef": m.power(true),
		"7e0004000000ff00ef": m.power(false),
		"7e000503ff800000ef": m.color(RGB{255, 128, 0}),
		"7e000132ff00ff00ef": m.bright(50),
		"7e00038a03000000ef": m.effect(0x8a),
		"7e00026400000000ef": m.speed(100),
	}
	for want, got := range cases {
		if hx(got) != want {
			t.Errorf("got %s, want %s", hx(got), want)
		}
	}
	if hx(m.bright(250)) != "7e000164ff00ff00ef" {
		t.Errorf("brightness not clamped: %s", hx(m.bright(250)))
	}
}

func TestEveryModelBuildsNineByteFrames(t *testing.T) {
	for _, m := range models {
		for _, f := range [][]byte{m.power(true), m.power(false), m.color(RGB{1, 2, 3}), m.bright(10), m.effect(0x87), m.speed(5)} {
			if len(f) != 9 || f[0] != 0x7e || f[8] != 0xef {
				t.Errorf("%s: bad frame %s", m.ID, hx(f))
			}
		}
		if len(effectSets[m.Effects]) == 0 {
			t.Errorf("%s: no effects", m.ID)
		}
	}
}

func TestDetectModel(t *testing.T) {
	cases := []struct {
		name, id string
		ok       bool
	}{
		{"ELK-BLEDOM", "elk", true},
		{"ELK-BLEDOM   ", "elk", true},
		{"elk-bledob", "bledob", true},
		{"ELK-BLEDOM0E", "bledob", true},
		{"ELK-BLEDDM", "bleddm", true},
		{"ELK-BLE", "elk-ble", true},
		{"MELK-OA10", "melk", true},
		{"LEDBLE-12", "ledble", true},
		{"Mystery", "elk", false},
	}
	for _, c := range cases {
		id, ok := detectModel(c.name)
		if id != c.id || ok != c.ok {
			t.Errorf("%q: got %s %v, want %s %v", c.name, id, ok, c.id, c.ok)
		}
	}
	if !looksLikeLED("ELK-BLEDOM") || looksLikeLED("Galaxy Buds") {
		t.Error("looksLikeLED")
	}
}

func TestParseHex(t *testing.T) {
	for in, want := range map[string]RGB{"#ff8800": {255, 136, 0}, "00FF00": {0, 255, 0}, "#f80": {255, 136, 0}} {
		if got, ok := parseHex(in); !ok || got != want {
			t.Errorf("%s: %v", in, got)
		}
	}
	if _, ok := parseHex("nope"); ok {
		t.Error("accepted nonsense")
	}
}

func ptr[T any](v T) *T { return &v }

func TestPlan(t *testing.T) {
	st := Strip{Model: "elk", State: State{On: false, Mode: "color", Color: RGB{255, 255, 255}, Brightness: 80, Speed: 50}}
	// A colour on a strip that is off switches it on first.
	kind, frames, next, err := plan(st, SetCmd{Color: ptr("#ff0000")})
	if err != nil || kind != "" || len(frames) != 3 || hx(frames[0]) != "7e0004f00001ff00ef" || hx(frames[2]) != "7e000150ff00ff00ef" ||
		!next.On || next.Color != (RGB{255, 0, 0}) {
		t.Fatalf("colour on an off strip: %q %v %+v %v", kind, frames, next, err)
	}
	st.State.On = true
	kind, frames, _, _ = plan(st, SetCmd{Brightness: ptr(40)})
	if kind != "bright" || len(frames) != 1 {
		t.Fatalf("brightness: %q %d", kind, len(frames))
	}
	kind, frames, next, _ = plan(st, SetCmd{On: ptr(false)})
	if kind != "power" || hx(frames[0]) != "7e0004000000ff00ef" || next.On {
		t.Fatalf("off: %q %v", kind, frames)
	}
	if _, _, _, err := plan(st, SetCmd{Effect: ptr(0x01)}); err == nil {
		t.Fatal("unknown effect accepted")
	}
	_, frames, next, _ = plan(st, SetCmd{Effect: ptr(0x8a)})
	if next.Mode != "effect" || len(frames) != 2 {
		t.Fatalf("effect: %+v %d", next, len(frames))
	}
	if _, _, _, err := plan(st, SetCmd{}); err == nil {
		t.Fatal("empty command accepted")
	}
}

func testManager(t *testing.T) (*Manager, *demoRadio) {
	t.Helper()
	store, err := openStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := newDemoRadio()
	m := newManager(r, store)
	m.timeout = 2 * time.Second
	m.keepAlive.Store(false) // tests reconnect by hand
	return m, r
}

func TestAddSetAndAll(t *testing.T) {
	m, r := testManager(t)
	a, err := m.Add(context.Background(), "be:58:20:00:1a:01", "Bed", "ELK-BLEDOM")
	if err != nil {
		t.Fatal(err)
	}
	b, err := m.Add(context.Background(), "BE:58:20:00:1A:02", "", "ELK-BLEDOM")
	if err != nil || b.Name != "Strip 2" {
		t.Fatalf("second strip: %+v %v", b, err)
	}
	if _, err := m.Add(context.Background(), "BE:58:20:00:1A:01", "again", ""); err == nil {
		t.Fatal("duplicate accepted")
	}
	ctx := context.Background()
	if errs := m.Set(ctx, a.ID, SetCmd{Color: ptr("#00ff00")}, true); len(errs) != 0 {
		t.Fatal(errs)
	}
	fr := r.frames(a.Addr)
	if len(fr) == 0 || hx(fr[len(fr)-1]) != "7e00050300ff0000ef" {
		t.Fatalf("frames: %x", fr)
	}
	if errs := m.Set(ctx, "all", SetCmd{On: ptr(false)}, true); len(errs) != 0 {
		t.Fatal(errs)
	}
	for _, addr := range []string{a.Addr, b.Addr} {
		fr := r.frames(addr)
		if hx(fr[len(fr)-1]) != "7e0004000000ff00ef" {
			t.Errorf("%s not switched off", addr)
		}
	}
	got, _ := m.store.get(a.ID)
	if got.State.On || got.State.Color != (RGB{0, 255, 0}) {
		t.Fatalf("state not kept: %+v", got.State)
	}
	// It survives a restart.
	m.store.flush()
	again, err := openStore(filepathDir(m.store.path))
	if err != nil || len(again.list()) != 2 || again.list()[0].Name != "Bed" {
		t.Fatalf("reload: %v %+v", err, again.list())
	}
}

func filepathDir(p string) string { return p[:strings.LastIndexAny(p, `/\`)] }

func TestQueueMergesSameKind(t *testing.T) {
	m, r := testManager(t)
	st, _ := m.Add(context.Background(), "BE:58:20:00:1A:01", "Bed", "ELK-BLEDOM")
	w := m.worker(st.ID)
	if err := <-w.enqueue("connect", nil); err != nil {
		t.Fatal(err)
	}
	// Keep the worker busy with a slow first job, then pile up slider moves.
	var chans []chan error
	md, _ := modelByID("elk")
	first := w.enqueue("", [][]byte{nil, md.power(true)}) // nil = a pause
	for i := 1; i <= 20; i++ {
		chans = append(chans, w.enqueue("bright", [][]byte{md.bright(i)}))
	}
	<-first
	for _, ch := range chans {
		if err := <-ch; err != nil {
			t.Fatal(err)
		}
	}
	var brights []string
	for _, f := range r.frames(st.Addr) {
		if f[2] == 0x01 {
			brights = append(brights, hx(f))
		}
	}
	if len(brights) > 2 || brights[len(brights)-1] != hx(md.bright(20)) {
		t.Fatalf("slider moves not merged: %v", brights)
	}
}

func TestReconnectAfterLostLink(t *testing.T) {
	m, r := testManager(t)
	st, _ := m.Add(context.Background(), "BE:58:20:00:1A:01", "Bed", "ELK-BLEDOM")
	if err := m.Connect(context.Background(), st.ID); err != nil {
		t.Fatal(err)
	}
	m.worker(st.ID).link.Close() // the strip dropped off
	if errs := m.Set(context.Background(), st.ID, SetCmd{Brightness: ptr(30)}, true); len(errs) != 0 {
		t.Fatal(errs)
	}
	// A strip that doesn't answer reports an error instead of hanging.
	r.mu.Lock()
	r.fail[st.Addr] = 10
	r.mu.Unlock()
	m.worker(st.ID).dropLink()
	errs := m.Set(context.Background(), st.ID, SetCmd{Brightness: ptr(31)}, true)
	if errs[st.ID] == "" {
		t.Fatal("expected an error")
	}
	if on, _, e := m.worker(st.ID).status(); on || e == "" {
		t.Fatalf("status: %v %q", on, e)
	}
}

func TestIdentifyRestores(t *testing.T) {
	m, r := testManager(t)
	st, _ := m.Add(context.Background(), "BE:58:20:00:1A:01", "Bed", "ELK-BLEDOM")
	m.Set(context.Background(), st.ID, SetCmd{Color: ptr("#123456")}, true)
	if err := m.Identify(context.Background(), st.ID); err != nil {
		t.Fatal(err)
	}
	fr := r.frames(st.Addr)
	md, _ := modelByID("elk")
	if hx(fr[len(fr)-2]) != hx(md.color(ledColor(RGB{0x12, 0x34, 0x56}, Tune{}))) {
		t.Fatalf("colour not restored: %x", fr[len(fr)-3:])
	}
}

func TestTryModelAndReport(t *testing.T) {
	m, r := testManager(t)
	st, _ := m.Add(context.Background(), "BE:58:20:00:1A:01", "Bed", "ELK-BLEDOM")
	if err := m.TryModel(context.Background(), st.ID, "elk-b"); err != nil {
		t.Fatal(err)
	}
	b, _ := modelByID("elk-b")
	found := false
	for _, f := range r.frames(st.Addr) {
		found = found || hx(f) == hx(b.color(RGB{255, 0, 0}))
	}
	if !found {
		t.Fatal("variant B frames not sent")
	}
	if got, _ := m.store.get(st.ID); got.Model != "elk" {
		t.Fatal("trying must not save the protocol")
	}
	if err := m.TryModel(context.Background(), st.ID, "nope"); err == nil {
		t.Fatal("unknown protocol accepted")
	}
	rep, err := m.Report(st.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Strip: Bed · BE:58:20:00:1A:01", "Status: connected", "0000fff3", "trying protocol ELK-BLEDOM (variant B)", "sent 7e"} {
		if !strings.Contains(rep, want) {
			t.Errorf("report lacks %q:\n%s", want, rep)
		}
	}
	// Choosing a protocol shows the saved look with its frames.
	n := len(r.frames(st.Addr))
	if err := m.Update(st.ID, "", "elk-b", nil); err != nil {
		t.Fatal(err)
	}
	m.Connect(context.Background(), st.ID) // queued after the restore
	fr := r.frames(st.Addr)
	if len(fr) <= n || hx(fr[len(fr)-1]) != hx(b.bright(100)) {
		t.Fatalf("no restore after changing protocol: %x", fr[n:])
	}
}

func TestRemoveAndUpdate(t *testing.T) {
	m, _ := testManager(t)
	st, _ := m.Add(context.Background(), "BE:58:20:00:1A:01", "Bed", "Mystery")
	if !st.Guessed {
		t.Fatal("unknown name should be a guess")
	}
	if err := m.Update(st.ID, "  Sofa   back ", "elk-b", nil); err != nil {
		t.Fatal(err)
	}
	got, _ := m.store.get(st.ID)
	if got.Name != "Sofa back" || got.Model != "elk-b" || got.Guessed {
		t.Fatalf("%+v", got)
	}
	if err := m.Update(st.ID, "", "nope", nil); err == nil {
		t.Fatal("bad model accepted")
	}
	if err := m.Remove(st.ID); err != nil || len(m.store.list()) != 0 || m.worker(st.ID) != nil {
		t.Fatal("not removed")
	}
}

func TestScan(t *testing.T) {
	m, _ := testManager(t)
	m.Add(context.Background(), "BE:58:20:00:1A:02", "", "ELK-BLEDOM")
	m.StartScan(2500 * time.Millisecond)
	time.Sleep(2700 * time.Millisecond)
	running, _, seen := m.scanSnapshot()
	// strips first (named before unnamed), then unknown devices, then phones and such
	if running || len(seen) != 5 || seen[0].Name != "ELK-BLEDOM" || !seen[1].LED || seen[2].LED || seen[2].NotStrip ||
		!seen[3].NotStrip || !seen[4].NotStrip || seen[3].Kind == "" {
		t.Fatalf("%v %+v", running, seen)
	}
	for _, s := range seen {
		if s.Addr == "BE:58:20:00:1A:02" && !s.Added {
			t.Fatal("added strip not marked")
		}
	}
}

func TestAddChecksUnknownDevices(t *testing.T) {
	m, _ := testManager(t)
	ctx := context.Background()
	if _, err := m.Add(ctx, "6A:2F:11:C0:7E:31", "", ""); err == nil || !strings.Contains(err.Error(), "iPhone or iPad") {
		t.Fatalf("phone added: %v", err)
	}
	if _, err := m.Add(ctx, "F4:0A:22:31:9B:07", "", ""); err == nil || !strings.Contains(err.Error(), "not an LED strip") {
		t.Fatalf("battery gadget added: %v", err)
	}
	if _, err := m.Add(ctx, "AA:AA:AA:AA:AA:AA", "", ""); err == nil || !strings.Contains(err.Error(), "couldn't connect") {
		t.Fatalf("silent device added: %v", err)
	}
	if len(m.store.list()) != 0 {
		t.Fatal("something was saved")
	}

	// The first strip's protocol, once chosen, is used for the second one.
	a, err := m.Add(ctx, "BE:58:20:00:1A:01", "", "ELK-BLEDOM")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Update(a.ID, "", "elk-b", nil); err != nil {
		t.Fatal(err)
	}
	b, err := m.Add(ctx, "BE:58:20:00:1A:02", "", "") // unnamed, but answers like a strip
	if err != nil || b.Model != "elk-b" || b.Guessed {
		t.Fatalf("%+v %v", b, err)
	}
	m.Remove(b.ID)
	b, _ = m.Add(ctx, "BE:58:20:00:1A:02", "", "ELK-BLEDOM")
	if b.Model != "elk-b" {
		t.Fatalf("same name, other protocol: %+v", b)
	}
}

func TestNotStripAlreadySaved(t *testing.T) {
	m, _ := testManager(t)
	// saved by an older version: a phone with an LED-like name
	st, err := m.Add(context.Background(), "6A:2F:11:C0:7E:31", "", "LED phone")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Connect(context.Background(), st.ID); err == nil {
		t.Fatal("connected to a phone")
	}
	w := m.worker(st.ID)
	if w.isNotStrip() != "an iPhone or iPad" {
		t.Fatalf("%q", w.isNotStrip())
	}
	rep, _ := m.Report(st.ID)
	if !strings.Contains(rep, "Not an LED strip") || !strings.Contains(rep, "7905f431") {
		t.Fatal(rep)
	}
}

// ---------- HTTP ----------

func testServer(t *testing.T) (*server, http.Handler) {
	m, _ := testManager(t)
	auth, err := openAuth(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := &server{m: m, auth: auth, port: "4820", remotePort: "4821"}
	mux := http.NewServeMux()
	s.routes(mux)
	mux.Handle("/", staticHandler())
	return s, secure(s.guard(mux))
}

func call(h http.Handler, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "192.168.1.20:4820"
	if method == http.MethodPost {
		req.Header.Set("X-LED", "1")
	}
	for k, v := range hdr {
		if v == "" {
			req.Header.Del(k)
		} else if k == "Host" {
			req.Host = v
		} else {
			req.Header.Set(k, v)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHTTPFlow(t *testing.T) {
	_, h := testServer(t)
	if rec := call(h, "GET", "/", "", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "LED Control") {
		t.Fatalf("page: %d", rec.Code)
	}
	rec := call(h, "POST", "/api/strips", `{"addr":"BE:58:20:00:1A:01","advName":"ELK-BLEDOM"}`, nil)
	if rec.Code != 200 {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	var st Strip
	json.Unmarshal(rec.Body.Bytes(), &st)
	if rec := call(h, "POST", "/api/strips/"+st.ID+"/set", `{"color":"#ff0000"}`, nil); rec.Code != 200 {
		t.Fatalf("set: %d %s", rec.Code, rec.Body)
	}
	rec = call(h, "GET", "/api/state", "", nil)
	var state struct {
		Local  bool
		Urls   []string
		Strips []struct {
			Name  string
			State State
		}
	}
	json.Unmarshal(rec.Body.Bytes(), &state)
	if !state.Local || len(state.Strips) != 1 || state.Strips[0].State.Color != (RGB{255, 0, 0}) || state.Urls == nil {
		t.Fatalf("state: %s", rec.Body)
	}
}

func TestGuard(t *testing.T) {
	s, h := testServer(t)
	// Writes need the custom header (blocks other sites).
	if rec := call(h, "POST", "/api/scan", "{}", map[string]string{"X-LED": ""}); rec.Code != 403 {
		t.Fatalf("no header: %d", rec.Code)
	}
	// A public host name on the password-free port is refused (DNS rebinding).
	if rec := call(h, "GET", "/api/state", "", map[string]string{"Host": "evil.example.com"}); rec.Code != 403 {
		t.Fatalf("rebinding: %d", rec.Code)
	}
	for _, host := range []string{"localhost:4820", "192.168.1.20", "[::1]:4820", "desktop-pc:4820", "pc.local", "pc.tail1234.ts.net"} {
		if !homeHost(host) {
			t.Errorf("%s should be a home host", host)
		}
	}
	// Through a tunnel: login needed, and the password can't be set from there.
	cf := map[string]string{"Cf-Connecting-Ip": "203.0.113.9", "Host": "led.example.com"}
	if rec := call(h, "GET", "/api/state", "", cf); rec.Code != 401 {
		t.Fatalf("remote without login: %d", rec.Code)
	}
	if rec := call(h, "POST", "/api/password", `{"password":"secret123"}`, cf); rec.Code != 403 {
		t.Fatalf("remote password set: %d", rec.Code)
	}
	if rec := call(h, "POST", "/api/login", `{"password":"x"}`, cf); rec.Code != 403 {
		t.Fatalf("login before a password exists: %d", rec.Code)
	}
	if rec := call(h, "POST", "/api/password", `{"password":"secret123"}`, nil); rec.Code != 200 {
		t.Fatalf("local password set: %d", rec.Code)
	}
	if rec := call(h, "POST", "/api/login", `{"password":"wrong!!"}`, cf); rec.Code != 401 {
		t.Fatalf("wrong password: %d", rec.Code)
	}
	rec := call(h, "POST", "/api/login", `{"password":"secret123"}`, cf)
	if rec.Code != 200 {
		t.Fatalf("login: %d", rec.Code)
	}
	cookie := strings.Split(rec.Header().Get("Set-Cookie"), ";")[0]
	cf["Cookie"] = cookie
	rec = call(h, "GET", "/api/state", "", cf)
	if rec.Code != 200 || bytes.Contains(rec.Body.Bytes(), []byte(`"urls"`)) {
		t.Fatalf("remote state: %d %s", rec.Code, rec.Body)
	}
	if rec := call(h, "POST", "/api/autostart", `{"on":true}`, cf); rec.Code != 403 {
		t.Fatalf("remote autostart: %d", rec.Code)
	}
	_ = s
}

// ---------- colours, live effects, scenes, timers ----------

func TestColorCorrection(t *testing.T) {
	if c := ledColor(RGB{255, 122, 0}, Tune{}); c.R != 255 || c.G > 60 || c.B != 0 {
		t.Fatalf("orange: %+v", c) // linear green at 48 % looks yellow on LEDs
	}
	if c := ledColor(RGB{255, 255, 255}, Tune{}); c != (RGB{255, 255, 255}) {
		t.Fatalf("white: %+v", c)
	}
	if c := ledColor(RGB{255, 255, 255}, Tune{100, 80, 60}); c != (RGB{255, 204, 153}) {
		t.Fatalf("tuned white: %+v", c)
	}
	if (Tune{}).norm() != (Tune{100, 100, 100}) || (Tune{5, 200, 50}).norm() != (Tune{30, 100, 50}) {
		t.Fatal("tune limits")
	}
	if c := kelvin(2200); c.R != 255 || c.B > 80 {
		t.Fatalf("warm white: %+v", c)
	}
	if c := hsv(120, 1, 1); c != (RGB{0, 255, 0}) {
		t.Fatalf("hsv: %+v", c)
	}
}

func TestLiveEffectsStayInRange(t *testing.T) {
	m, _ := testManager(t)
	now := time.Date(2026, 6, 21, 12, 0, 0, 0, time.Local)
	for _, e := range liveEffects {
		for i := 0; i < 400; i++ {
			c := e.at(float64(i)*0.37, i%2, RGB{200, 100, 50}, now, m)
			if c.R < 0 || c.R > 255 || c.G < 0 || c.G > 255 || c.B < 0 || c.B > 255 {
				t.Fatalf("%s: %+v", e.ID, c)
			}
		}
	}
	if c := sunriseAt(0); c.R > 20 || c.G != 0 {
		t.Fatalf("sunrise starts dark red: %+v", c)
	}
	if c := sunriseAt(1); c != warmWhite {
		t.Fatalf("sunrise ends warm white: %+v", c)
	}
}

func TestLiveRunsInStep(t *testing.T) {
	m, r := testManager(t)
	ctx := context.Background()
	a, _ := m.Add(ctx, "BE:58:20:00:1A:01", "", "ELK-BLEDOM")
	b, _ := m.Add(ctx, "BE:58:20:00:1A:02", "", "ELK-BLEDOM")
	m.Connect(ctx, a.ID)
	m.Connect(ctx, b.ID)
	if errs := m.Set(ctx, "all", SetCmd{Live: ptr("rainbow")}, true); len(errs) != 0 {
		t.Fatal(errs)
	}
	if errs := m.Set(ctx, a.ID, SetCmd{Live: ptr("nope")}, true); len(errs) == 0 {
		t.Fatal("unknown live effect accepted")
	}
	before := len(r.frames(a.Addr))
	time.Sleep(600 * time.Millisecond)
	if n := len(r.frames(a.Addr)) - before; n < 3 {
		t.Fatalf("animator sent %d frames", n)
	}
	// a colour stops it
	m.Set(ctx, a.ID, SetCmd{Color: ptr("#ff0000")}, true)
	time.Sleep(150 * time.Millisecond)
	n := len(r.frames(a.Addr))
	time.Sleep(300 * time.Millisecond)
	if len(r.frames(a.Addr)) != n {
		t.Fatal("still animating after a colour was picked")
	}
	if st, _ := m.store.get(b.ID); st.State.Mode != "live" || st.State.Live != "rainbow" {
		t.Fatalf("%+v", st.State)
	}
}

func TestSunTimes(t *testing.T) {
	cest, cet := time.FixedZone("CEST", 2*3600), time.FixedZone("CET", 3600)
	check := func(day time.Time, wantRise, wantSet string) {
		rise, set, ok := sunTimes(day, 47.4979, 19.0402) // Budapest
		if !ok {
			t.Fatal("no sun")
		}
		near := func(got time.Time, want string) bool {
			h, m, _ := parseHM(want)
			w := time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, day.Location())
			d := got.Sub(w)
			return d > -5*time.Minute && d < 5*time.Minute
		}
		if !near(rise, wantRise) || !near(set, wantSet) {
			t.Fatalf("%s: %s–%s, want %s–%s", day.Format("01-02"), rise.Format("15:04"), set.Format("15:04"), wantRise, wantSet)
		}
	}
	check(time.Date(2026, 6, 21, 10, 0, 0, 0, cest), "04:46", "20:45")
	check(time.Date(2026, 12, 21, 10, 0, 0, 0, cet), "07:29", "15:55")
	if k := daylightK(time.Date(2026, 6, 21, 13, 0, 0, 0, cest), Schedule{Lat: 47.5, Lon: 19}); k != 5000 {
		t.Fatalf("midday %v K", k)
	}
	if k := daylightK(time.Date(2026, 6, 21, 23, 30, 0, 0, cest), Schedule{Lat: 47.5, Lon: 19}); k != 2200 {
		t.Fatalf("night %v K", k)
	}
}

func TestScenes(t *testing.T) {
	m, r := testManager(t)
	ctx := context.Background()
	a, _ := m.Add(ctx, "BE:58:20:00:1A:01", "", "ELK-BLEDOM")
	b, _ := m.Add(ctx, "BE:58:20:00:1A:02", "", "ELK-BLEDOM")
	if err := m.ApplyScene("movie"); err != nil {
		t.Fatal(err)
	}
	m.Connect(ctx, a.ID)
	if st, _ := m.store.get(b.ID); st.State.Brightness != 18 || st.State.Color != (RGB{30, 40, 255}) {
		t.Fatalf("%+v", st.State)
	}
	if len(r.frames(a.Addr)) == 0 {
		t.Fatal("nothing sent")
	}
	m.Set(ctx, a.ID, SetCmd{Color: ptr("#ff0000")}, true)
	sc, err := m.SaveScene("  Red  and blue ")
	if err != nil || sc.Name != "Red and blue" {
		t.Fatal(sc, err)
	}
	if _, err := m.SaveScene(" "); err == nil {
		t.Fatal("nameless scene")
	}
	m.ApplyScene("focus")
	m.ApplyScene(sc.ID)
	if st, _ := m.store.get(a.ID); st.State.Color != (RGB{255, 0, 0}) {
		t.Fatalf("%+v", st.State)
	}
	if list := m.sceneList(); len(list) != len(builtinScenes)+1 || list[len(list)-1].Builtin {
		t.Fatalf("%+v", list)
	}
	if err := m.RemoveScene("movie"); err == nil {
		t.Fatal("removed a built-in scene")
	}
	if err := m.RemoveScene(sc.ID); err != nil || len(m.store.getScenes()) != len(builtinScenes) {
		t.Fatal(err)
	}
	// saved scenes survive a restart
	m.SaveScene("Keep")
	again, _ := openStore(filepath.Dir(m.store.path))
	if len(again.getScenes()) != len(builtinScenes)+1 {
		t.Fatal("scene not saved")
	}
}

func TestSleepFadesOutAndPowerOnRestores(t *testing.T) {
	m, r := testManager(t)
	ctx := context.Background()
	a, _ := m.Add(ctx, "BE:58:20:00:1A:01", "", "ELK-BLEDOM")
	m.Set(ctx, a.ID, SetCmd{Brightness: ptr(80)}, true)
	m.StartSleep(time.Hour)
	m.mu.Lock()
	start := m.sleep.start
	m.mu.Unlock()
	m.sleepTick(start.Add(30 * time.Minute))
	m.Connect(ctx, a.ID) // waits for the queue
	md, _ := modelByID("elk")
	fr := r.frames(a.Addr)
	if hx(fr[len(fr)-1]) != hx(md.bright(28)) { // 80 × 0.5^1.5
		t.Fatalf("half way: %x", fr[len(fr)-1])
	}
	m.sleepTick(start.Add(61 * time.Minute))
	m.Connect(ctx, a.ID)
	fr = r.frames(a.Addr)
	if hx(fr[len(fr)-1]) != hx(md.power(false)) {
		t.Fatalf("not off: %x", fr[len(fr)-1])
	}
	if st, _ := m.store.get(a.ID); st.State.On || st.State.Brightness != 80 {
		t.Fatalf("%+v", st.State)
	}
	m.Set(ctx, a.ID, SetCmd{On: ptr(true)}, true)
	fr = r.frames(a.Addr)
	if hx(fr[len(fr)-1]) != hx(md.bright(80)) {
		t.Fatalf("brightness not restored: %x", fr[len(fr)-1])
	}
	// touching the lights cancels a fade
	m.StartSleep(time.Hour)
	m.Set(ctx, a.ID, SetCmd{Color: ptr("#00ff00")}, true)
	if m.scheduleInfo(time.Now())["sleepUntil"] != nil {
		t.Fatal("fade not cancelled")
	}
}

func TestScheduleTick(t *testing.T) {
	m, _ := testManager(t)
	ctx := context.Background()
	a, _ := m.Add(ctx, "BE:58:20:00:1A:01", "", "ELK-BLEDOM")
	sc := defaultSchedule()
	sc.WakeOn, sc.WakeAt, sc.WakeMin, sc.WakeDays = true, "07:00", 30, [7]bool{true, true, true, true, true, true, true}
	if err := m.SetSchedule(sc); err != nil {
		t.Fatal(err)
	}
	bad := sc
	bad.OffAt = "25:00"
	if m.SetSchedule(bad) == nil {
		t.Fatal("bad time accepted")
	}
	day := time.Date(2026, 3, 2, 6, 29, 0, 0, time.Local)
	m.scheduleTick(day)
	if st, _ := m.store.get(a.ID); st.State.Mode == "live" {
		t.Fatal("too early")
	}
	m.scheduleTick(day.Add(90 * time.Second))
	st, _ := m.store.get(a.ID)
	if !st.State.On || st.State.Live != "sunrise" || st.State.LiveFor != 1800 {
		t.Fatalf("%+v", st.State)
	}
	m.Set(ctx, a.ID, SetCmd{Color: ptr("#ffffff")}, true)
	m.scheduleTick(day.Add(100 * time.Second)) // once a day
	if st, _ := m.store.get(a.ID); st.State.Live == "sunrise" {
		t.Fatal("ran twice")
	}
	// starting the PC late doesn't replay the morning
	m.scheduleTick(day.AddDate(0, 0, 1).Add(time.Hour))
	if st, _ := m.store.get(a.ID); st.State.Live == "sunrise" {
		t.Fatal("ran late")
	}
}

func TestKeepAliveReconnects(t *testing.T) {
	m, _ := testManager(t)
	ctx := context.Background()
	a, _ := m.Add(ctx, "BE:58:20:00:1A:01", "", "ELK-BLEDOM")
	m.Connect(ctx, a.ID)
	w := m.worker(a.ID)
	w.mu.Lock()
	w.link.Close() // lost
	w.lastTry = time.Now().Add(-time.Hour)
	w.mu.Unlock()
	if !w.reconnectDue(time.Now()) || w.reconnectDue(time.Now()) {
		t.Fatal("reconnect timing")
	}
	m.keepAlive.Store(true)
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if on, _, _ := w.status(); on {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("not reconnected on its own")
}
