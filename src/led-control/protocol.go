// LED Control – the Bluetooth protocol of Lotus Lantern strips (ELK-BLEDOM and relatives).
//
// Every command is one short frame written to one characteristic (fff3, or ffe1 on LEDBLE).
// The frames per controller family come from the open-source elkbledom Home Assistant
// integration (models.json), which collected them by sniffing the phone apps.
package main

import (
	"strings"
	"time"
)

// Placeholders inside a frame template.
const (
	pR = -1 - iota // red 0-255
	pG             // green 0-255
	pB             // blue 0-255
	pI             // brightness 0-100
	pV             // effect code or speed 0-100
)

type Model struct {
	ID        string
	Label     string
	Prefixes  []string // device names that pick this model automatically
	Chars     []uint16 // characteristics to write to, best first
	On, Off   []int
	Color     []int
	Bright    []int
	Effect    []int
	Speed     []int
	Effects   string  // which effect list fits
	Handshake [][]int // sent once after connecting
	Settle    time.Duration
}

var stdChars = []uint16{0xfff3, 0xffe1}

var models = []Model{
	{
		ID: "elk", Label: "ELK-BLEDOM (standard)", Prefixes: []string{"ELK-BLEDOM"}, Chars: stdChars,
		On:      []int{0x7e, 0x00, 0x04, 0xf0, 0x00, 0x01, 0xff, 0x00, 0xef},
		Off:     []int{0x7e, 0x00, 0x04, 0x00, 0x00, 0x00, 0xff, 0x00, 0xef},
		Color:   []int{0x7e, 0x00, 0x05, 0x03, pR, pG, pB, 0x00, 0xef},
		Bright:  []int{0x7e, 0x00, 0x01, pI, 0xff, 0x00, 0xff, 0x00, 0xef},
		Effect:  []int{0x7e, 0x00, 0x03, pV, 0x03, 0x00, 0x00, 0x00, 0xef},
		Speed:   []int{0x7e, 0x00, 0x02, pV, 0x00, 0x00, 0x00, 0x00, 0xef},
		Effects: "std", Settle: 30 * time.Millisecond,
	},
	{
		ID: "elk-b", Label: "ELK-BLEDOM (variant B)", Chars: stdChars,
		On:      []int{0x7e, 0x04, 0x04, 0xf0, 0x00, 0x01, 0xff, 0x00, 0xef},
		Off:     []int{0x7e, 0x04, 0x04, 0x00, 0x00, 0x00, 0xff, 0x00, 0xef},
		Color:   []int{0x7e, 0x07, 0x05, 0x03, pR, pG, pB, 0x10, 0xef},
		Bright:  []int{0x7e, 0x04, 0x01, pI, 0x01, 0xff, 0x02, 0x01, 0xef},
		Effect:  []int{0x7e, 0x07, 0x03, pV, 0x03, 0xff, 0xff, 0x00, 0xef},
		Speed:   []int{0x7e, 0x07, 0x02, pV, 0x00, 0x00, 0x00, 0x00, 0xef},
		Effects: "std", Settle: 30 * time.Millisecond,
	},
	{
		ID: "bledob", Label: "ELK-BLEDOB (Lotus Lamp X)", Prefixes: []string{"ELK-BLEDOB", "ELK-BLEDOM0E"}, Chars: stdChars,
		On:      []int{0x7e, 0x07, 0x04, 0xff, 0x00, 0x01, 0x02, 0x01, 0xef},
		Off:     []int{0x7e, 0x07, 0x04, 0x00, 0x00, 0x00, 0x02, 0x01, 0xef},
		Color:   []int{0x7e, 0x07, 0x05, 0x03, pR, pG, pB, 0x10, 0xef},
		Bright:  []int{0x7e, 0x04, 0x01, pI, 0x01, 0xff, 0x02, 0x01, 0xef},
		Effect:  []int{0x7e, 0x07, 0x03, pV, 0x03, 0xff, 0xff, 0x00, 0xef},
		Speed:   []int{0x7e, 0x07, 0x02, pV, 0x00, 0x00, 0x00, 0x00, 0xef},
		Effects: "std", Settle: 60 * time.Millisecond,
	},
	{
		ID: "bleddm", Label: "ELK-BLEDDM", Prefixes: []string{"ELK-BLEDDM"}, Chars: stdChars,
		On:      []int{0x7e, 0x04, 0x04, 0xf0, 0x00, 0x01, 0xff, 0x00, 0xef},
		Off:     []int{0x7e, 0x04, 0x04, 0x00, 0x00, 0x00, 0xff, 0x00, 0xef},
		Color:   []int{0x7e, 0x00, 0x05, 0x03, pR, pG, pB, 0x00, 0xef},
		Bright:  []int{0x7e, 0x04, 0x01, pI, 0xff, 0x00, 0xff, 0x00, 0xef},
		Effect:  []int{0x7e, 0x05, 0x03, pV, 0x03, 0xff, 0xff, 0x00, 0xef},
		Speed:   []int{0x7e, 0x04, 0x02, pV, 0xff, 0xff, 0xff, 0x00, 0xef},
		Effects: "std", Settle: 100 * time.Millisecond,
	},
	{
		ID: "elk-ble", Label: "ELK-BLE", Prefixes: []string{"ELK-BLE"}, Chars: stdChars,
		On:      []int{0x7e, 0x00, 0x04, 0xf0, 0x00, 0x01, 0xff, 0x00, 0xef},
		Off:     []int{0x7e, 0x00, 0x04, 0x00, 0x00, 0x00, 0xff, 0x00, 0xef},
		Color:   []int{0x7e, 0x00, 0x05, 0x03, pR, pG, pB, 0x00, 0xef},
		Bright:  []int{0x7e, 0x04, 0x01, pI, 0xff, 0x00, 0xff, 0x00, 0xef},
		Effect:  []int{0x7e, 0x00, 0x03, pV, 0x03, 0x00, 0x00, 0x00, 0xef},
		Speed:   []int{0x7e, 0x00, 0x02, pV, 0x00, 0x00, 0x00, 0x00, 0xef},
		Effects: "std", Settle: 30 * time.Millisecond,
	},
	{
		ID: "melk", Label: "MELK", Prefixes: []string{"MELK"}, Chars: stdChars,
		On:        []int{0x7e, 0x00, 0x04, 0x01, 0x00, 0x00, 0x00, 0x00, 0xef},
		Off:       []int{0x7e, 0x00, 0x04, 0x00, 0x00, 0x00, 0xff, 0x00, 0xef},
		Color:     []int{0x7e, 0x00, 0x05, 0x03, pR, pG, pB, 0x00, 0xef},
		Bright:    []int{0x7e, 0x04, 0x01, pI, 0xff, 0x00, 0xff, 0x00, 0xef},
		Effect:    []int{0x7e, 0x05, 0x03, pV, 0x06, 0xff, 0xff, 0x00, 0xef},
		Speed:     []int{0x7e, 0x04, 0x02, pV, 0xff, 0xff, 0xff, 0x00, 0xef},
		Effects:   "melk",
		Handshake: [][]int{{0x7e, 0x07, 0x83}, {0x7e, 0x04, 0x04}},
		Settle:    50 * time.Millisecond,
	},
	{
		ID: "ledble", Label: "LEDBLE", Prefixes: []string{"LEDBLE"}, Chars: []uint16{0xffe1, 0xfff3},
		On:      []int{0x7e, 0x00, 0x04, 0x01, 0x00, 0x00, 0x00, 0x00, 0xef},
		Off:     []int{0x7e, 0x00, 0x04, 0x00, 0x00, 0x00, 0xff, 0x00, 0xef},
		Color:   []int{0x7e, 0x00, 0x05, 0x03, pR, pG, pB, 0x00, 0xef},
		Bright:  []int{0x7e, 0x00, 0x01, pI, 0x00, 0x00, 0x00, 0x00, 0xef},
		Effect:  []int{0x7e, 0x00, 0x03, pV, 0x03, 0x00, 0x00, 0x00, 0xef},
		Speed:   []int{0x7e, 0x00, 0x02, pV, 0x00, 0x00, 0x00, 0x00, 0xef},
		Effects: "std", Settle: 30 * time.Millisecond,
	},
}

