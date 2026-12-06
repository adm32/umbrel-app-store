// LED Control – timers: fade out to sleep, a wake-up light that rises like the sun, lights on
// at sunset and off at night. They run on this PC, so phones can be off.
package main

import (
	"errors"
	"maps"
	"math"
	"strconv"
	"strings"
	"time"
)

type Schedule struct {
	Place string  `json:"place"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`

	WakeOn   bool    `json:"wakeOn"`
	WakeAt   string  `json:"wakeAt"`   // "07:00": full light at this time
	WakeDays [7]bool `json:"wakeDays"` // Monday first
	WakeMin  int     `json:"wakeMin"`  // how long the sunrise takes

	DuskOn     bool   `json:"duskOn"`
	DuskOffset int    `json:"duskOffset"` // minutes from sunset (−60…60)
	DuskScene  string `json:"duskScene"`

	OffOn bool   `json:"offOn"`
	OffAt string `json:"offAt"`

	Fired map[string]string `json:"fired,omitempty"` // rule -> date it last ran
}

func defaultSchedule() Schedule {
	return Schedule{Place: "Budapest", Lat: 47.4979, Lon: 19.0402,
		WakeAt: "07:00", WakeDays: [7]bool{true, true, true, true, true, false, false}, WakeMin: 30,
		DuskScene: "relax", OffAt: "23:30"}
}

func (s *Store) getSchedule() Schedule {
	s.mu.Lock()
	defer s.mu.Unlock()
	sc := s.schedule
	if sc.Place == "" {
		sc = defaultSchedule()
	}
	sc.Fired = maps.Clone(sc.Fired)
	return sc
}

