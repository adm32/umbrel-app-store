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
	Addr string
	Name string
	RSSI int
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
			{Addr: "BE:58:20:00:1A:01", Name: "ELK-BLEDOM", RSSI: -58},
			{Addr: "BE:58:20:00:1A:02", Name: "ELK-BLEDOM", RSSI: -71},
			{Addr: "5C:11:42:9E:00:10", Name: "Galaxy Buds", RSSI: -80},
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
	return &demoLink{r: d, addr: addr, alive: true}, nil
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
