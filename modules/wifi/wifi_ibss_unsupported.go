//go:build !linux

package wifi

import (
	"errors"
	"net"
)

func (mod *WiFiModule) setupIBSSShadow() error {
	return errors.New("IBSS shadow is only supported on Linux")
}

func (mod *WiFiModule) joinIBSSShadow(_ int, _ net.HardwareAddr) error {
	return errors.New("IBSS shadow is only supported on Linux")
}

func (mod *WiFiModule) teardownIBSSShadow() {}

func (mod *WiFiModule) setupActiveMonitor(_ string) (string, error) {
	return "", errors.New("active monitor mode is only supported on Linux")
}

func (mod *WiFiModule) teardownActiveMonitor() {}

func (mod *WiFiModule) setupWPSIBSSShadow(_ int) (net.HardwareAddr, error) {
	return nil, errors.New("IBSS shadow is only supported on Linux")
}
