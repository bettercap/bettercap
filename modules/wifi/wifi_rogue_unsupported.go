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

func (mod *WiFiModule) rogueRaw(_ string) error {
	return errRogueUnsupported
}

func (mod *WiFiModule) rogueProbe(_, _ string, _ int, _ string) error {
	return errRogueUnsupported
}

func (mod *WiFiModule) rogueMove(_ int) error {
	return errRogueUnsupported
}

func (mod *WiFiModule) rogueBait(_ string, _ int) error {
	return errRogueUnsupported
}

func (mod *WiFiModule) rogueChain(_ string, _, _ int) error {
	return errRogueUnsupported
}
