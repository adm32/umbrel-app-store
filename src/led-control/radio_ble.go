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
			found(Seen{Addr: strings.ToUpper(res.Address.MAC.String()), Name: res.LocalName(), RSSI: int(res.RSSI)})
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
		if err != nil && ctx.Err() == nil {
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
	for _, s := range svcs {
		cs, err := s.DiscoverCharacteristics(nil)
		if err != nil {
			continue
		}
		for _, c := range cs {
			all[c.UUID().String()] = c
		}
	}
	for _, want := range chars {
		if c, ok := all[bluetooth.New16BitUUID(want).String()]; ok {
			l.c = c
			return l, nil
		}
	}
	l.Close()
	return nil, errors.New("this device has no LED control characteristic (fff3 / ffe1)")
}

type bleLink struct {
	r        *bleRadio
	dev      bluetooth.Device
	c        bluetooth.DeviceCharacteristic
	key      string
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
