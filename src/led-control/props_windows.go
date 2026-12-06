// LED Control – what a characteristic can do, in words (Windows exposes the flags).
package main

import (
	"strings"

	"tinygo.org/x/bluetooth"
)

func charProps(c bluetooth.DeviceCharacteristic) string {
	return propNames(c.Properties())
}

func propNames(p uint32) string {
	var out []string
	for _, f := range []struct {
		bit  uint32
		name string
	}{{0x02, "read"}, {0x04, "write-without-response"}, {0x08, "write"}, {0x10, "notify"}, {0x20, "indicate"}} {
		if p&f.bit != 0 {
			out = append(out, f.name)
		}
	}
	if len(out) == 0 {
		return "(no flags)"
	}
	return strings.Join(out, ", ")
}