func parseHM(s string) (h, m int, ok bool) {
	a, b, found := strings.Cut(s, ":")
	if !found {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(a)
	m, err2 := strconv.Atoi(b)
	return h, m, err1 == nil && err2 == nil && h >= 0 && h < 24 && m >= 0 && m < 60
}

// SetSchedule checks and saves the timers.
func (m *Manager) SetSchedule(sc Schedule) error {
	if _, _, ok := parseHM(sc.WakeAt); !ok {
		return errors.New("wake-up time looks wrong")
	}
	if _, _, ok := parseHM(sc.OffAt); !ok {
		return errors.New("lights-off time looks wrong")
	}
	if sc.Lat < -66 || sc.Lat > 66 || sc.Lon < -180 || sc.Lon > 180 || (sc.Lat == 0 && sc.Lon == 0) {
		return errors.New("location looks wrong")
	}
	sc.Place = cleanName(sc.Place, 40)
	if sc.Place == "" {
		sc.Place = "My location"
	}
	sc.WakeMin = clamp(sc.WakeMin, 5, 60)
	sc.DuskOffset = clamp(sc.DuskOffset, -120, 120)
	found := false
	for _, s := range m.store.getScenes() {
		found = found || s.ID == sc.DuskScene
	}
	if !found {
		sc.DuskScene = "relax"
	}
	m.store.mu.Lock()
	defer m.store.mu.Unlock()
	sc.Fired = m.store.schedule.Fired
	m.store.schedule = sc
	return m.store.saveLocked()
}

// next times of the timers today, for the page.
func (m *Manager) scheduleInfo(now time.Time) map[string]any {
	sc := m.store.getSchedule()
	out := map[string]any{"schedule": sc}
	if rise, set, ok := sunTimes(now, sc.Lat, sc.Lon); ok {
		out["sunrise"], out["sunset"] = rise.Format("15:04"), set.Format("15:04")
	}
	m.mu.Lock()
	if sl := m.sleep; sl != nil {
		out["sleepUntil"] = sl.end.UnixMilli()
	}
	m.mu.Unlock()
	return out
}

// scheduleTick runs each timer once on its day, within two minutes of its time (so starting
// the PC late doesn't replay the morning).
func (m *Manager) scheduleTick(now time.Time) {
	sc := m.store.getSchedule()
	today := now.Format("2006-01-02")
	due := func(rule string, at time.Time) bool {
		if now.Before(at) || now.Sub(at) > 2*time.Minute || sc.Fired[rule] == today {
			return false
		}
		m.store.mu.Lock()
		if m.store.schedule.Fired == nil {
			m.store.schedule.Fired = map[string]string{}
		}
		m.store.schedule.Fired[rule] = today
		m.store.dirty = true
		m.store.mu.Unlock()
		return true
	}
	clock := func(hm string) time.Time {
		h, mi, _ := parseHM(hm)
		return time.Date(now.Year(), now.Month(), now.Day(), h, mi, 0, 0, now.Location())
	}
	if sc.WakeOn {
		full := clock(sc.WakeAt)
		start := full.Add(-time.Duration(sc.WakeMin) * time.Minute)
		if sc.WakeDays[(int(full.Weekday())+6)%7] && due("wake", start) {
			m.StartSunrise(time.Duration(sc.WakeMin) * time.Minute)
		}
	}
	if sc.DuskOn {
		if _, set, ok := sunTimes(now, sc.Lat, sc.Lon); ok && due("dusk", set.Add(time.Duration(sc.DuskOffset)*time.Minute)) {
			m.ApplyScene(sc.DuskScene)
		}
	}
	if sc.OffOn && due("off", clock(sc.OffAt)) {
		m.StartSleep(time.Minute)
	}
}

// StartSunrise brings every strip up from dark red to warm white.
func (m *Manager) StartSunrise(d time.Duration) {
	m.cancelSleep()
	for _, st := range m.store.list() {
		l := st.State
		l.On, l.Mode, l.Live, l.Brightness = true, "live", sunrise.ID, 100
		l.LiveFrom, l.LiveFor = time.Now().UnixMilli(), int(d/time.Second)
		m.store.update(st.ID, false, func(s *Strip) { s.State = l })
		if w := m.worker(st.ID); w != nil {
			md, _ := modelByID(st.Model)
			w.enqueue("", [][]byte{md.color(RGB{}), md.power(true), md.bright(100)})
		}
	}
}

// ---------- fade out ----------

type sleepState struct {
	start, end time.Time
	from       map[string]int // strip id -> brightness before
	last       map[string]int
}

// StartSleep dims every lit strip to nothing over d, then switches it off. d = 0 cancels.
func (m *Manager) StartSleep(d time.Duration) {
	if d <= 0 {
		m.cancelSleep()
		return
	}
	sl := &sleepState{start: time.Now(), end: time.Now().Add(d), from: map[string]int{}, last: map[string]int{}}
	for _, st := range m.store.list() {
		if st.State.On {
			sl.from[st.ID] = st.State.Brightness
		}
	}
	m.mu.Lock()
	m.sleep = sl
	m.mu.Unlock()
}

func (m *Manager) cancelSleep() {
	m.mu.Lock()
	sl := m.sleep
	m.sleep = nil
	m.mu.Unlock()
	if sl == nil {
		return
	}
	for id, b := range sl.from { // back to how bright it was
		if st, ok := m.store.get(id); ok && st.State.On && sl.last[id] != 0 && sl.last[id] != b {
			if w := m.worker(id); w != nil {
				md, _ := modelByID(st.Model)
				w.enqueue("bright", [][]byte{md.bright(b)})
			}
		}
	}
}

func (m *Manager) sleepTick(now time.Time) {
	m.mu.Lock()
	sl := m.sleep
	m.mu.Unlock()
	if sl == nil {
		return
	}
	p := now.Sub(sl.start).Seconds() / sl.end.Sub(sl.start).Seconds()
	for id, b := range sl.from {
		st, ok := m.store.get(id)
		w := m.worker(id)
		if !ok || w == nil {
			continue
		}
		md, _ := modelByID(st.Model)
		if p >= 1 {
			m.store.update(id, true, func(s *Strip) { s.State.On = false })
			w.enqueue("", [][]byte{md.power(false)})
			continue
		}
		target := max(1, int(math.Round(float64(b)*math.Pow(1-p, 1.5))))
		if target != sl.last[id] {
			sl.last[id] = target
			w.enqueueJob(&job{kind: "bright", frames: [][]byte{md.bright(target)}, quiet: true})
		}
	}
	if p >= 1 {
		m.mu.Lock()
		if m.sleep == sl {
			m.sleep = nil
		}
		m.mu.Unlock()
	}
}

// ---------- the sun ----------

// sunTimes gives sunrise and sunset on the day of t at a place (the sunrise equation; within a
// minute or two). ok is false during polar day or night.
func sunTimes(t time.Time, lat, lon float64) (rise, set time.Time, ok bool) {
	rad := math.Pi / 180
	noonUTC := time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, time.UTC)
	jd := float64(noonUTC.Unix())/86400 + 2440587.5
	n := math.Round(jd - 2451545.0 + 0.0008)
	jstar := n - lon/360
	mdeg := math.Mod(357.5291+0.98560028*jstar, 360)
	mr := mdeg * rad
	c := 1.9148*math.Sin(mr) + 0.02*math.Sin(2*mr) + 0.0003*math.Sin(3*mr)
	lambda := math.Mod(mdeg+c+180+102.9372, 360) * rad
	transit := 2451545.0 + jstar + 0.0053*math.Sin(mr) - 0.0069*math.Sin(2*lambda)
	decl := math.Asin(math.Sin(lambda) * math.Sin(23.4397*rad))
	cosW := (math.Sin(-0.833*rad) - math.Sin(lat*rad)*math.Sin(decl)) / (math.Cos(lat*rad) * math.Cos(decl))
	if cosW < -1 || cosW > 1 {
		return time.Time{}, time.Time{}, false
	}
	w := math.Acos(cosW) / rad
	toTime := func(j float64) time.Time {
		return time.Unix(int64(math.Round((j-2440587.5)*86400)), 0).In(t.Location())
	}
	return toTime(transit - w/360), toTime(transit + w/360), true
}