type Effect struct {
	Code  int    `json:"code"`
	Label string `json:"label"`
}

// The effects shown in the app, a short list on purpose. Codes are the controllers' own.
var effectSets = map[string][]Effect{
	"std": {
		{0x8a, "Rainbow fade"}, {0x88, "Rainbow jump"}, {0x95, "Rainbow strobe"},
		{0x89, "RGB fade"}, {0x87, "RGB jump"},
		{0x8b, "Breathe red"}, {0x8c, "Breathe green"}, {0x8d, "Breathe blue"},
		{0x90, "Breathe pink"}, {0x91, "Breathe white"},
		{0x92, "Red ↔ green"}, {0x93, "Red ↔ blue"},
	},
	"melk": {
		{0x00, "Auto play"}, {0x10, "Rainbow"}, {0x20, "Colour wave"}, {0x30, "Breathing"},
		{0x40, "Strobe"}, {0x80, "RGB jump"}, {0x90, "RGB fade"},
	},
}

func modelByID(id string) (Model, bool) {
	for _, m := range models {
		if m.ID == id {
			return m, true
		}
	}
	return models[0], false
}

// detectModel picks the model from the name the strip advertises (longest prefix wins).
// ok is false when the name is unknown and the standard ELK-BLEDOM frames are a guess.
func detectModel(name string) (id string, ok bool) {
	n := strings.ToUpper(strings.TrimSpace(name))
	best, bestLen := models[0].ID, 0
	for _, m := range models {
		for _, p := range m.Prefixes {
			if strings.HasPrefix(n, p) && len(p) > bestLen {
				best, bestLen = m.ID, len(p)
			}
		}
	}
	return best, bestLen > 0
}

