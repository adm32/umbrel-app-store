//go:build windows || linux

// LED Control – the real Bluetooth radio: Windows (WinRT) or Linux (BlueZ), through
// tinygo.org/x/bluetooth.
//
// Windows releases a device by itself when the strip drops off, so a link that was lost is
// never closed a second time. Writes run with a timeout because a write to a strip that went
// out of range can take a long time to fail.
package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"tinygo.org/x/bluetooth"
)

type bleRadio struct {
	a     *bluetooth.Adapter
	mu    sync.Mutex
	links map[string]*bleLink // by upper-case address
	scan  sync.Mutex          // the adapter runs one scan at a time
}

func newRadio() Radio {
	return &bleRadio{a: bluetooth.DefaultAdapter, links: map[string]*bleLink{}}
}

func (r *bleRadio) Enable() error {
	if err := r.a.Enable(); err != nil {
		return fmt.Errorf("Bluetooth is off or missing: %w", err)
	}
	r.a.SetConnectHandler(func(d bluetooth.Device, connected bool) {
		if connected {
			return
		}
		r.mu.Lock()
		l := r.links[strings.ToUpper(d.Address.MAC.String())]
		r.mu.Unlock()
		if l != nil {
			l.released.Store(true) // the library already let go of the device
			l.gone.Store(true)
		}
	})
	return nil
}

func (r *bleRadio) Scan(ctx context.Context, found func(Seen)) error {
	r.scan.Lock()
	defer r.scan.Unlock()
	done := make(chan error, 1)
	go func() {
		done <- r.a.Scan(func(_ *bluetooth.Adapter, res bluetooth.ScanResult) {
			s := Seen{Addr: strings.ToUpper(res.Address.MAC.String()), Name: res.LocalName(), RSSI: int(res.RSSI), Company: -1}
			if res.AdvertisementPayload != nil {
				for _, u := range res.ServiceUUIDs() {
					s.LEDSvc = s.LEDSvc || ledServices[u]
				}
				if md := res.ManufacturerData(); len(md) > 0 {
					s.Company = int(md[0].CompanyID)
				}
			}
			found(s)
		})
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		r.a.StopScan()
		select {
		case err := <-done:
			return err
		case <-time.After(5 * time.Second):
			return nil
		}
	}
}

// ledServices are the services LED controllers advertise.
var ledServices = map[bluetooth.UUID]bool{
	bluetooth.New16BitUUID(0xfff0): true,
	bluetooth.New16BitUUID(0xffe0): true,
	bluetooth.New16BitUUID(0xffd5): true,
}

func (r *bleRadio) Connect(ctx context.Context, addr string, chars []uint16) (Link, error) {
	mac, err := bluetooth.ParseMAC(addr)
	if err != nil {
		return nil, fmt.Errorf("bad address %q", addr)
	}
	type result struct {
		l   *bleLink
		err error
	}
	ch := make(chan result, 1)
	go func() {
		l, err := r.open(mac, chars)
		var nl *notLEDError
		if err != nil && !errors.As(err, &nl) && ctx.Err() == nil {
			// BlueZ only knows devices it has heard recently: listen briefly, then try again.
			if r.heard(ctx, strings.ToUpper(addr), 6*time.Second) {
				l, err = r.open(mac, chars)
			}
		}
		ch <- result{l, err}
	}()
	select {
	case res := <-ch:
		return linkOrNil(res.l), res.err
	case <-ctx.Done():
		go func() {
			if res := <-ch; res.l != nil {
				res.l.Close()
			}
		}()
		return nil, errors.New("the strip didn't answer: out of range, off at the wall, or connected to the phone app")
	}
}

func linkOrNil(l *bleLink) Link {
	if l == nil {
		return nil
	}
	return l
}

// heard listens until addr is seen (true) or the time is up.
func (r *bleRadio) heard(ctx context.Context, addr string, d time.Duration) bool {
	sctx, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	var seen atomic.Bool
	r.Scan(sctx, func(s Seen) {
		if s.Addr == addr && !seen.Swap(true) {
			cancel()
		}
	})
	return seen.Load()
}

