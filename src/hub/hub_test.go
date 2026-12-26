package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testHub(t *testing.T) *Hub {
	hub, err := newHub(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return hub
}

func TestPC(t *testing.T) {
	hub := testHub(t)
	now := time.Now()
	hub.pc.now = func() time.Time { return now }
	key, _ := base64.StdEncoding.DecodeString(hub.pc.Pair())
	server := httptest.NewServer(hub.pc.Handler(func() bool { return true }, hub.remote))
	defer server.Close()
	send := func(body []byte) (int, Answer) {
		response, err := http.Post(server.URL+"/agent", "", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		content, _ := io.ReadAll(response.Body)
		var answer Answer
		if response.StatusCode == 200 {
			if content, err = open(key, content, body[:12]); err != nil {
				t.Fatal(err)
			}
			json.Unmarshal(content, &answer)
		}
		return response.StatusCode, answer
	}
	pack := func(key []byte, r Report) []byte {
		r.Name, r.Time = "PC", now.Unix()
		content, _ := json.Marshal(r)
		sealed, _ := seal(key, content, []byte(requestInfo))
		return sealed
	}

	if err := hub.pc.Send("pc/shut_down"); err == nil {
		t.Error("sent to a PC that was never there")
	}
	if status, _ := send(pack(make([]byte, 32), Report{})); status != 403 {
		t.Error("wrong key:", status)
	}
	var icon bytes.Buffer
	png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	first := pack(key, Report{AppsHash: "h", Apps: []App{{ID: "a", Name: "Game", Game: true, Icon: icon.Bytes()}}, Playing: "a", PaperHash: "p", Paper: []byte("<script>")})
	if status, answer := send(first); status != 200 || answer.AppsHash != "h" || answer.PaperHash != "" || !answer.Watching {
		t.Error(status, answer)
	}
	if status, _ := send(first); status != 403 {
		t.Error("the same message was accepted twice")
	}
	if hub.store.Icon(hub.pc.State().Apps[0].Hash) == nil || hub.store.Icon("../hub.json") != nil {
		t.Error("icons")
	}
	now = now.Add(60 * time.Second)
	send(pack(key, Report{Playing: "a"}))
	now = now.Add(time.Hour) // It was off, so this doesn't count
	send(pack(key, Report{Playing: "a"}))
	if play := hub.store.Play(now); len(play.Days) != 7 || play.Games[0] != (PlayGame{"Game", 60}) {
		t.Error(play)
	}

	if hub.pc.Send("rm -rf") == nil {
		t.Error("unknown command")
	}
	hub.pc.Send("pc/shut_down")
	now = now.Add(16 * time.Second)
	if _, answer := send(pack(key, Report{})); len(answer.Commands) != 0 {
		t.Error("an old command was sent", answer)
	}
	hub.pc.Send("open/a")
	if _, answer := send(pack(key, Report{})); len(answer.Commands) != 1 {
		t.Error(answer)
	}
	if _, answer := send(pack(key, Report{})); len(answer.Commands) != 0 {
		t.Error("sent twice")
	}
	again, err := openStore(hub.store.folder)
	if err != nil || len(again.data.Apps) != 1 {
		t.Error("not saved", err)
	}
}

const states = `[
{"entity_id":"sensor.iphone_battery_level","state":"81","attributes":{"device_class":"battery","unit_of_measurement":"%","friendly_name":"iPhone Battery Level"},"last_updated":"2026-12-24T01:00:00+00:00"},
{"entity_id":"sensor.iphone_battery_state","state":"Charging","attributes":{"friendly_name":"iPhone Battery State"}},
{"entity_id":"sensor.macbook_primary_battery_level","state":"unavailable","attributes":{"device_class":"battery","unit_of_measurement":"%"}},
{"entity_id":"sensor.ipad_battery","state":"40.0","attributes":{"device_class":"battery","unit_of_measurement":"%","friendly_name":"iPad Battery"}},
{"entity_id":"light.leds","state":"on","attributes":{"friendly_name":"LEDs","entity_id":["light.strip"],"supported_color_modes":["rgb"],"brightness":128,"rgb_color":[255,0,10]}},
{"entity_id":"light.strip","state":"on","attributes":{"friendly_name":"Strip","supported_color_modes":["rgb"]}},
{"entity_id":"light.raw","state":"on","attributes":{"friendly_name":"Raw strip","supported_color_modes":["rgb"]}},
{"entity_id":"switch.tv","state":"off","attributes":{"friendly_name":"TV"}},
{"entity_id":"switch.tv_child_lock","state":"off","attributes":{}},
{"entity_id":"button.wake_pc","state":"unknown","attributes":{"friendly_name":"Wake PC"}}]`

func TestHome(t *testing.T) {
	var calls []string
	hidden := `["light.raw"]`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(401)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/api/template" {
			io.WriteString(w, hidden)
			return
		}
		if r.Method == "POST" {
			calls = append(calls, r.URL.Path+string(body))
		}
		io.WriteString(w, states)
	}))
	defer server.Close()
	hub := testHub(t)
	if err := hub.home.Setup(server.URL, "bad", ""); err == nil || hub.store.Settings().HomeToken != "" {
		t.Error("kept a wrong token")
	}
	if err := hub.home.Setup(server.URL, "good", "button.wake_pc"); err != nil {
		t.Fatal(err)
	}
	if err := hub.home.Setup("http://example.invalid", "", ""); err == nil || !strings.Contains(err.Error(), "again") {
		t.Error("would send the token somewhere else:", err)
	}
	s := hub.home.State()
	if len(s.Batteries) != 2 || s.Batteries[1].Name != "iPhone" || !s.Batteries[1].Charging || s.Batteries[0].Name != "iPad" || s.Batteries[0].Charging || s.Batteries[0].Level != 40 {
		t.Errorf("%+v", s.Batteries)
	}
	if len(s.Things) != 2 || !s.Things[0].On {
		t.Errorf("%+v", s.Things)
	}
	hub.home.Do(Switch{ID: "light.leds", Action: "turn_off"})
	hub.home.Wake("")
	for _, id := range []string{"lock.door", "light.raw"} {
		if hub.home.Do(Switch{ID: id, Action: "turn_off"}) == nil {
			t.Error("switched something that isn't listed", id)
		}
	}
	hidden = "403: Forbidden" // Without an answer every light is shown
	if hub.home.refresh(); len(hub.home.State().Things) != 3 {
		t.Errorf("%+v", hub.home.State().Things)
	}
	if len(calls) != 2 || calls[0] != `/api/services/light/turn_off{"entity_id":"light.leds"}` || calls[1] != `/api/services/button/press{"entity_id":"button.wake_pc"}` {
		t.Error(calls)
	}
}

