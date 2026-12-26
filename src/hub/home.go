package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Home reads Home Assistant: batteries of phones, tablets and laptops, lights and plugs.
type Home struct {
	store *Store
	mutex sync.Mutex
	state HomeState
	poke  chan struct{}
}

type HomeState struct {
	Problem   string    `json:"problem"` // Empty if it works
	Batteries []Battery `json:"batteries"`
	Things    []Thing   `json:"things"`
	Wakers    []Thing   `json:"wakers"` // What could turn on the PC
}

type Battery struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Level    int       `json:"level"`
	Charging bool      `json:"charging"`
	Updated  time.Time `json:"updated"`
}

type Thing struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	On   bool   `json:"on"`
	Gone bool   `json:"gone"`

	Color      bool  `json:"color,omitempty"`      // Can have any colour
	Dim        bool  `json:"dim,omitempty"`        // Can be dimmed
	RGB        []int `json:"rgb,omitempty"`        // Its colour while it is on
	Brightness int   `json:"brightness,omitempty"` // 1 to 100 while it is on
}

// Switch turns a light or plug on or off. Turning on can come with a colour and brightness.
type Switch struct {
	ID         string `json:"id"`
	Action     string `json:"action"`
	RGB        []int  `json:"rgb,omitempty"`
	Brightness int    `json:"brightness,omitempty"` // 1 to 100
}

type entity struct {
	ID         string         `json:"entity_id"`
	State      string         `json:"state"`
	Attributes map[string]any `json:"attributes"`
	Updated    time.Time      `json:"last_updated"`
	Reported   time.Time      `json:"last_reported"`
}

func newHome(store *Store) *Home {
	return &Home{store: store, poke: make(chan struct{}, 1), state: HomeState{Problem: "setup", Batteries: []Battery{}, Things: []Thing{}, Wakers: []Thing{}}}
}

func (h *Home) State() HomeState {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.state
}

// Run asks Home Assistant all the time while someone looks at the page, less often for the desktop of
// the PC, which is on for hours, and else only now and then.
func (h *Home) Run(ctx context.Context, watching, desktop func() bool) {
	last := time.Time{}
	for {
		if passed := time.Since(last); watching() || desktop() && passed > 10*time.Second || passed > 5*time.Minute {
			h.refresh()
			last = time.Now()
		}
		select {
		case <-ctx.Done():
			return
		case <-h.poke:
			last = time.Time{}
		case <-time.After(3 * time.Second):
		}
	}
}

var homeClient = &http.Client{Timeout: 8 * time.Second}

func call(s Settings, method, path string, body any) ([]byte, error) {
	content, _ := json.Marshal(body)
	request, err := http.NewRequest(method, s.HomeURL+path, bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+s.HomeToken)
	request.Header.Set("Content-Type", "application/json")
	response, err := homeClient.Do(request)
	if err != nil {
		return nil, errors.New("Home Assistant can't be reached")
	}
	defer response.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(response.Body, 32<<20))
	if response.StatusCode == http.StatusUnauthorized {
		return nil, errors.New("Home Assistant doesn't accept the token")
	}
	if response.StatusCode >= 300 {
		return nil, fmt.Errorf("Home Assistant says error %d", response.StatusCode)
	}
	return answer, err
}

func (h *Home) refresh() {
	settings := h.store.Settings()
	if settings.HomeToken == "" {
		return
	}
	state, err := readHome(settings)
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if err != nil {
		h.state.Problem = err.Error() // Keeps showing the last known states
		return
	}
	h.state = state
}

func readHome(settings Settings) (HomeState, error) {
	content, err := call(settings, "GET", "/api/states", nil)
	if err != nil {
		return HomeState{}, err
	}
	var entities []entity
	if err = json.Unmarshal(content, &entities); err != nil {
		return HomeState{}, errors.New("that isn't Home Assistant")
	}
	return sortHome(entities, hiddenLights(settings)), nil
}

// hiddenLights lists the lights that are marked as hidden in Home Assistant, such as an LED strip that another
// light controls with corrected colours. Hub shows every light if Home Assistant doesn't say.
func hiddenLights(settings Settings) map[string]bool {
	content, err := call(settings, "POST", "/api/template", map[string]string{"template": "{{ states.light | map(attribute='entity_id') | select('is_hidden_entity') | list | tojson }}"})
	var ids []string
	if err != nil || json.Unmarshal(content, &ids) != nil {
		return nil
	}
	hidden := map[string]bool{}
	for _, id := range ids {
		hidden[id] = true
	}
	return hidden
}

var batteryWords = regexp.MustCompile(`(?i)\s*(primary |internal |internalbattery-\d+ )?battery( level)?$`)

func (e entity) name() string {
	if name, ok := e.Attributes["friendly_name"].(string); ok && name != "" {
		return name
	}
	return e.ID
}

