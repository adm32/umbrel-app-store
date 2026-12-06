// LED Control – the strips: saved settings (strips.json), one worker per strip that owns its
// connection and sends commands in order, and scanning for new strips.
//
// Commands queue per strip. A new command of the same kind replaces the one still waiting
// (dragging a slider sends many), so the strip never lags behind the finger.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type RGB struct{ R, G, B int }

func (c RGB) Hex() string {
	return fmt.Sprintf("#%02x%02x%02x", clamp(c.R, 0, 255), clamp(c.G, 0, 255), clamp(c.B, 0, 255))
}

func (c RGB) MarshalJSON() ([]byte, error) { return json.Marshal(c.Hex()) }

func (c *RGB) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, ok := parseHex(s)
	if !ok {
		return fmt.Errorf("bad colour %q", s)
	}
	*c = v
	return nil
}

// parseHex accepts "#ff8800", "ff8800" and "#f80".
func parseHex(s string) (RGB, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 3 {
		return RGB{}, false
	}
	return RGB{int(b[0]), int(b[1]), int(b[2])}, true
}

type State struct {
	On         bool   `json:"on"`
	Mode       string `json:"mode"` // "color", "effect" (built into the strip) or "live" (run by this PC)
	Color      RGB    `json:"color"`
	Brightness int    `json:"brightness"`
	Effect     int    `json:"effect"`
	Speed      int    `json:"speed"`
	Live       string `json:"live,omitempty"`     // live effect id
	LiveFrom   int64  `json:"liveFrom,omitempty"` // sunrise: start (Unix ms)
	LiveFor    int    `json:"liveFor,omitempty"`  // sunrise: length in seconds
}

type Strip struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Addr    string `json:"addr"`
	AdvName string `json:"advName"`
	Model   string `json:"model"`
	Guessed bool   `json:"guessed"` // the name was unknown, so the model is a guess
	Tune    Tune   `json:"tune"`    // colour balance
	State   State  `json:"state"`
}

// ---------- strips.json ----------

type Store struct {
	mu       sync.Mutex
	path     string
	strips   []*Strip
	scenes   []Scene  // saved by the user
	schedule Schedule // timers
	dirty    bool
}

func openStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "strips.json")}
	b, err := os.ReadFile(s.path)
	switch {
	case err == nil:
		var f struct {
			Strips   []*Strip  `json:"strips"`
			Scenes   []Scene   `json:"scenes"`
			Schedule *Schedule `json:"schedule"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, fmt.Errorf("%s: %w", s.path, err)
		}
		s.strips, s.scenes = f.Strips, f.Scenes
		if f.Schedule != nil {
			s.schedule = *f.Schedule
		}
	case !os.IsNotExist(err):
		return nil, err
	}
	return s, nil
}

func (s *Store) saveLocked() error {
	b, _ := json.MarshalIndent(map[string]any{"strips": s.strips, "scenes": s.scenes, "schedule": s.schedule}, "", " ")
	if err := os.WriteFile(s.path+".tmp", b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(s.path+".tmp", s.path); err != nil {
		return err
	}
	s.dirty = false
	return nil
}

func (s *Store) save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked()
}

func (s *Store) flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dirty {
		if err := s.saveLocked(); err != nil {
			log.Printf("saving strips: %v", err)
		}
	}
}

func (s *Store) get(id string) (Strip, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range s.strips {
		if st.ID == id {
			return *st, true
		}
	}
	return Strip{}, false
}

func (s *Store) list() []Strip {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Strip, 0, len(s.strips))
	for _, st := range s.strips {
		out = append(out, *st)
	}
	return out
}

// update changes one strip under the lock; persist saves at once, otherwise within seconds.
func (s *Store) update(id string, persist bool, f func(*Strip)) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, st := range s.strips {
		if st.ID == id {
			f(st)
			s.dirty = true
			if persist {
				s.saveLocked()
			}
			return true
		}
	}
	return false
}

// ---------- manager ----------

type Manager struct {
	radio   Radio
	store   *Store
	btErr   string
	timeout time.Duration // per connection attempt

	mu        sync.Mutex
	workers   map[string]*worker
	scan      scanState
	sleep     *sleepState
	keepAlive atomic.Bool // reconnect lost strips on their own
}

type scanState struct {
	running bool
	err     string
	until   time.Time
	devices map[string]Seen
}

func newManager(r Radio, s *Store) *Manager {
	m := &Manager{radio: r, store: s, timeout: 15 * time.Second, workers: map[string]*worker{}}
	if err := r.Enable(); err != nil {
		m.btErr = err.Error()
		log.Printf("bluetooth: %v", err)
	}
	m.keepAlive.Store(true)
	for _, st := range s.list() {
		m.startWorker(st.ID).enqueue("connect", nil)
	}
	go m.loop()
	go func() {
		for range time.Tick(2 * time.Second) {
			s.flush()
		}
	}()
	return m
}

func (m *Manager) startWorker(id string) *worker {
	w := &worker{m: m, id: id, wake: make(chan struct{}, 1), stop: make(chan struct{})}
	m.mu.Lock()
	m.workers[id] = w
	m.mu.Unlock()
	go w.run()
	return w
}

func (m *Manager) worker(id string) *worker {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.workers[id]
}

func newID() string {
	b := make([]byte, 4)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func cleanName(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}

// Add saves a strip. A device that doesn't look like an LED controller is connected to first,
// so a phone or a speaker is never added by mistake.
func (m *Manager) Add(ctx context.Context, addr, name, advName string) (Strip, error) {
	addr = strings.ToUpper(strings.TrimSpace(addr))
	if len(addr) != 17 || strings.Count(addr, ":") != 5 {
		return Strip{}, errors.New("that doesn't look like a Bluetooth address")
	}
	if err := m.notAdded(addr); err != nil {
		return Strip{}, err
	}
	// Two strips of one set are the same kind: use the protocol that works on the other one.
	model, known := detectModel(advName)
	same := false
	for _, o := range m.store.list() {
		if advName != "" && o.AdvName == cleanName(advName, 40) {
			model, known, same = o.Model, !o.Guessed, true
			break
		}
	}
	if !same && advName == "" {
		for _, o := range m.store.list() {
			if !o.Guessed {
				model, known = o.Model, true
				break
			}
		}
	}
	var layout string
	if !looksLikeLED(advName) && !m.heardLED(addr) {
		var err error
		if layout, err = m.check(ctx, addr); err != nil {
			return Strip{}, err
		}
	}
	st := &Strip{
		ID: newID(), Addr: addr, AdvName: cleanName(advName, 40), Model: model, Guessed: !known,
		Name:  cleanName(name, 40),
		State: State{On: true, Mode: "color", Color: RGB{255, 255, 255}, Brightness: 100, Speed: 50},
	}
	m.store.mu.Lock()
	for _, o := range m.store.strips {
		if o.Addr == addr {
			m.store.mu.Unlock()
			return Strip{}, fmt.Errorf("%s is already added", o.Name)
		}
	}
	if st.Name == "" {
		st.Name = fmt.Sprintf("Strip %d", len(m.store.strips)+1)
	}
	m.store.strips = append(m.store.strips, st)
	err := m.store.saveLocked()
	m.store.mu.Unlock()
	if err != nil {
		return Strip{}, err
	}
	w := m.startWorker(st.ID)
	w.mu.Lock()
	w.lastLayout = layout
	w.mu.Unlock()
	w.enqueue("connect", nil)
	return *st, nil
}

func (m *Manager) notAdded(addr string) error {
	for _, st := range m.store.list() {
		if st.Addr == addr {
			return fmt.Errorf("%s is already added", st.Name)
		}
	}
	return nil
}

// heardLED: the last scan heard addr advertise an LED controller service.
func (m *Manager) heardLED(addr string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.scan.devices[addr].LEDSvc
}

// check connects to a device to see whether it is an LED controller, and returns its layout.
func (m *Manager) check(ctx context.Context, addr string) (string, error) {
	if m.btErr != "" {
		return "", errors.New(m.btErr)
	}
	var chars []uint16
	for _, md := range models {
		for _, c := range md.Chars {
			if !slices.Contains(chars, c) {
				chars = append(chars, c)
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()
	l, err := m.radio.Connect(ctx, addr, chars)
	var nl *notLEDError
	if errors.As(err, &nl) {
		if nl.Kind != "" {
			return "", fmt.Errorf("that's not an LED strip: it looks like %s. Try another device", nl.Kind)
		}
		return "", errors.New("that's not an LED strip: it has no LED controls. Try another device")
	}
	if err != nil {
		return "", fmt.Errorf("couldn't connect to it to check: %v", err)
	}
	layout := l.Report()
	l.Close()
	return layout, nil
}

func (m *Manager) Update(id, name, model string, tune *Tune) error {
	if model != "" {
		if _, ok := modelByID(model); !ok {
			return errors.New("unknown protocol")
		}
	}
	var modelChanged, tuneChanged bool
	var now Strip
	ok := m.store.update(id, true, func(st *Strip) {
		if n := cleanName(name, 40); n != "" {
			st.Name = n
		}
		if model != "" && model != st.Model {
			st.Model, st.Guessed, modelChanged = model, false, true
		}
		if tune != nil && tune.norm() != st.Tune.norm() {
			st.Tune, tuneChanged = tune.norm(), true
		}
		now = *st
	})
	if !ok {
		return errNoStrip
	}
	if w := m.worker(id); w != nil && tuneChanged && !modelChanged && now.State.On && now.State.Mode == "color" {
		md, _ := modelByID(now.Model)
		w.enqueue("tune", [][]byte{md.color(ledColor(now.State.Color, now.Tune))})
	}
	if w := m.worker(id); w != nil && modelChanged {
		w.dropLink() // the characteristic may differ
		if st, ok := m.store.get(id); ok {
			md, _ := modelByID(st.Model)
			w.logf("protocol changed to %s", md.Label)
			w.enqueue("", md.restoreFrames(st.State, st.Tune)) // show the saved look with the new frames
		}
	}
	return nil
}

// TryModel blinks the strip with another protocol's frames, without saving it, so the page can
// ask "did it blink?" for each protocol in turn.
func (m *Manager) TryModel(ctx context.Context, id, model string) error {
	md, ok := modelByID(model)
	w := m.worker(id)
	if !ok || w == nil {
		return errors.New("unknown strip or protocol")
	}
	w.logf("trying protocol %s", md.Label)
	frames := append(md.handshake(), md.power(true), md.bright(100))
	for _, c := range []RGB{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}} {
		frames = append(frames, md.color(c), nil, nil)
	}
	select {
	case err := <-w.enqueueJob(&job{frames: frames, model: model}):
		return err
	case <-ctx.Done():
		return errors.New("still trying to reach the strip")
	}
}

// Report is the Details page: what the strip is, what it offers over Bluetooth, and what
// happened lately. Meant to be copied into a message when something doesn't work.
func (m *Manager) Report(id string) (string, error) {
	st, ok := m.store.get(id)
	w := m.worker(id)
	if !ok || w == nil {
		return "", errNoStrip
	}
	md, _ := modelByID(st.Model)
	var b strings.Builder
	fmt.Fprintf(&b, "LED Control %s · %s/%s\n", version, runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(&b, "Strip: %s · %s · advertised as %q\n", st.Name, st.Addr, st.AdvName)
	fmt.Fprintf(&b, "Protocol: %s", md.Label)
	if st.Guessed {
		b.WriteString(" (guessed: the name was unknown)")
	}
	b.WriteString("\n")
	if m.btErr != "" {
		fmt.Fprintf(&b, "Bluetooth: %s\n", m.btErr)
	}
	online, connecting, lastErr := w.status()
	switch {
	case online:
		b.WriteString("Status: connected\n")
	case connecting:
		b.WriteString("Status: connecting\n")
	default:
		b.WriteString("Status: not connected\n")
	}
	if lastErr != "" {
		fmt.Fprintf(&b, "Last error: %s\n", lastErr)
	}
	if ns := w.isNotStrip(); ns != "" {
		fmt.Fprintf(&b, "Not an LED strip: it looks like %s. Remove it.\n", ns)
	}
	w.mu.Lock()
	l, layout, events := w.link, w.lastLayout, append([]string(nil), w.events...)
	w.mu.Unlock()
	if l != nil && l.Alive() {
		b.WriteString("\nBluetooth device:\n" + l.Report())
	} else if layout != "" {
		b.WriteString("\nBluetooth device (at the last connection):\n" + layout)
	} else {
		b.WriteString("\nBluetooth device: never connected yet.\n")
	}
	b.WriteString("\nRecent events:\n")
	if len(events) == 0 {
		b.WriteString("  none\n")
	}
	for _, e := range events {
		b.WriteString("  " + e + "\n")
	}
	return b.String(), nil
}

func (m *Manager) Remove(id string) error {
	m.store.mu.Lock()
	idx := -1
	for i, st := range m.store.strips {
		if st.ID == id {
			idx = i
		}
	}
	if idx < 0 {
		m.store.mu.Unlock()
		return errNoStrip
	}
	m.store.strips = append(m.store.strips[:idx], m.store.strips[idx+1:]...)
	m.store.saveLocked()
	m.store.mu.Unlock()
	m.mu.Lock()
	w := m.workers[id]
	delete(m.workers, id)
	m.mu.Unlock()
	if w != nil {
		close(w.stop)
	}
	return nil
}

var errNoStrip = errors.New("no such strip")

// SetCmd is what the page sends. Only the fields given change.
type SetCmd struct {
	On         *bool   `json:"on"`
	Color      *string `json:"color"`
	Brightness *int    `json:"brightness"`
	Effect     *int    `json:"effect"`
	Speed      *int    `json:"speed"`
	Live       *string `json:"live"`
}

// plan turns a command into frames for one strip and the state it leaves behind. Choosing a
// colour, an effect or a brightness on a strip that is off switches it on first.
func plan(st Strip, c SetCmd) (kind string, frames [][]byte, next State, err error) {
	m, _ := modelByID(st.Model)
	next = st.State
	var kinds []string
	var mid [][]byte
	if c.Color != nil {
		col, ok := parseHex(*c.Color)
		if !ok {
			return "", nil, next, errors.New("bad colour")
		}
		next.Color, next.Mode, next.Live = col, "color", ""
		mid = append(mid, m.color(ledColor(col, st.Tune)))
		kinds = append(kinds, "color")
	}
	if c.Live != nil {
		if _, ok := liveByID(*c.Live); !ok {
			return "", nil, next, errors.New("unknown live effect")
		}
		next.Mode, next.Live, next.LiveFrom, next.LiveFor = "live", *c.Live, 0, 0
		kinds = append(kinds, "live")
	}
	if c.Effect != nil {
		if !m.hasEffect(*c.Effect) {
			return "", nil, next, errors.New("this strip doesn't have that effect")
		}
		next.Effect, next.Mode, next.Live = *c.Effect, "effect", ""
		mid = append(mid, m.effect(next.Effect), m.speed(next.Speed))
		kinds = append(kinds, "effect")
	}
	if c.Speed != nil {
		next.Speed = clamp(*c.Speed, 0, 100)
		if next.Mode != "live" { // live effects read the speed themselves
			mid = append(mid, m.speed(next.Speed))
		}
		kinds = append(kinds, "speed")
	}
	if c.Brightness != nil {
		next.Brightness = clamp(*c.Brightness, 1, 100)
		mid = append(mid, m.bright(next.Brightness))
		kinds = append(kinds, "bright")
	}
	switch {
	case c.On != nil && !*c.On:
		next.On = false
		frames = append(mid, m.power(false))
		kinds = append(kinds, "power")
	case (c.On != nil && *c.On) || (len(kinds) > 0 && !st.State.On):
		next.On = true
		frames = append([][]byte{m.power(true)}, mid...)
		if c.Brightness == nil { // a fade-out may have left the strip dim
			frames = append(frames, m.bright(next.Brightness))
		}
		kinds = append(kinds, "power")
	default:
		frames = mid
	}
	if len(kinds) == 0 {
		return "", nil, next, errors.New("nothing to change")
	}
	if len(kinds) == 1 {
		kind = kinds[0]
	}
	return kind, frames, next, nil
}

// Set sends a command to one strip, or to every strip with id "all", and (with wait) waits until
// it went out. The saved state changes right away, so every open page shows the new look at once.
// Sliders and the colour wheel don't wait: the newest value replaces any that is still queued.
func (m *Manager) Set(ctx context.Context, id string, c SetCmd, wait bool) map[string]string {
	m.cancelSleep() // touching the lights stops a fade-out
	targets := []Strip{}
	if id == "all" {
		targets = m.store.list()
	} else if st, ok := m.store.get(id); ok {
		targets = append(targets, st)
	}
	errs := map[string]string{}
	if len(targets) == 0 {
		errs[id] = errNoStrip.Error()
		return errs
	}
	waits := map[string]chan error{}
	for _, st := range targets {
		kind, frames, next, err := plan(st, c)
		if err != nil {
			errs[st.ID] = err.Error()
			continue
		}
		w := m.worker(st.ID)
		if w == nil {
			errs[st.ID] = errNoStrip.Error()
			continue
		}
		m.store.update(st.ID, false, func(s *Strip) { s.State = next })
		if len(frames) > 0 {
			waits[st.ID] = w.enqueue(kind, frames)
		}
	}
	if !wait {
		return errs
	}
	for sid, ch := range waits {
		select {
		case err := <-ch:
			if err != nil {
				errs[sid] = err.Error()
			}
		case <-ctx.Done():
			errs[sid] = "still trying to reach the strip"
		}
	}
	return errs
}

// Identify blinks a strip red, green, blue and puts it back, so you can tell which one it is
// (and whether the chosen protocol works).
func (m *Manager) Identify(ctx context.Context, id string) error {
	st, ok := m.store.get(id)
	w := m.worker(id)
	if !ok || w == nil {
		return errNoStrip
	}
	md, _ := modelByID(st.Model)
	frames := [][]byte{md.power(true), md.bright(100)}
	for _, c := range []RGB{{255, 0, 0}, {0, 255, 0}, {0, 0, 255}} {
		frames = append(frames, md.color(c), nil)
	}
	frames = append(frames, md.restoreFrames(st.State, st.Tune)...)
	select {
	case err := <-w.enqueue("", frames):
		return err
	case <-ctx.Done():
		return errors.New("still trying to reach the strip")
	}
}

// Connect opens the connection now, so the next command is instant.
func (m *Manager) Connect(ctx context.Context, id string) error {
	w := m.worker(id)
	if w == nil {
		return errNoStrip
	}
	select {
	case err := <-w.enqueue("connect", nil):
		return err
	case <-ctx.Done():
		return errors.New("still trying to reach the strip")
	}
}

// ---------- scanning ----------

// scanTime is how long Find strips listens. Some controllers advertise only every few seconds.
const scanTime = 20 * time.Second

func (m *Manager) StartScan(d time.Duration) {
	m.mu.Lock()
	if m.scan.running {
		m.mu.Unlock()
		return
	}
	m.scan = scanState{running: true, until: time.Now().Add(d), devices: map[string]Seen{}}
	m.mu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		err := m.radio.Scan(ctx, func(s Seen) {
			m.mu.Lock()
			defer m.mu.Unlock()
			if old, had := m.scan.devices[s.Addr]; had {
				// the name and services come in different packets: keep what was heard
				if s.Name == "" {
					s.Name = old.Name
				}
				s.LEDSvc = s.LEDSvc || old.LEDSvc
				if s.Company < 0 {
					s.Company = old.Company
				}
			}
			m.scan.devices[s.Addr] = s
		})
		m.mu.Lock()
		m.scan.running = false
		if err != nil {
			m.scan.err = err.Error()
		}
		m.mu.Unlock()
	}()
}

type seenOut struct {
	Addr     string `json:"addr"`
	Name     string `json:"name"`
	RSSI     int    `json:"rssi"`
	LED      bool   `json:"led"`
	Added    bool   `json:"added"`
	Kind     string `json:"kind,omitempty"` // what it is, when the maker says so
	NotStrip bool   `json:"notStrip"`       // a phone, computer…: no Add button
}

func (m *Manager) scanSnapshot() (running bool, errText string, out []seenOut) {
	added := map[string]bool{}
	for _, st := range m.store.list() {
		added[st.Addr] = true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.scan.devices {
		o := seenOut{Addr: s.Addr, Name: s.Name, RSSI: s.RSSI, LED: looksLikeLED(s.Name) || s.LEDSvc, Added: added[s.Addr]}
		if !o.LED {
			o.Kind = companyKind(s.Company)
			o.NotStrip = o.Kind != ""
		}
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].LED != out[j].LED {
			return out[i].LED
		}
		if out[i].NotStrip != out[j].NotStrip {
			return out[j].NotStrip
		}
		if (out[i].Name == "") != (out[j].Name == "") {
			return out[i].Name != ""
		}
		return out[i].RSSI > out[j].RSSI
	})
	return m.scan.running, m.scan.err, out
}

// ---------- one worker per strip ----------

type job struct {
	kind    string // same kind back to back: the newer replaces the waiting one; "" never merges
	frames  [][]byte
	model   string // try another protocol for this job only ("" = the strip's own)
	quiet   bool   // not logged (live effects send many frames)
	waiters []chan error
}

type worker struct {
	m    *Manager
	id   string
	wake chan struct{}
	stop chan struct{}

	mu         sync.Mutex
	queue      []*job
	link       Link
	connecting bool
	lastErr    string
	lastWrite  time.Time
	events     []string // recent happenings, for the Details page
	lastLayout string   // the device as seen on the last connection
	notStrip   string   // the device answered but isn't an LED strip: what it looks like
	lastTry    time.Time
	backoff    time.Duration // wait before reconnecting on its own
}

func (w *worker) logf(format string, a ...any) {
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, a...)
	w.mu.Lock()
	w.events = append(w.events, line)
	if len(w.events) > 40 {
		w.events = w.events[len(w.events)-40:]
	}
	w.mu.Unlock()
}

func (w *worker) enqueue(kind string, frames [][]byte) chan error {
	return w.enqueueJob(&job{kind: kind, frames: frames})
}

func (w *worker) enqueueJob(j *job) chan error {
	ch := make(chan error, 1)
	j.waiters = []chan error{ch}
	w.mu.Lock()
	if n := len(w.queue); n > 0 && j.kind != "" && w.queue[n-1].kind == j.kind && w.queue[n-1].model == j.model {
		w.queue[n-1].frames = j.frames
		w.queue[n-1].waiters = append(w.queue[n-1].waiters, ch)
	} else {
		w.queue = append(w.queue, j)
	}
	w.mu.Unlock()
	select {
	case w.wake <- struct{}{}:
	default:
	}
	return ch
}

func (w *worker) run() {
	for {
		w.mu.Lock()
		if len(w.queue) == 0 {
			w.mu.Unlock()
			select {
			case <-w.wake:
				continue
			case <-w.stop:
				w.dropLink()
				return
			}
		}
		j := w.queue[0]
		w.queue = w.queue[1:]
		w.mu.Unlock()
		err := w.send(j)
		for _, ch := range j.waiters {
			ch <- err
		}
		select {
		case <-w.stop:
			w.mu.Lock()
			rest := w.queue
			w.queue = nil
			w.mu.Unlock()
			for _, j := range rest {
				for _, ch := range j.waiters {
					ch <- errNoStrip
				}
			}
			w.dropLink()
			return
		default:
		}
	}
}

func (w *worker) send(j *job) error {
	st, ok := w.m.store.get(w.id)
	if !ok {
		return errNoStrip
	}
	md, _ := modelByID(st.Model)
	if j.model != "" {
		md, _ = modelByID(j.model)
	}
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		var l Link
		if l, err = w.ensureLink(st, md); err != nil {
			break
		}
		if err = w.writeAll(l, j.frames, md.Settle, j.quiet); err == nil {
			break
		}
		w.logf("sending failed: %v", err)
		w.dropLink() // lost on the way: connect again once
	}
	w.mu.Lock()
	if err != nil {
		w.lastErr = err.Error()
	} else {
		w.lastErr = ""
	}
	w.mu.Unlock()
	return err
}

func (w *worker) ensureLink(st Strip, md Model) (Link, error) {
	w.mu.Lock()
	if w.link != nil && w.link.Alive() {
		l := w.link
		w.mu.Unlock()
		return l, nil
	}
	w.connecting = true
	w.mu.Unlock()
	if w.m.btErr != "" {
		w.setConnecting(false)
		return nil, errors.New(w.m.btErr)
	}
	w.logf("connecting to %s", st.Addr)
	w.mu.Lock()
	w.lastTry = time.Now()
	w.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), w.m.timeout)
	l, err := w.m.radio.Connect(ctx, st.Addr, md.Chars)
	cancel()
	if err != nil {
		w.setConnecting(false)
		w.logf("could not connect: %v", err)
		log.Printf("%s: %v", st.Name, err)
		var nl *notLEDError
		if errors.As(err, &nl) {
			w.mu.Lock()
			w.lastLayout, w.notStrip = nl.Layout, nl.Kind
			if w.notStrip == "" {
				w.notStrip = "a device without LED controls"
			}
			w.mu.Unlock()
		}
		return nil, err
	}
	w.logf("connected")
	log.Printf("%s: connected", st.Name)
	w.mu.Lock()
	w.lastLayout, w.notStrip = l.Report(), ""
	w.mu.Unlock()
	if hs := md.handshake(); len(hs) > 0 {
		if st.State.On {
			hs = append(hs, md.power(true)) // the MELK handshake switches the strip off
		}
		if err := w.writeAll(l, hs, md.Settle, false); err != nil {
			l.Close()
			w.setConnecting(false)
			return nil, err
		}
	}
	w.mu.Lock()
	w.link, w.connecting, w.backoff = l, false, 0
	w.mu.Unlock()
	return l, nil
}

// busy: something is queued or a connection is being opened.
func (w *worker) busy() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.queue) > 0 || w.connecting
}

// reconnectDue says whether to reconnect on its own now, so the next tap is instant. The wait
// doubles after each failure, from 3 s up to a minute.
func (w *worker) reconnectDue(now time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.link != nil && w.link.Alive() || w.connecting || len(w.queue) > 0 || w.notStrip != "" {
		return false
	}
	if w.backoff == 0 {
		w.backoff = 3 * time.Second
	}
	if now.Sub(w.lastTry) < w.backoff {
		return false
	}
	w.backoff = min(w.backoff*2, time.Minute)
	w.lastTry = now
	return true
}

func (w *worker) setConnecting(v bool) {
	w.mu.Lock()
	w.connecting = v
	w.mu.Unlock()
}

// writeAll writes frames in order with the model's pause between them; a nil frame is a
// longer pause (used when blinking).
func (w *worker) writeAll(l Link, frames [][]byte, settle time.Duration, quiet bool) error {
	for _, f := range frames {
		if f == nil {
			time.Sleep(350 * time.Millisecond)
			continue
		}
		w.mu.Lock()
		wait := settle - time.Since(w.lastWrite)
		w.mu.Unlock()
		if wait > 0 {
			time.Sleep(wait)
		}
		if err := l.Write(f); err != nil {
			return err
		}
		if !quiet {
			w.logf("sent % x", f)
		}
		w.mu.Lock()
		w.lastWrite = time.Now()
		w.mu.Unlock()
	}
	return nil
}

func (w *worker) dropLink() {
	w.mu.Lock()
	l := w.link
	w.link = nil
	w.mu.Unlock()
	if l != nil {
		l.Close()
	}
}

// status is what the page shows next to a strip.
func (w *worker) status() (online, connecting bool, lastErr string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.link != nil && w.link.Alive(), w.connecting, w.lastErr
}

// isNotStrip: the device answered, but it isn't an LED strip ("" if it is, or not known yet).
func (w *worker) isNotStrip() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.notStrip
}