// looksLikeLED tells which scanned devices are probably LED controllers, to list them first.
func looksLikeLED(name string) bool {
	n := strings.ToUpper(name)
	if _, ok := detectModel(n); ok {
		return true
	}
	for _, p := range []string{"ELK", "MELK", "LEDBLE", "LED", "BLEDOM", "LAMP", "QHM", "TRIONES", "DUOCO"} {
		if strings.Contains(n, p) {
			return true
		}
	}
	return false
}

func fill(tpl []int, r, g, b, i, v int) []byte {
	if len(tpl) == 0 {
		return nil
	}
	out := make([]byte, len(tpl))
	for k, x := range tpl {
		switch x {
		case pR:
			x = r
		case pG:
			x = g
		case pB:
			x = b
		case pI:
			x = i
		case pV:
			x = v
		}
		out[k] = byte(clamp(x, 0, 255))
	}
	return out
}

func clamp(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func (m Model) power(on bool) []byte {
	if on {
		return fill(m.On, 0, 0, 0, 0, 0)
	}
	return fill(m.Off, 0, 0, 0, 0, 0)
}

func (m Model) color(c RGB) []byte    { return fill(m.Color, c.R, c.G, c.B, 0, 0) }
func (m Model) bright(pct int) []byte { return fill(m.Bright, 0, 0, 0, clamp(pct, 0, 100), 0) }
func (m Model) effect(code int) []byte {
	return fill(m.Effect, 0, 0, 0, 0, clamp(code, 0, 255))
}
func (m Model) speed(pct int) []byte { return fill(m.Speed, 0, 0, 0, 0, clamp(pct, 0, 100)) }

func (m Model) handshake() [][]byte {
	var out [][]byte
	for _, h := range m.Handshake {
		out = append(out, fill(h, 0, 0, 0, 0, 0))
	}
	return out
}

func (m Model) hasEffect(code int) bool {
	for _, e := range effectSets[m.Effects] {
		if e.Code == code {
			return true
		}
	}
	return false
}

// restoreFrames brings a strip back to a saved state: power, then the colour or the effect,
// then brightness. A live effect needs no colour: the animator sends it.
func (m Model) restoreFrames(st State, t Tune) [][]byte {
	if !st.On {
		return [][]byte{m.power(false)}
	}
	out := [][]byte{m.power(true)}
	switch st.Mode {
	case "effect":
		out = append(out, m.effect(st.Effect), m.speed(st.Speed))
	case "live":
	default:
		out = append(out, m.color(ledColor(st.Color, t)))
	}
	return append(out, m.bright(st.Brightness))
}

type modelInfo struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

func modelList() []modelInfo {
	out := make([]modelInfo, 0, len(models))
	for _, m := range models {
		out = append(out, modelInfo{m.ID, m.Label})
	}
	return out
}
