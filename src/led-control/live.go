// LED Control – live effects: animations run by this PC, which the strips can't do themselves.
// Every strip running the same effect shares one clock, so two strips stay in step (or flow
// from one to the next). One loop also keeps strips connected, fades lights out and runs the
// timers.
package main

import (
	"math"
	"time"
)

type liveEffect struct {
	ID     string   `json:"id"`
	Label  string   `json:"label"`
	Colors []string `json:"colors"` // for the button on the page
	every  time.Duration
	// at gives the colour at time t (seconds, already sped up or slowed down) for the k-th strip.
	at func(t float64, k int, base RGB, now time.Time, m *Manager) RGB
}

var liveEffects = []liveEffect{
	{ID: "candle", Label: "Candle", Colors: []string{"#ff6a00", "#ffb347"}, every: 60 * time.Millisecond,
		at: func(t float64, k int, _ RGB, _ time.Time, _ *Manager) RGB {
			n := 0.6*noise(t*3, k*7+1) + 0.4*noise(t*9, k*7+2)
			return scale(mix(RGB{255, 70, 0}, RGB{255, 150, 30}, n), 0.45+0.55*n)
		}},
	{ID: "fire", Label: "Fireplace", Colors: []string{"#ff2a00", "#ff8c00"}, every: 50 * time.Millisecond,
		at: func(t float64, k int, _ RGB, _ time.Time, _ *Manager) RGB {
			n := 0.5*noise(t*5, k*11+3) + 0.5*noise(t*13, k*11+4)
			return scale(mix(RGB{255, 20, 0}, RGB{255, 115, 0}, n), 0.25+0.75*math.Pow(n, 1.2))
		}},
	{ID: "ocean", Label: "Ocean", Colors: []string{"#0033ff", "#00d2be"}, every: 100 * time.Millisecond,
		at: func(t float64, k int, _ RGB, _ time.Time, _ *Manager) RGB {
			x := t*0.12 + float64(k)*0.3
			c := mix(RGB{0, 40, 255}, RGB{0, 210, 190}, 0.5+0.5*math.Sin(2*math.Pi*x))
			return scale(c, 0.7+0.3*math.Sin(2*math.Pi*(x*0.7+0.25)))
		}},
	{ID: "aurora", Label: "Aurora", Colors: []string{"#00ff6e", "#00b4ff", "#8c00ff"}, every: 100 * time.Millisecond,
		at: func(t float64, k int, _ RGB, _ time.Time, _ *Manager) RGB {
			c := along([]RGB{{0, 255, 110}, {0, 190, 255}, {120, 0, 255}, {0, 255, 190}}, t*0.05+float64(k)*0.18)
			return scale(c, 0.6+0.4*noise(t*0.8, k+20))
		}},
	{ID: "sunset", Label: "Sunset", Colors: []string{"#ff3000", "#ff2a6a", "#9000a0"}, every: 120 * time.Millisecond,
		at: func(t float64, k int, _ RGB, _ time.Time, _ *Manager) RGB {
			return along([]RGB{{255, 40, 0}, {255, 110, 0}, {255, 30, 90}, {150, 0, 160}}, t*0.035+float64(k)*0.15)
		}},
	{ID: "rainbow", Label: "Rainbow flow", Colors: []string{"#ff0000", "#00ff00", "#0000ff"}, every: 60 * time.Millisecond,
		at: func(t float64, k int, _ RGB, _ time.Time, _ *Manager) RGB {
			return hsv(t*30+float64(k)*70, 1, 1)
		}},
	{ID: "breathe", Label: "Breathe (your colour)", Colors: []string{"#ffffff", "#333333"}, every: 50 * time.Millisecond,
		at: func(t float64, _ int, base RGB, _ time.Time, _ *Manager) RGB {
			x := 0.5 - 0.5*math.Cos(2*math.Pi*t/5)
			return scale(base, 0.12+0.88*x*x)
		}},
	{ID: "daylight", Label: "Follow the sun", Colors: []string{"#ffb46b", "#fff4e8"}, every: 20 * time.Second,
		at: func(_ float64, _ int, _ RGB, now time.Time, m *Manager) RGB {
			return kelvin(daylightK(now, m.store.getSchedule()))
		}},
}

// sunrise is the wake-up light: not offered as a button, started by the timer.
var sunrise = liveEffect{ID: "sunrise", Label: "Wake-up light", every: 200 * time.Millisecond}

func liveByID(id string) (liveEffect, bool) {
	for _, e := range liveEffects {
		if e.ID == id {
			return e, true
		}
	}
	if id == sunrise.ID {
		return sunrise, true
	}
	return liveEffect{}, false
}

