package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// These match link.go in adm32/hub.
type Report struct {
	Time      int64    `json:"time"`
	Name      string   `json:"name"`
	MAC       string   `json:"mac"`
	Version   string   `json:"version"`
	Stats     Stats    `json:"stats"`
	Running   []string `json:"running"`
	Playing   string   `json:"playing"`
	Message   string   `json:"message,omitempty"`
	AppsHash  string   `json:"appsHash"`
	Apps      []App    `json:"apps,omitempty"`
	PaperHash string   `json:"paperHash"`
	Paper     []byte   `json:"paper,omitempty"`
	Desktop   bool     `json:"desktop,omitempty"` // The desktop is showing Readings right now
	Switch    []Switch `json:"switch,omitempty"`  // Lights and plugs that were pressed on it
}

type Stats struct {
	CPU         float64         `json:"cpu"`
	MemoryUsed  uint64          `json:"memoryUsed"`
	MemoryTotal uint64          `json:"memoryTotal"`
	GPU         json.RawMessage `json:"gpu,omitempty"`
	Drives      []Drive         `json:"drives"`
	Uptime      int64           `json:"uptime"`
	Tailnet     []Peer          `json:"tailnet,omitempty"`
}

type Drive struct {
	Name  string `json:"name"`
	Used  uint64 `json:"used"`
	Total uint64 `json:"total"`
}

type Peer struct {
	Name   string `json:"name"`
	OS     string `json:"os"`
	Online bool   `json:"online"`
}

type App struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Game bool   `json:"game"`
	Icon []byte `json:"icon,omitempty"`
	Full bool   `json:"full"`
	Hash string `json:"hash"` // Of the icon, empty without one
}

type Answer struct {
	Commands  []string `json:"commands"`
	Watching  bool     `json:"watching"`
	AppsHash  string   `json:"appsHash"`
	PaperHash string   `json:"paperHash"`

	Readings *Readings `json:"readings,omitempty"` // Only for a Desktop
}

// Readings is all that the desktop of the PC gets to see: no addresses, tokens or settings.
type Readings struct {
	Home struct {
		Problem   string    `json:"problem"`
		Batteries []Battery `json:"batteries"`
		Things    []Thing   `json:"things"`
	} `json:"home"`
	Machine MachineState `json:"machine"`
	Play    struct {
		Days []PlayDay `json:"days"`
	} `json:"play"`
}

const (
	requestInfo  = "hub request 1"
	pcOffAfter   = 20 * time.Second
	commandValid = 15 * time.Second // Else a PC that starts later would still do it, like turning off
	allowedClock = 5 * time.Minute
	largestBody  = 48 << 20
	desktopGone  = 15 * time.Second // After its last request
	mostSwitches = 10               // In one report
)

type command struct {
	name string
	at   time.Time
}

type PC struct {
	store    *Store
	mutex    sync.Mutex
	commands []command
	nonces   map[string]time.Time
	savedAt  time.Time
	message  string
	messages int
	now      func() time.Time

	desktopAt time.Time
	readings  func() Readings
	turn      func(Switch) error
}

func newPC(store *Store, readings func() Readings, turn func(Switch) error) *PC {
	return &PC{store: store, nonces: map[string]time.Time{}, now: time.Now, readings: readings, turn: turn}
}

// Desktop says whether the PC's desktop is showing the readings.
func (p *PC) Desktop() bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.now().Sub(p.desktopAt) < desktopGone
}

// Pair makes a new key. The PC that was connected before then can't connect anymore.
func (p *PC) Pair() string {
	key := make([]byte, 32)
	rand.Read(key)
	if err := p.store.Change(func(s *Settings) { s.AgentKey = key }); err != nil {
		log.Print(err)
	}
	return base64.StdEncoding.EncodeToString(key)
}

func (p *PC) MAC() string {
	p.store.mutex.Lock()
	defer p.store.mutex.Unlock()
	return p.store.data.PC.MAC
}

type PCState struct {
	Known    bool      `json:"known"`
	Online   bool      `json:"online"`
	Seen     time.Time `json:"seen"`
	Report   Report    `json:"report"`
	Apps     []App     `json:"apps"`
	Message  string    `json:"message"`
	Messages int       `json:"messages"` // Goes up with every message
}

func (p *PC) State() PCState {
	p.mutex.Lock()
	message, messages := p.message, p.messages
	p.mutex.Unlock()
	p.store.mutex.Lock()
	defer p.store.mutex.Unlock()
	d := &p.store.data
	state := PCState{Known: d.PC.Name != "", Seen: d.PCSeen, Report: d.PC, Apps: d.Apps, Message: message, Messages: messages}
	state.Online = state.Known && p.now().Sub(d.PCSeen) < pcOffAfter
	if state.Apps == nil {
		state.Apps = []App{}
	}
	return state
}

// Send gives the PC a command with its next report, within 3 seconds.
func (p *PC) Send(name string) error {
	if !p.State().Online {
		return errors.New("The PC is off")
	}
	if name != "pc/shut_down" && name != "pc/cancel_shut_down" && !strings.HasPrefix(name, "open/") {
		return errors.New("Unknown command")
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.commands = append(p.commands, command{name, p.now()})
	return nil
}

// reports counts the reports being read. They can be big, and are only known to be from the PC at the
// end, so one device in the network can't take all the places.
type reports struct {
	mutex sync.Mutex
	from  map[string]int
	all   int
}

func (r *reports) enter(address string) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.all >= 6 || r.from[address] >= 2 {
		return false
	}
	if r.from == nil {
		r.from = map[string]int{}
	}
	r.from[address]++
	r.all++
	return true
}

