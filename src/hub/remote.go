package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Remote passes on what phones and tablets touch to the PC, which keeps a connection open for it.
// The PC decides what it does with it, see remote.go in adm32/hub.
type Remote struct {
	pc *PC

	mutex   sync.Mutex
	stream  *stream // To the PC, nil without one
	phones  map[*socket]bool
	tickets map[string]time.Time
}

const (
	ticketValid = 30 * time.Second
	mostPhones  = 8
	streamGone  = 50 * time.Second // The PC sends something every 20 seconds
)

func newRemote(pc *PC) *Remote {
	return &Remote{pc: pc, phones: map[*socket]bool{}, tickets: map[string]time.Time{}}
}

// ticket opens one connection. Only the page can get one, while other websites could open a
// connection with the login of the browser.
func (r *Remote) ticket() string {
	content := make([]byte, 16)
	rand.Read(content)
	name := hex.EncodeToString(content)
	r.mutex.Lock()
	defer r.mutex.Unlock()
	for old, at := range r.tickets {
		if time.Since(at) > ticketValid {
			delete(r.tickets, old)
		}
	}
	if len(r.tickets) < 100 {
		r.tickets[name] = time.Now()
	}
	return name
}

func (r *Remote) use(ticket string) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	at, ok := r.tickets[ticket]
	delete(r.tickets, ticket)
	return ok && time.Since(at) < ticketValid
}

// state tells the page whether the PC can be controlled: ready, off, or not allowed.
func (r *Remote) state() []byte {
	r.mutex.Lock()
	ready := r.stream != nil
	r.mutex.Unlock()
	pc := r.pc.State()
	state := "off"
	if ready {
		state = "ready"
	} else if pc.Online {
		state = "closed"
	}
	content, _ := json.Marshal(map[string]string{"pc": state, "name": pc.Report.Name})
	return content
}

func (r *Remote) tellAll(content []byte) {
	r.mutex.Lock()
	phones := make([]*socket, 0, len(r.phones))
	for phone := range r.phones {
		phones = append(phones, phone)
	}
	r.mutex.Unlock()
	for _, phone := range phones {
		if phone.write(opText, content) != nil {
			phone.connection.Close()
		}
	}
}

// phone is one open page. It is behind Umbrel's login.
func (r *Remote) phone(w http.ResponseWriter, request *http.Request) {
	if !r.use(request.PathValue("ticket")) {
		http.Error(w, "Open the page again", http.StatusForbidden)
		return
	}
	s, err := openSocket(w, request)
	if err != nil {
		return
	}
	defer s.connection.Close()
	r.mutex.Lock()
	full := len(r.phones) >= mostPhones
	if !full {
		r.phones[s] = true
	}
	r.mutex.Unlock()
	if full {
		s.write(opClose, nil)
		return
	}
	defer func() {
		r.mutex.Lock()
		delete(r.phones, s)
		r.mutex.Unlock()
		r.toPC([]byte(`{"r":true}`)) // It may have held a button
	}()
	last := r.state()
	if s.write(opText, last) != nil {
		return
	}
	for {
		content, err := s.read()
		if err != nil {
			return
		}
		if string(content) == "?" { // Every few seconds, so a PC that was turned on shows up
			if now := r.state(); string(now) != string(last) {
				last = now
			}
			if s.write(opText, last) != nil {
				return
			}
			continue
		}
		r.toPC(content)
	}
}

func (r *Remote) toPC(content []byte) {
	r.mutex.Lock()
	stream := r.stream
	r.mutex.Unlock()
	if stream == nil || len(content) == 0 {
		return
	}
	if stream.write(content) != nil {
		stream.connection.Close()
	}
}

// computer is the connection from the PC. It is open to the network, so it needs the key.
func (r *Remote) computer(w http.ResponseWriter, request *http.Request) {
	const refused = "connect this PC again from the hub's settings"
	hello, err := io.ReadAll(http.MaxBytesReader(w, request.Body, 1024))
	key := r.pc.store.Settings().AgentKey
	if err != nil || len(key) == 0 || !strings.EqualFold(request.Header.Get("Upgrade"), remoteUpgrade) {
		http.Error(w, refused, http.StatusForbidden)
		return
	}
	content, err := open(key, hello, []byte(remoteInfo))
	var said struct{ Time int64 }
	if err != nil || json.Unmarshal(content, &said) != nil {
		http.Error(w, refused, http.StatusForbidden)
		return
	}
	if err = r.pc.fresh(said.Time, string(hello[:12])); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	nonce := make([]byte, 12)
	rand.Read(nonce)
	answer, err := seal(key, nonce, hello[:12])
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	connection, buffer, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	defer connection.Close()
	connection.SetDeadline(time.Now().Add(10 * time.Second))
	header := "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: " + remoteUpgrade + "\r\n\r\n"
	if _, err = connection.Write(append([]byte(header), answer...)); err != nil {
		return
	}
	s, err := newStream(connection, buffer.Reader, key, hello[:12], nonce, false)
	if err != nil {
		log.Print(err)
		return
	}
	if _, err = s.read(); err != nil { // Shows that it has the key and this isn't a repetition
		return
	}
	connection.SetDeadline(time.Time{})

	r.mutex.Lock()
	old := r.stream
	r.stream = s
	r.mutex.Unlock()
	if old != nil {
		old.connection.Close()
	}
	r.tellAll(r.state())
	defer func() {
		r.mutex.Lock()
		mine := r.stream == s
		if mine {
			r.stream = nil
		}
		r.mutex.Unlock()
		if mine {
			r.tellAll(r.state())
		}
	}()
	for {
		connection.SetReadDeadline(time.Now().Add(streamGone))
		content, err := s.read()
		if err != nil {
			return
		}
		if len(content) == 0 { // Still there. The PC wants to know the same.
			if s.write(nil) != nil {
				return
			}
			continue
		}
		r.tellAll(content)
	}
}

// Forget ends the connection of a PC whose key was replaced.
func (r *Remote) Forget() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.stream != nil {
		r.stream.connection.Close()
	}
}

// fresh refuses what is old or was sent before.
func (p *PC) fresh(sent int64, nonce string) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.checkFresh(sent, nonce)
}

// checkFresh needs the mutex.
func (p *PC) checkFresh(sent int64, nonce string) error {
	now := p.now()
	if off := now.Sub(time.Unix(sent, 0)); off > allowedClock || off < -allowedClock {
		return errors.New("the clocks of the PC and the Umbrel differ by more than 5 minutes")
	}
	for old, at := range p.nonces {
		if now.Sub(at) > 2*allowedClock {
			delete(p.nonces, old)
		}
	}
	if _, used := p.nonces[nonce]; used {
		return errors.New("this was sent before")
	}
	p.nonces[nonce] = now
	return nil
}
