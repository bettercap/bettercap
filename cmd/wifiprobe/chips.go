//go:build usbwifi

package main

// Register every userland chip driver in the probe.
import (
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/all"
)
