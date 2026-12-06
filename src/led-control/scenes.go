// LED Control – scenes: one tap sets every strip. A few come built in; the user saves more
// from whatever the strips show now.
package main

import (
	"errors"
	"slices"
)

type Scene struct {
	ID    string           `json:"id"`
	Name  string           `json:"name"`
	Looks map[string]State `json:"looks,omitempty"` // saved: per strip id
	look  *State           // built in: the same for every strip
}

func look(mode string, c RGB, bright int, live string) *State {
	return &State{On: true, Mode: mode, Color: c, Brightness: bright, Live: live, Speed: 40}
}

var builtinScenes = []Scene{
	{ID: "relax", Name: "Relax", look: look("color", RGB{255, 120, 40}, 45, "")},
	{ID: "focus", Name: "Focus", look: look("color", RGB{225, 235, 255}, 100, "")},
	{ID: "movie", Name: "Movie", look: look("color", RGB{30, 40, 255}, 18, "")},
	{ID: "cosy", Name: "Cosy", look: look("live", RGB{255, 140, 40}, 70, "candle")},
	{ID: "party", Name: "Party", look: look("live", RGB{255, 255, 255}, 100, "rainbow")},
	{ID: "night", Name: "Night light", look: look("color", RGB{255, 25, 0}, 5, "")},
}

type sceneOut struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Builtin bool     `json:"builtin"`
	Colors  []string `json:"colors"` // for the button
}

func (s *Store) getScenes() []Scene {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append(slices.Clone(builtinScenes), s.scenes...)
}

func (m *Manager) sceneList() []sceneOut {
	out := []sceneOut{}
	for _, sc := range m.store.getScenes() {
		o := sceneOut{ID: sc.ID, Name: sc.Name, Builtin: sc.look != nil}
		looks := []State{}
		if sc.look != nil {
			looks = append(looks, *sc.look)
		}
		for _, st := range m.store.list() {
			if l, ok := sc.Looks[st.ID]; ok {
				looks = append(looks, l)
			}
		}
		for _, l := range looks {
			o.Colors = append(o.Colors, lookColor(l))
		}
		if len(o.Colors) == 0 {
			o.Colors = []string{"#333333"}
		}
		out = append(out, o)
	}
	return out
}

// lookColor is one colour that stands for a look, for buttons.
func lookColor(l State) string {
	switch {
	case !l.On:
		return "#222222"
	case l.Mode == "live":
		if e, ok := liveByID(l.Live); ok && len(e.Colors) > 0 {
			return e.Colors[0]
		}
		return "#9a7bff"
	case l.Mode == "effect":
		return "#9a7bff"
	}
	return l.Color.Hex()
}

// SaveScene stores what every strip shows now.
func (m *Manager) SaveScene(name string) (Scene, error) {
	name = cleanName(name, 30)
	if name == "" {
		return Scene{}, errors.New("give the scene a name")
	}
	strips := m.store.list()
	if len(strips) == 0 {
		return Scene{}, errors.New("add a strip first")
	}
	sc := Scene{ID: "s" + newID(), Name: name, Looks: map[string]State{}}
	for _, st := range strips {
		l := st.State
		l.LiveFrom, l.LiveFor = 0, 0
		if l.Live == sunrise.ID {
			l.Mode, l.Live, l.Color = "color", "", warmWhite
		}
		sc.Looks[st.ID] = l
	}
	m.store.mu.Lock()
	defer m.store.mu.Unlock()
	if len(m.store.scenes) >= 24 {
		return Scene{}, errors.New("that's a lot of scenes: remove one first")
	}
	m.store.scenes = append(m.store.scenes, sc)
	return sc, m.store.saveLocked()
}

func (m *Manager) RemoveScene(id string) error {
	m.store.mu.Lock()
	defer m.store.mu.Unlock()
	i := slices.IndexFunc(m.store.scenes, func(s Scene) bool { return s.ID == id })
	if i < 0 {
		return errors.New("no such scene (built-in scenes can't be removed)")
	}
	m.store.scenes = slices.Delete(m.store.scenes, i, i+1)
	return m.store.saveLocked()
}

// ApplyScene sets every strip the scene has a look for.
func (m *Manager) ApplyScene(id string) error {
	var sc *Scene
	for _, s := range m.store.getScenes() {
		if s.ID == id {
			sc = &s
			break
		}
	}
	if sc == nil {
		return errors.New("no such scene")
	}
	m.cancelSleep()
	for _, st := range m.store.list() {
		var l State
		switch {
		case sc.look != nil:
			l = *sc.look
		case sc.Looks != nil:
			var ok bool
			if l, ok = sc.Looks[st.ID]; !ok {
				continue
			}
		}
		m.setLook(st, l)
	}
	return nil
}

// setLook puts a strip into a look, keeping what doesn't apply to it.
func (m *Manager) setLook(st Strip, l State) {
	md, _ := modelByID(st.Model)
	if l.Mode == "effect" && !md.hasEffect(l.Effect) {
		l.Mode, l.Color = "color", RGB{255, 255, 255}
	}
	if l.Speed == 0 {
		l.Speed = st.State.Speed
	}
	if l.Brightness == 0 {
		l.Brightness = st.State.Brightness
	}
	m.store.update(st.ID, false, func(s *Strip) { s.State = l })
	if w := m.worker(st.ID); w != nil {
		w.enqueue("", md.restoreFrames(l, st.Tune))
	}
}
