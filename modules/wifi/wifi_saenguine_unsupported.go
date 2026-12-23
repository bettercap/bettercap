//go:build !linux

package wifi

import (
	"errors"

	"github.com/bettercap/bettercap/v2/session"
)

var errSaenguineUnsupported = errors.New("wifi.saenguine is only supported on Linux")

type saenguineLink struct{}

func (mod *WiFiModule) registerSaenguineHandlers() {
	mod.AddHandler(session.NewModuleHandler("wifi.saenguine MODE|TARGET",
		`^wifi\.saenguine(?:\s+(.*))?$`,
		errSaenguineUnsupported.Error(),
		func([]string) error { return errSaenguineUnsupported }))
}

func (mod *WiFiModule) stopSaenguine() {}