func sortHome(entities []entity, hidden map[string]bool) HomeState {
	state := HomeState{Batteries: []Battery{}, Things: []Thing{}, Wakers: []Thing{}}
	byID, inGroup := map[string]entity{}, map[any]bool{}
	for _, e := range entities {
		byID[e.ID] = e
		if members, ok := e.Attributes["entity_id"].([]any); ok && strings.HasPrefix(e.ID, "light.") {
			for _, id := range members {
				inGroup[id] = true
			}
		}
	}
	for _, e := range entities {
		domain, id, _ := strings.Cut(e.ID, ".")
		gone := e.State == "unavailable" || e.State == "unknown"
		if domain == "sensor" && e.Attributes["device_class"] == "battery" && e.Attributes["unit_of_measurement"] == "%" {
			level, err := strconv.ParseFloat(e.State, 64)
			if err != nil {
				continue
			}
			b := Battery{ID: e.ID, Name: batteryWords.ReplaceAllString(e.name(), ""), Level: int(level), Updated: e.Updated}
			if e.Reported.After(b.Updated) {
				b.Updated = e.Reported
			}
			if b.Name == "" {
				b.Name = e.name()
			}
			for _, other := range []string{"sensor." + strings.TrimSuffix(id, "_level") + "_state", "binary_sensor." + strings.TrimSuffix(strings.TrimSuffix(id, "_level"), "_battery") + "_is_charging"} {
				s := strings.ToLower(byID[other].State)
				b.Charging = b.Charging || s == "charging" || s == "on"
			}
			state.Batteries = append(state.Batteries, b)
		}
		thing := Thing{ID: e.ID, Name: e.name(), Kind: domain, On: e.State == "on", Gone: gone}
		if domain == "light" {
			thing.look(e.Attributes)
		}
		if domain == "light" && !inGroup[e.ID] && !hidden[e.ID] || domain == "switch" && !strings.Contains(id, "child_lock") {
			state.Things = append(state.Things, thing)
		}
		if domain == "button" || domain == "input_button" || domain == "script" || domain == "switch" {
			state.Wakers = append(state.Wakers, thing)
		}
	}
	sortBy(state.Batteries, func(a, b Battery) bool { return a.Name < b.Name })
	sortBy(state.Things, func(a, b Thing) bool { return a.Kind < b.Kind || a.Kind == b.Kind && a.Name < b.Name })
	sortBy(state.Wakers, func(a, b Thing) bool { return a.Name < b.Name })
	return state
}

// look reads what a light can do and how it shines.
func (t *Thing) look(attributes map[string]any) {
	modes, _ := attributes["supported_color_modes"].([]any)
	for _, mode := range modes {
		t.Dim = t.Dim || mode != "onoff"
		t.Color = t.Color || mode == "rgb" || mode == "rgbw" || mode == "rgbww" || mode == "hs" || mode == "xy"
	}
	if level, ok := attributes["brightness"].(float64); ok && t.Dim {
		t.Brightness = min(100, max(1, int(level*100/255+0.5)))
	}
	if rgb, _ := attributes["rgb_color"].([]any); len(rgb) == 3 && t.Color {
		for _, part := range rgb {
			value, _ := part.(float64)
			t.RGB = append(t.RGB, int(value))
		}
	}
}

// Do only switches lights and plugs that Home Assistant listed.
func (h *Home) Do(s Switch) error {
	if s.Action != "turn_on" && s.Action != "turn_off" {
		return errors.New("Unknown action")
	}
	for _, thing := range h.State().Things {
		if thing.ID == s.ID {
			body := map[string]any{"entity_id": s.ID}
			if s.RGB != nil || s.Brightness != 0 {
				wrong := s.Action != "turn_on" || s.Brightness < 0 || s.Brightness > 100 || s.RGB != nil && (!thing.Color || len(s.RGB) != 3) || s.Brightness != 0 && !thing.Dim
				for _, part := range s.RGB {
					wrong = wrong || part < 0 || part > 255
				}
				if wrong {
					return errors.New("That light can't do this")
				}
				if s.RGB != nil {
					body["rgb_color"] = s.RGB
				}
				if s.Brightness != 0 {
					body["brightness_pct"] = s.Brightness
				}
			}
			_, err := call(h.store.Settings(), "POST", "/api/services/"+thing.Kind+"/"+s.Action, body)
			h.now()
			return err
		}
	}
	return errors.New("Home Assistant doesn't know this")
}

func (h *Home) now() {
	select {
	case h.poke <- struct{}{}:
	default:
	}
}

// Wake turns on the PC, with the button chosen in the settings or else straight by its address.
func (h *Home) Wake(mac string) error {
	settings := h.store.Settings()
	if settings.HomeToken == "" {
		return errors.New("Connect Home Assistant first")
	}
	if domain, _, ok := strings.Cut(settings.Wake, "."); ok {
		service := "turn_on"
		if strings.HasSuffix(domain, "button") {
			service = "press"
		}
		_, err := call(settings, "POST", "/api/services/"+domain+"/"+service, map[string]string{"entity_id": settings.Wake})
		return err
	}
	if mac == "" {
		return errors.New("Choose what turns on the PC in Settings")
	}
	if _, err := call(settings, "POST", "/api/services/wake_on_lan/send_magic_packet", map[string]string{"mac": mac}); err != nil {
		return errors.New("Choose what turns on the PC in Settings")
	}
	return nil
}

var wakeID = regexp.MustCompile(`^((input_)?button|script|switch)\.[a-z0-9_]+$`)

// Setup only keeps an address and token that work. An empty token keeps the current one.
func (h *Home) Setup(address, token, wake string) error {
	settings := h.store.Settings()
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Host == "" {
		return errors.New("The address must look like http://umbrel.local:8123")
	}
	if wake != "" && !wakeID.MatchString(wake) {
		return errors.New("That can't turn on the PC")
	}
	old := settings.HomeURL
	settings.HomeURL = parsed.Scheme + "://" + parsed.Host
	if token = strings.TrimSpace(token); token != "" {
		settings.HomeToken = token
	} else if settings.HomeURL != old { // Don't send the saved token somewhere new
		return errors.New("Paste the token again for the new address")
	}
	state, err := readHome(settings)
	if err != nil {
		return err
	}
	h.mutex.Lock()
	h.state = state
	h.mutex.Unlock()
	return h.store.Change(func(s *Settings) { s.HomeURL, s.HomeToken, s.Wake = settings.HomeURL, settings.HomeToken, wake })
}