// The desktop of the PC gets the readings only when it asks, and can only switch what is listed.
func TestDesktop(t *testing.T) {
	calls := make(chan string, 5)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/template" {
			io.WriteString(w, `["light.raw"]`)
			return
		}
		if body, _ := io.ReadAll(r.Body); r.Method == "POST" {
			calls <- r.URL.Path + string(body)
		}
		io.WriteString(w, states)
	}))
	defer server.Close()
	hub := testHub(t)
	if err := hub.home.Setup(server.URL, "secret-token", ""); err != nil {
		t.Fatal(err)
	}
	hub.store.Change(func(s *Settings) { s.Hidden = []string{"switch.tv"} })
	key, _ := base64.StdEncoding.DecodeString(hub.pc.Pair())
	ask := func(r Report) (string, Answer) {
		r.Name, r.Time = "PC", time.Now().Unix()
		content, _ := json.Marshal(r)
		sealed, _ := seal(key, content, []byte(requestInfo))
		response := httptest.NewRecorder()
		hub.pc.Handler(hub.watching, hub.remote).ServeHTTP(response, httptest.NewRequest("POST", "/agent", bytes.NewReader(sealed)))
		content, err := open(key, response.Body.Bytes(), sealed[:12])
		if err != nil {
			t.Fatal(response.Code, err)
		}
		var answer Answer
		json.Unmarshal(content, &answer)
		return string(content), answer
	}

	if text, answer := ask(Report{}); answer.Readings != nil || strings.Contains(text, "iPhone") || hub.pc.Desktop() {
		t.Error("sent without being asked", text)
	}
	text, answer := ask(Report{Desktop: true})
	if r := answer.Readings; r == nil || len(r.Home.Batteries) != 2 || len(r.Home.Things) != 1 || r.Home.Things[0].ID != "light.leds" || len(r.Play.Days) != 7 {
		t.Error(text)
	}
	if strings.Contains(text, "secret") || strings.Contains(text, server.URL) || strings.Contains(text, "button.wake_pc") {
		t.Error("too much", text)
	}
	if !hub.pc.Desktop() {
		t.Error("doesn't know that the desktop is showing")
	}
	ask(Report{Switch: []Switch{{ID: "light.leds", Action: "turn_off"}, {ID: "lock.door", Action: "turn_off"}, {ID: "light.leds", Action: "toggle"}}})
	if len(calls) != 1 || <-calls != `/api/services/light/turn_off{"entity_id":"light.leds"}` {
		t.Error("switched wrong")
	}
	if light := answer.Readings.Home.Things[0]; !light.Color || !light.Dim || light.Brightness != 50 || len(light.RGB) != 3 || light.RGB[2] != 10 {
		t.Error("light", light)
	}
	ask(Report{Switch: []Switch{{ID: "light.leds", Action: "turn_on", RGB: []int{0, 120, 255}, Brightness: 40}}})
	if len(calls) != 1 || <-calls != `/api/services/light/turn_on{"brightness_pct":40,"entity_id":"light.leds","rgb_color":[0,120,255]}` {
		t.Error("coloured wrong")
	}
	for _, s := range []Switch{{ID: "light.leds", Action: "turn_on", RGB: []int{0, 300, 0}}, {ID: "light.leds", Action: "turn_on", RGB: []int{1}}, {ID: "light.leds", Action: "turn_off", Brightness: 5},
		{ID: "light.leds", Action: "turn_on", Brightness: 101}, {ID: "switch.tv", Action: "turn_on", Brightness: 50}} {
		if hub.home.Do(s) == nil {
			t.Error("accepted", s)
		}
	}
	if len(calls) != 0 {
		t.Error("sent something wrong to Home Assistant")
	}
	if hub.store.data.PC.Switch != nil || hub.store.data.PC.Desktop {
		t.Error("kept what was only for once")
	}
}