func (r *bleRadio) open(mac bluetooth.MAC, chars []uint16) (*bleLink, error) {
	dev, err := r.a.Connect(bluetooth.Address{MACAddress: bluetooth.MACAddress{MAC: mac}},
		bluetooth.ConnectionParams{ConnectionTimeout: bluetooth.NewDuration(10 * time.Second)})
	if err != nil {
		return nil, err
	}
	l := &bleLink{r: r, dev: dev, key: strings.ToUpper(mac.String())}
	r.mu.Lock()
	r.links[l.key] = l
	r.mu.Unlock()

	svcs, err := dev.DiscoverServices(nil)
	if err != nil {
		l.Close()
		return nil, fmt.Errorf("could not read the strip's services: %w", err)
	}
	all := map[string]bluetooth.DeviceCharacteristic{}
	type line struct{ svc, char, props string }
	var layout []line
	for _, s := range svcs {
		cs, err := s.DiscoverCharacteristics(nil)
		if err != nil {
			layout = append(layout, line{s.UUID().String(), "(could not read: " + err.Error() + ")", ""})
			continue
		}
		if len(cs) == 0 {
			layout = append(layout, line{s.UUID().String(), "", ""})
		}
		for _, c := range cs {
			all[c.UUID().String()] = c
			layout = append(layout, line{s.UUID().String(), c.UUID().String(), charProps(c)})
		}
	}
	var target string
	for _, want := range chars {
		if c, ok := all[bluetooth.New16BitUUID(want).String()]; ok {
			l.c, target = c, c.UUID().String()
			break
		}
	}
	// Like the phone app: listen to the strip's status characteristic. Some controllers only
	// take commands once someone listens.
	notifying := map[string]bool{}
	for _, n := range []uint16{0xfff4, 0xffe2, 0xffe1} {
		u := bluetooth.New16BitUUID(n).String()
		c, ok := all[u]
		if !ok || (u == bluetooth.New16BitUUID(0xffe1).String() && target != u) {
			continue
		}
		if err := c.EnableNotifications(l.notified); err == nil {
			notifying[u] = true
		}
	}
	var b strings.Builder
	last := ""
	for _, ln := range layout {
		if ln.svc != last {
			fmt.Fprintf(&b, "service %s\n", ln.svc)
			last = ln.svc
		}
		if ln.char == "" {
			continue
		}
		fmt.Fprintf(&b, "  %s  %s", ln.char, ln.props)
		if ln.char == target {
			b.WriteString("  <- commands go here")
		}
		if notifying[ln.char] {
			b.WriteString("  <- notifications on")
		}
		b.WriteString("\n")
	}
	l.layout = b.String()
	if target == "" {
		l.Close()
		return nil, &notLEDError{Kind: guessDevice(l.layout), Layout: l.layout}
	}
	return l, nil
}

func (l *bleLink) notified(buf []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.notes = append(l.notes, time.Now().Format("15:04:05")+"  "+fmt.Sprintf("% x", buf))
	if len(l.notes) > 8 {
		l.notes = l.notes[len(l.notes)-8:]
	}
}

func (l *bleLink) Report() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.layout
	if l.withResp.Load() {
		s += "writes: with response (the characteristic refused writes without response)\n"
	} else {
		s += "writes: without response\n"
	}
	if len(l.notes) == 0 {
		return s + "notifications from the strip: none yet\n"
	}
	return s + "notifications from the strip:\n  " + strings.Join(l.notes, "\n  ") + "\n"
}

type bleLink struct {
	r        *bleRadio
	dev      bluetooth.Device
	c        bluetooth.DeviceCharacteristic
	key      string
	mu       sync.Mutex
	layout   string      // services and characteristics, for Report
	notes    []string    // last notifications
	withResp atomic.Bool // the characteristic only takes writes with response
	gone     atomic.Bool // unusable: lost or stopped answering
	released atomic.Bool // disconnected by the system: never Disconnect again
	closed   atomic.Bool
}

func (l *bleLink) Write(p []byte) error {
	if l.gone.Load() || l.closed.Load() {
		return errGone
	}
	done := make(chan error, 1)
	go func() {
		var err error
		if !l.withResp.Load() {
			_, err = l.c.WriteWithoutResponse(p)
			if err != nil && strings.Contains(err.Error(), "without response not") {
				l.withResp.Store(true)
			}
		}
		if l.withResp.Load() {
			_, err = l.c.Write(p)
		}
		done <- err
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(6 * time.Second):
		l.gone.Store(true)
		return errors.New("the strip stopped answering")
	}
}

func (l *bleLink) Alive() bool { return !l.gone.Load() && !l.closed.Load() }

func (l *bleLink) Close() {
	if l.closed.Swap(true) {
		return
	}
	l.r.mu.Lock()
	if l.r.links[l.key] == l {
		delete(l.r.links, l.key)
	}
	l.r.mu.Unlock()
	if !l.released.Load() {
		l.dev.Disconnect()
	}
}
