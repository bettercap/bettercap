package wifi

import (
	"time"

	"github.com/bettercap/bettercap/v2/network"
)

func (mod *WiFiModule) injectPacket(data []byte) {
	if err := mod.requiresInjection("wifi injection"); err != nil {
		mod.Error("%v", err)
		return
	}

	if err := mod.handle.WritePacketData(data); err != nil {
		mod.Error("could not inject WiFi packet: %s", err)
		mod.Session.Queue.TrackError()
	} else {
		mod.Session.Queue.TrackSent(uint64(len(data)))
	}

	// let the network card breath a little, unless the radio paces itself:
	// a userland driver schedules its own TX and relies on hardware retry.
	if mod.radio == nil || !network.IsUserlandSpec(mod.radio.Name()) {
		time.Sleep(10 * time.Millisecond)
	}
}
