// LED Control – colour helpers: what a colour on screen needs to become on an LED strip.
//
// LEDs are linear: half power looks much brighter than half. Without correction orange (green at
// 48 %) looks yellow and pastels look white. Gamma 2.2 maps screen colours to LED power, then each
// strip's own tuning (red/green/blue strength) evens out cheap LEDs.
package main

import "math"

const gamma = 2.2

// Tune is a strip's colour balance: the strength of each channel in percent (30–100).
type Tune struct {
	R int `json:"r"`
	G int `json:"g"`
	B int `json:"b"`
}

func (t Tune) norm() Tune {
	if t.R == 0 && t.G == 0 && t.B == 0 {
		return Tune{100, 100, 100}
	}
	return Tune{clamp(t.R, 30, 100), clamp(t.G, 30, 100), clamp(t.B, 30, 100)}
}

var gammaTable = func() (t [256]int) {
	for i := range t {
		t[i] = int(math.Round(255 * math.Pow(float64(i)/255, gamma)))
	}
	return
}()

// ledColor turns a screen colour into the values to send.
func ledColor(c RGB, t Tune) RGB {
	t = t.norm()
	ch := func(v, pct int) int { return gammaTable[clamp(v, 0, 255)] * pct / 100 }
	return RGB{ch(c.R, t.R), ch(c.G, t.G), ch(c.B, t.B)}
}

// scale dims a colour (0–1) before gamma, so a fade looks even.
func scale(c RGB, k float64) RGB {
	k = math.Max(0, math.Min(1, k))
	return RGB{int(math.Round(float64(c.R) * k)), int(math.Round(float64(c.G) * k)), int(math.Round(float64(c.B) * k))}
}

func mix(a, b RGB, k float64) RGB {
	k = math.Max(0, math.Min(1, k))
	f := func(x, y int) int { return int(math.Round(float64(x) + (float64(y)-float64(x))*k)) }
	return RGB{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B)}
}

// along walks a looping palette: x 0..1 goes once round it, smoothly.
func along(p []RGB, x float64) RGB {
	x -= math.Floor(x)
	f := x * float64(len(p))
	i := int(f) % len(p)
	k := f - math.Floor(f)
	k = k * k * (3 - 2*k)
	return mix(p[i], p[(i+1)%len(p)], k)
}

func hsv(h, s, v float64) RGB {
	h = math.Mod(math.Mod(h, 360)+360, 360) / 60
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h, 2)-1))
	var r, g, b float64
	switch int(h) {
	case 0:
		r, g = c, x
	case 1:
		r, g = x, c
	case 2:
		g, b = c, x
	case 3:
		g, b = x, c
	case 4:
		r, b = x, c
	default:
		r, b = c, x
	}
	m := v - c
	to := func(f float64) int { return int(math.Round((f + m) * 255)) }
	return RGB{to(r), to(g), to(b)}
}

// kelvin gives the colour of white light at a colour temperature (1000–12000 K).
func kelvin(k float64) RGB {
	t := math.Max(1000, math.Min(12000, k)) / 100
	var r, g, b float64
	if t <= 66 {
		r = 255
		g = 99.4708025861*math.Log(t) - 161.1195681661
	} else {
		r = 329.698727446 * math.Pow(t-60, -0.1332047592)
		g = 288.1221695283 * math.Pow(t-60, -0.0755148492)
	}
	switch {
	case t >= 66:
		b = 255
	case t <= 19:
		b = 0
	default:
		b = 138.5177312231*math.Log(t-10) - 305.0447927307
	}
	cl := func(f float64) int { return clamp(int(math.Round(f)), 0, 255) }
	return RGB{cl(r), cl(g), cl(b)}
}

// noise is smooth random wobble in 0..1 (value noise), different for each seed.
func noise(x float64, seed int) float64 {
	i := math.Floor(x)
	f := x - i
	u := f * f * (3 - 2*f)
	a, b := hash01(int(i), seed), hash01(int(i)+1, seed)
	return a + (b-a)*u
}

func hash01(i, seed int) float64 {
	h := uint32(i)*374761393 + uint32(seed)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h) / 4294967295
}
