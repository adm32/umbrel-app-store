//go:build windows || linux

package main

import (
	"testing"

	"tinygo.org/x/bluetooth"
)

// The address from a scan goes back into Connect as text: it must survive the round trip.
func TestMACRoundTrip(t *testing.T) {
	for _, s := range []string{"BE:58:20:00:1A:01", "00:11:22:33:44:55"} {
		m, err := bluetooth.ParseMAC(s)
		if err != nil || m.String() != s {
			t.Fatalf("%s -> %v %v", s, m, err)
		}
	}
}