func (r *reports) leave(address string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.all--
	if r.from[address]--; r.from[address] == 0 {
		delete(r.from, address)
	}
}

// Handler is what the PC talks to. It is open to the network, so everything needs the key.
func (p *PC) Handler(watching func() bool) http.Handler {
	mux := http.NewServeMux()
	var busy reports
	mux.HandleFunc("POST /agent", func(w http.ResponseWriter, r *http.Request) {
		address, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !busy.enter(address) {
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		defer busy.leave(address)
		http.NewResponseController(w).SetReadDeadline(time.Now().Add(20 * time.Second))
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, largestBody))
		key := p.store.Settings().AgentKey
		if err != nil || len(key) == 0 {
			http.Error(w, "connect this PC again from the hub's settings", http.StatusForbidden)
			return
		}
		content, err := open(key, body, []byte(requestInfo))
		var report Report
		if err != nil || json.Unmarshal(content, &report) != nil {
			http.Error(w, "connect this PC again from the hub's settings", http.StatusForbidden)
			return
		}
		answer, err := p.receive(report, string(body[:12]))
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		answer.Watching = watching()
		for _, s := range report.Switch[:min(len(report.Switch), mostSwitches)] {
			if err := p.turn(s); err != nil {
				log.Print(err)
			}
		}
		if report.Desktop {
			readings := p.readings()
			answer.Readings = &readings
		}
		content, _ = json.Marshal(answer)
		sealed, err := seal(key, content, body[:12])
		if err != nil {
			http.Error(w, "error", http.StatusInternalServerError)
			return
		}
		w.Write(sealed)
	})
	return mux
}

func (p *PC) receive(r Report, nonce string) (Answer, error) {
	now := p.now()
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if off := now.Sub(time.Unix(r.Time, 0)); off > allowedClock || off < -allowedClock {
		return Answer{}, errors.New("the clocks of the PC and the Umbrel differ by more than 5 minutes")
	}
	for old, at := range p.nonces {
		if now.Sub(at) > 2*allowedClock {
			delete(p.nonces, old)
		}
	}
	if _, used := p.nonces[nonce]; used {
		return Answer{}, errors.New("this was sent before")
	}
	p.nonces[nonce] = now
	if r.Desktop {
		p.desktopAt = now
	}
	if r.Message != "" {
		p.message = r.Message
		p.messages++
	}

	s := p.store
	s.mutex.Lock()
	defer s.mutex.Unlock()
	d := &s.data
	important := now.Sub(p.savedAt) > time.Minute
	if r.Apps != nil {
		s.keepIcons(r.Apps)
		d.Apps, d.AppsHash, important = r.Apps, r.AppsHash, true
	}
	if r.Paper != nil && strings.HasPrefix(http.DetectContentType(r.Paper), "image/") {
		if os.WriteFile(filepath.Join(s.folder, "wallpaper"), r.Paper, 0o600) == nil {
			d.PaperHash, important = r.PaperHash, true
		}
	}
	if r.Playing != "" && d.PC.Playing == r.Playing {
		for _, app := range d.Apps {
			if gap := now.Sub(d.PCSeen); app.ID == r.Playing && gap < 2*time.Minute {
				d.addPlay(now, app.Name, gap)
			}
		}
	}
	important = important || r.Playing != d.PC.Playing
	r.Apps, r.Paper, r.Desktop, r.Switch = nil, nil, false, nil
	d.PC, d.PCSeen = r, now
	if important {
		p.savedAt = now
		if err := s.save(); err != nil {
			log.Print(err)
		}
	}
	answer := Answer{Commands: []string{}, AppsHash: d.AppsHash, PaperHash: d.PaperHash}
	for _, c := range p.commands {
		if now.Sub(c.at) < commandValid {
			answer.Commands = append(answer.Commands, c.name)
		}
	}
	p.commands = nil
	return answer, nil
}

const keepDays = 366

func (d *saved) addPlay(now time.Time, game string, gap time.Duration) {
	day := now.Format(time.DateOnly)
	if d.Play[day] == nil {
		d.Play[day] = map[string]int{}
		oldest := now.AddDate(0, 0, -keepDays).Format(time.DateOnly)
		for old := range d.Play {
			if old < oldest {
				delete(d.Play, old)
			}
		}
	}
	d.Play[day][game] += int(gap.Round(time.Second).Seconds())
}

// keepIcons moves the icons to files and removes the ones that aren't used anymore.
func (s *Store) keepIcons(apps []App) {
	used := map[string]bool{}
	for i := range apps {
		if icon := apps[i].Icon; len(icon) > 0 {
			sum := sha256.Sum256(icon)
			apps[i].Hash = hex.EncodeToString(sum[:8])
			used[apps[i].Hash] = true
			if err := os.WriteFile(filepath.Join(s.folder, "icons", apps[i].Hash), icon, 0o600); err != nil {
				log.Print(err)
			}
		}
		apps[i].Icon = nil
	}
	files, _ := os.ReadDir(filepath.Join(s.folder, "icons"))
	for _, file := range files {
		if !used[file.Name()] {
			os.Remove(filepath.Join(s.folder, "icons", file.Name()))
		}
	}
}

func sortBy[T any](list []T, less func(a, b T) bool) {
	sort.SliceStable(list, func(i, j int) bool { return less(list[i], list[j]) })
}

func seal(key, content, info []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	rand.Read(nonce)
	return gcm.Seal(nonce, nonce, content, info), nil
}

func open(key, sealed, info []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	if len(sealed) < gcm.NonceSize() {
		return nil, errors.New("too short")
	}
	return gcm.Open(nil, sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():], info)
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
