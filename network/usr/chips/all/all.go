//go:build usbwifi

// Package all pulls in every userland WiFi chip driver. Import it (blank) to
// register them; bettercap does so in modules/wifi, so `go build -tags
// usbwifi` produces a binary with userland radio support and the default
// build stays exactly as it was.
package all

import (
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/run"
)
