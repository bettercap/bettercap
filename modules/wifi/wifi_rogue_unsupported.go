//go:build !linux

package wifi

import (
	"errors"
)

var errRogueUnsupported = errors.New("wifi.rogue is only supported on Linux")

func rogueSupported() bool { return false }

func (mod *WiFiModule) startRogue() error {
	return errRogueUnsupported
}

func (mod *WiFiModule) stopRogue() error {
	return errRogueUnsupported
}

func (mod *WiFiModule) rogueCleanup() {}

func (mod *WiFiModule) showRogue() error {
	return errRogueUnsupported
}

func (mod *WiFiModule) rogueDeauth(_, _ string) error {
	return errRogueUnsupported
}

func (mod *WiFiModule) rogueCSA(_ string) error {
	return errRogueUnsupported
}

func (mod *WiFiModule) rogueBTM(_, _ string) error {
	return errRogueUnsupported
}
