// LED Control – BlueZ doesn't hand the characteristic flags to the library, so nothing to show.
package main

import "tinygo.org/x/bluetooth"

func charProps(bluetooth.DeviceCharacteristic) string { return "" }