// sunriseAt: dark red to warm white, and from almost nothing to full, over p = 0..1.
func sunriseAt(p float64) RGB {
	c := along([]RGB{{255, 0, 0}, {255, 45, 0}, {255, 120, 20}, {255, 190, 110}, {255, 190, 110}}, p*0.8)
	return scale(c, 0.03+0.97*math.Pow(p, 1.6))
}

var warmWhite = RGB{255, 190, 110}

// daylightK: warm at night and in the evening, cool white in the middle of the day.
func daylightK(now time.Time, sc Schedule) float64 {
	rise, set, ok := sunTimes(now, sc.Lat, sc.Lon)
	if !ok {
		rise = time.Date(now.Year(), now.Month(), now.Day(), 7, 0, 0, 0, now.Location())
		set = rise.Add(11 * time.Hour)
	}
	h := func(t time.Time) float64 { return now.Sub(t).Hours() }
	ramp := func(x, x0, x1, k0, k1 float64) float64 {
		k := math.Max(0, math.Min(1, (x-x0)/(x1-x0)))
		return k0 + (k1-k0)*k*k*(3-2*k)
	}
	switch {
	case h(rise) < 2: // morning: 2200 K an hour before sunrise to 5000 K two hours after
		return ramp(h(rise), -1, 2, 2200, 5000)
	case h(set) < -2:
		return 5000
	default: // evening: 5000 K two hours before sunset to 2200 K two hours after
		return ramp(h(set), -2, 2, 5000, 2200)
	}
}

// speedFactor: speed 0 is a quarter, 50 about normal, 100 double.
func speedFactor(speed int) float64 { return 0.25 + 1.75*float64(clamp(speed, 0, 100))/100 }

type anim struct {
	effect string
	phase  float64
	next   time.Time
	last   RGB
	sent   bool
}

// loop runs for the life of the program.
func (m *Manager) loop() {
	tick := time.NewTicker(40 * time.Millisecond)
	defer tick.Stop()
	anims := map[string]*anim{}
	last := time.Now()
	var slow, timers time.Time
	for now := range tick.C {
		dt := now.Sub(last).Seconds()
		last = now
		m.animate(now, dt, anims)
		if now.Sub(slow) >= time.Second {
			slow = now
			if m.keepAlive.Load() {
				for _, st := range m.store.list() {
					if w := m.worker(st.ID); w != nil && w.reconnectDue(now) {
						w.enqueue("connect", nil)
					}
				}
			}
			m.sleepTick(now)
		}
		if now.Sub(timers) >= 15*time.Second {
			timers = now
			m.scheduleTick(now)
		}
	}
}

func (m *Manager) animate(now time.Time, dt float64, anims map[string]*anim) {
	strips := m.store.list()
	running := map[string]bool{}
	for k, st := range strips {
		s := st.State
		if !s.On || s.Mode != "live" {
			continue
		}
		e, ok := liveByID(s.Live)
		if !ok {
			continue
		}
		running[st.ID] = true
		a := anims[st.ID]
		if a == nil || a.effect != e.ID {
			a = &anim{effect: e.ID}
			for _, o := range anims { // join another strip already running it, to stay in step
				if o.effect == e.ID {
					a.phase = o.phase
					break
				}
			}
			anims[st.ID] = a
		}
		a.phase += dt * speedFactor(s.Speed)
		if now.Before(a.next) {
			continue
		}
		a.next = now.Add(e.every)
		var c RGB
		if e.ID == sunrise.ID {
			p := 1.0
			if s.LiveFor > 0 {
				p = float64(now.UnixMilli()-s.LiveFrom) / float64(s.LiveFor*1000)
			}
			if p >= 1 { // morning: stay on in warm white
				m.finishSunrise(st.ID)
				continue
			}
			c = sunriseAt(math.Max(0, p))
		} else {
			c = e.at(a.phase, k, s.Color, now, m)
		}
		c = ledColor(c, st.Tune)
		if a.sent && c == a.last {
			continue
		}
		w := m.worker(st.ID)
		if w == nil || w.busy() {
			continue
		}
		if on, _, _ := w.status(); !on {
			continue // the keep-alive reconnects it
		}
		md, _ := modelByID(st.Model)
		w.enqueueJob(&job{kind: "live", frames: [][]byte{md.color(c)}, quiet: true})
		a.last, a.sent = c, true
	}
	for id := range anims {
		if !running[id] {
			delete(anims, id)
		}
	}
}

func (m *Manager) finishSunrise(id string) {
	var st Strip
	ok := m.store.update(id, true, func(s *Strip) {
		s.State.Mode, s.State.Live, s.State.LiveFrom, s.State.LiveFor = "color", "", 0, 0
		s.State.Color = warmWhite
		st = *s
	})
	if w := m.worker(id); ok && w != nil {
		md, _ := modelByID(st.Model)
		w.enqueue("", md.restoreFrames(st.State, st.Tune))
	}
}
