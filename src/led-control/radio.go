// LED Control – the Bluetooth radio seen through a small interface, so the rest of the program
// (and the tests) don't care whether it is the real one or the demo one.
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Seen is one device heard during a scan.
type Seen struct {
	Addr    string
	Name    string
	RSSI    int
	LEDSvc  bool // advertises an LED controller service (fff0, ffe0, ffd5)
	Company int  // manufacturer ID from the advertisement, -1 if none
}

type Radio interface {
	Enable() error
	// Scan reports devices until ctx ends.
	Scan(ctx context.Context, found func(Seen)) error
	// Connect opens a connection and finds the first of chars that the device has.
	Connect(ctx context.Context, addr string, chars []uint16) (Link, error)
}

// Link is an open connection to one strip.
type Link interface {
	Write(p []byte) error
	Alive() bool
	Close()
	// Report describes the device for the Details page: services, characteristics, the one
	// written to, and the last notifications it sent.
	Report() string
}

var errGone = errors.New("the connection was lost")

// notLEDError: the device answered, but has no LED control characteristic.
type notLEDError struct {
	Kind   string // what it looks like, e.g. "an iPhone or iPad"; "" if unknown
	Layout string // its services and characteristics
}

func (e *notLEDError) Error() string {
	if e.Kind != "" {
		return "not an LED strip: it looks like " + e.Kind
	}
	return "not an LED strip: it has no LED control characteristic (fff3 / ffe1)"
}

// guessDevice names a device from the services it offers.
func guessDevice(layout string) string {
	l := strings.ToLower(layout)
	switch {
	case strings.Contains(l, "7905f431-b5ce-4e99-a40f-4b1e122d00d0"), // Apple Notification Center
		strings.Contains(l, "89d3502b-0f36-433a-8ef4-c502ad55f8dc"): // Apple Media Service
		return "an iPhone or iPad"
	case strings.Contains(l, "d0611e78-bbb4-4591-a5f8-487910ae4366"): // Apple Continuity
		return "an Apple device (iPhone, iPad or Mac)"
	case strings.Contains(l, "00001812-"):
		return "a keyboard, mouse or game controller"
	case strings.Contains(l, "0000180d-"):
		return "a watch or fitness tracker"
	case strings.Contains(l, "0000184e-"), strings.Contains(l, "0000fe2c-"):
		return "headphones or a speaker"
	}
	return ""
}

// companyKind names a scanned device from its manufacturer ID, for the ones that are surely
// not LED strips.
func companyKind(id int) string {
	switch id {
	case 0x004c:
		return "Apple: iPhone, iPad, Mac, Watch or AirPods"
	case 0x0006:
		return "Microsoft: a Windows PC or accessory"
	case 0x0075:
		return "Samsung: phone, TV, watch or earbuds"
	case 0x00e0:
		return "Google: Android phone or Chromecast"
	}
	return ""
}

// ---------- demo radio (--demo, and tests) ----------

type demoRadio struct {
	mu      sync.Mutex
	devices []Seen
	writes  map[string][][]byte // addr -> frames received
	fail    map[string]int      // addr -> connection attempts to refuse
	delay   time.Duration
}

func newDemoRadio() *demoRadio {
	return &demoRadio{
		devices: []Seen{
			{Addr: "BE:58:20:00:1A:01", Name: "ELK-BLEDOM", RSSI: -58, Company: -1},
			{Addr: "BE:58:20:00:1A:02", Name: "", RSSI: -71, LEDSvc: true, Company: -1},
			{Addr: "5C:11:42:9E:00:10", Name: "Galaxy Buds", RSSI: -80, Company: 0x0075},
			{Addr: "6A:2F:11:C0:7E:31", Name: "", RSSI: -45, Company: 0x004c},
			{Addr: "F4:0A:22:31:9B:07", Name: "", RSSI: -77, Company: -1},
		},
		writes: map[string][][]byte{},
		fail:   map[string]int{},
	}
}

func (d *demoRadio) Enable() error { return nil }

func (d *demoRadio) Scan(ctx context.Context, found func(Seen)) error {
	d.mu.Lock()
	devs := append([]Seen(nil), d.devices...)
	d.mu.Unlock()
	for _, s := range devs {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(300 * time.Millisecond):
			found(s)
		}
	}
	<-ctx.Done()
	return nil
}

func (d *demoRadio) Connect(ctx context.Context, addr string, chars []uint16) (Link, error) {
	d.mu.Lock()
	known := false
	for _, s := range d.devices {
		known = known || strings.EqualFold(s.Addr, addr)
	}
	refuse := d.fail[addr] > 0
	if refuse {
		d.fail[addr]--
	}
	delay := d.delay
	d.mu.Unlock()
	if delay > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
	if !known || refuse {
		return nil, fmt.Errorf("%s did not answer", addr)
	}
	if layout, ok := demoOthers[strings.ToUpper(addr)]; ok {
		return nil, &notLEDError{Kind: guessDevice(layout), Layout: layout}
	}
	return &demoLink{r: d, addr: addr, alive: true}, nil
}

// demoOthers are pretend devices that answer but are not LED strips.
var demoOthers = map[string]string{
	"6A:2F:11:C0:7E:31": "service 7905f431-b5ce-4e99-a40f-4b1e122d00d0\n  69d1d8f3-45e1-49a8-9821-9bbdfdaad9d9  write\n",
	"F4:0A:22:31:9B:07": "service 0000180f-0000-1000-8000-00805f9b34fb\n  00002a19-0000-1000-8000-00805f9b34fb  read, notify\n",
}

func (d *demoRadio) frames(addr string) [][]byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([][]byte(nil), d.writes[addr]...)
}

type demoLink struct {
	r     *demoRadio
	addr  string
	mu    sync.Mutex
	alive bool
}

func (l *demoLink) Write(p []byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.alive {
		return errGone
	}
	l.r.mu.Lock()
	l.r.writes[l.addr] = append(l.r.writes[l.addr], append([]byte(nil), p...))
	l.r.mu.Unlock()
	return nil
}

func (l *demoLink) Alive() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.alive
}

func (l *demoLink) Close() {
	l.mu.Lock()
	l.alive = false
	l.mu.Unlock()
}

func (l *demoLink) Report() string {
	return "service 0000fff0-0000-1000-8000-00805f9b34fb\n" +
		"  0000fff3-0000-1000-8000-00805f9b34fb  write-without-response, write  <- commands go here\n" +
		"  0000fff4-0000-1000-8000-00805f9b34fb  notify  <- notifications on\n"
}