func TestPage(t *testing.T) {
	hub := testHub(t)
	hub.store.Change(func(s *Settings) { s.HomeToken, s.AgentKey = "secret-token", []byte("secret-key") })
	do := func(method, path, body, header string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		if header != "" {
			request.Header.Set("X-Hub", header)
		}
		response := httptest.NewRecorder()
		hub.page().ServeHTTP(response, request)
		return response
	}
	state := do("GET", "/api/state", "", "").Body.String()
	if !strings.Contains(state, `"homeSet":true`) || strings.Contains(state, "secret") || strings.Contains(state, "c2VjcmV0") {
		t.Error(state)
	}
	if r := do("POST", "/api/hidden", `{"hidden":["x"]}`, ""); r.Code != 403 {
		t.Error("another website could press buttons", r.Code)
	}
	if r := do("POST", "/api/order", `{"order":["pc","sites"]}`, "1"); r.Code != 200 || len(hub.store.Settings().Order) != 2 {
		t.Fatal("the order was not saved")
	}
	if r := do("POST", "/api/hidden", `{"hidden":["x"]}`, "1"); r.Code != 200 || hub.store.Settings().Hidden[0] != "x" {
		t.Error(r.Code)
	}
	if r := do("GET", "/", "", ""); r.Code != 200 || !strings.Contains(r.Body.String(), "<title>Hub</title>") {
		t.Error(r.Code)
	}
	if _, err := cleanSites([]Site{{"", "javascript://x"}}); err == nil {
		t.Error("bad address")
	}
}

func TestMachine(t *testing.T) {
	if idle, total := parseCPU("cpu  10 0 10 70 10 0 0 0 5 0\ncpu0 1"); idle != 80 || total != 100 {
		t.Error(idle, total)
	}
	s := (&Machine{folder: t.TempDir()}).State()
	if s.MemoryTotal == 0 || s.DiskTotal == 0 || s.Uptime == 0 {
		t.Errorf("%+v", s)
	}
}

// A device in the network that keeps connections open can't keep the PC out.
func TestOneDeviceCantFillThePort(t *testing.T) {
	var r reports
	for i := range 20 {
		if got := r.enter("10.0.0.66"); got != (i < 2) {
			t.Fatalf("try %d: %v", i, got)
		}
	}
	if !r.enter("10.0.0.10") {
		t.Fatal("the PC is kept out")
	}
	r.leave("10.0.0.66")
	if !r.enter("10.0.0.66") || len(r.from) != 2 {
		t.Fatal("places aren't given back")
	}
}
