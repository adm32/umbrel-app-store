package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

type Settings struct {
	HomeURL   string   `json:"homeURL"`
	HomeToken string   `json:"homeToken"` // Never sent to the page
	Wake      string   `json:"wake"`      // What turns on the PC in Home Assistant
	AgentKey  []byte   `json:"agentKey"`
	Hidden    []string `json:"hidden"`
	Order     []string `json:"order"`
	Sites     []Site   `json:"sites"`
}

type saved struct {
	Settings  Settings                  `json:"settings"`
	PC        Report                    `json:"pc"` // The last report, so an off PC still shows its apps
	PCSeen    time.Time                 `json:"pcSeen"`
	Apps      []App                     `json:"apps"`
	AppsHash  string                    `json:"appsHash"`
	PaperHash string                    `json:"paperHash"`
	Play      map[string]map[string]int `json:"play"` // Day, game, seconds
}

// Store keeps everything in one JSON file, and pictures next to it.
type Store struct {
	mutex  sync.Mutex
	folder string
	data   saved
}

func openStore(folder string) (*Store, error) {
	s := &Store{folder: folder}
	if err := os.MkdirAll(filepath.Join(folder, "icons"), 0o700); err != nil {
		return nil, err
	}
	content, err := os.ReadFile(filepath.Join(folder, "hub.json"))
	if err == nil {
		err = json.Unmarshal(content, &s.data)
	} else if errors.Is(err, fs.ErrNotExist) {
		err = nil
		s.data.Settings = Settings{HomeURL: "http://host.docker.internal:8123", Hidden: []string{}, Sites: []Site{
			{"Zala Studio", "https://zalastudio.hu"}, {"Csaszko Barbershop", "https://csaszkobarbershop.hu"}}}
	}
	if s.data.Play == nil {
		s.data.Play = map[string]map[string]int{}
	}
	return s, err
}

// save needs the mutex.
func (s *Store) save() error {
	content, err := json.Marshal(s.data)
	if err != nil {
		return err
	}
	file := filepath.Join(s.folder, "hub.json")
	if err = os.WriteFile(file+".new", content, 0o600); err != nil {
		return err
	}
	return os.Rename(file+".new", file)
}

func (s *Store) Settings() Settings {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.data.Settings
}

func (s *Store) Change(change func(*Settings)) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	change(&s.data.Settings)
	return s.save()
}

var blobID = regexp.MustCompile(`^[0-9a-f]{16}$`)

func (s *Store) Icon(id string) []byte {
	if !blobID.MatchString(id) {
		return nil
	}
	content, _ := os.ReadFile(filepath.Join(s.folder, "icons", id))
	return content
}

func (s *Store) Paper() []byte {
	content, _ := os.ReadFile(filepath.Join(s.folder, "wallpaper"))
	return content
}

func (s *Store) PaperHash() string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.data.PaperHash
}

// PlayDay is how long was played on one day.
type PlayDay struct {
	Day     string `json:"day"`
	Seconds int    `json:"seconds"`
}

type PlayGame struct {
	Name    string `json:"name"`
	Seconds int    `json:"seconds"`
}

type PlayState struct {
	Days  []PlayDay  `json:"days"` // The last 7, today last
	Games []PlayGame `json:"games"`
}

func (s *Store) Play(now time.Time) PlayState {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	state := PlayState{Games: []PlayGame{}}
	games := map[string]int{}
	for i := 6; i >= 0; i-- {
		day := now.AddDate(0, 0, -i).Format(time.DateOnly)
		total := 0
		for game, seconds := range s.data.Play[day] {
			total += seconds
			games[game] += seconds
		}
		state.Days = append(state.Days, PlayDay{day, total})
	}
	for name, seconds := range games {
		state.Games = append(state.Games, PlayGame{name, seconds})
	}
	sortBy(state.Games, func(a, b PlayGame) bool {
		return a.Seconds > b.Seconds || a.Seconds == b.Seconds && a.Name < b.Name
	})
	return state
}
