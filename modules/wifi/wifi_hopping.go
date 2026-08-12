package wifi

import (
	"net"
	"strings"
	"time"

	"github.com/bettercap/bettercap/v2/network"
)

func (mod *WiFiModule) isInterfaceConnected() bool {
	// check by index and not by MAC address: the MAC can legitimately
	// change (NetworkManager randomization, IBSS shadow alignment), while
	// the interface index only disappears when the device really is gone
	_, err := net.InterfaceByIndex(mod.iface.Index)
	return err == nil
}

func (mod *WiFiModule) hopUnlocked(channel int) (mustStop bool) {
	// mod.Debug("hopping on channel %d", channel)

	if network.GetInterfaceLiveChannel(mod.iface.Name()) == channel {
		// already there (e.g. pinned by another vif on the same phy)
		mod.State.Store("channel", channel)
		network.SetInterfaceCurrentChannel(mod.iface.Name(), channel)
		return false
	}

	err := network.SetInterfaceChannel(mod.iface.Name(), channel)
	if err != nil && strings.Contains(err.Error(), "busy") {
		// a managed interface that is up holds the channel context and
		// refuses changes (EBUSY): take it down and retry, forcing monitor
		// mode as a last resort
		mod.Debug("hop to channel %d failed (%v), deactivating %s and retrying", channel, err, mod.iface.Name())
		if network.DeactivateInterface(mod.iface.Name()) == nil {
			err = network.SetInterfaceChannel(mod.iface.Name(), channel)
		}
		if err != nil && network.ForceMonitorMode(mod.iface.Name()) == nil {
			err = network.SetInterfaceChannel(mod.iface.Name(), channel)
		}
	}

	if err != nil {
		// check if the device has been disconnected
		if mod.isInterfaceConnected() == false {
			mod.Error("interface %s disconnected, stopping module", mod.iface.Name())
			mustStop = true
		} else {
			// throttle the warning on persistent failures
			mod.hopErrors++
			if mod.hopErrors == 1 || mod.hopErrors%50 == 0 {
				mod.Warning("error while hopping to channel %d: %s (suppressing repeats, %d so far)", channel, err, mod.hopErrors)
			} else {
				mod.Debug("error while hopping to channel %d: %s", channel, err)
			}
		}
		return
	}

	mod.hopErrors = 0
	mod.State.Store("channel", channel)

	return
}

func (mod *WiFiModule) hop(channel int) (mustStop bool) {
	mod.chanLock.Lock()
	defer mod.chanLock.Unlock()

	return mod.hopUnlocked(channel)
}

func (mod *WiFiModule) onChannel(channel int, cb func()) {
	mod.chanLock.Lock()
	defer mod.chanLock.Unlock()

	prev := mod.stickChan
	mod.stickChan = channel

	mod.hopUnlocked(channel)

	cb()

	mod.stickChan = prev
}

func (mod *WiFiModule) channelHopper() {
	mod.reads.Add(1)
	defer mod.reads.Done()

	mod.Info("channel hopper started.")

	for mod.Running() {
		delay := mod.hopPeriod
		// if we have both 2.4 and 5ghz capabilities, we have
		// more channels, therefore we need to increase the time
		// we hop on each one otherwise me lose information
		if len(mod.frequencies) > 14 {
			delay = delay * 2
		}

		frequencies := mod.frequencies

	loopCurrentChannels:
		for _, frequency := range frequencies {
			channel := network.Dot11Freq2Chan(frequency)
			// stick to the access point channel as long as it's selected
			// or as long as we're deauthing on it
			if mod.stickChan != 0 {
				channel = mod.stickChan
			}

			if stop := mod.hop(channel); stop {
				mod.forcedStop()
				return
			}

			select {
			case <-mod.hopChanges:
				mod.Debug("hop changed")
				break loopCurrentChannels
			case <-time.After(delay):
				if !mod.Running() {
					return
				}
			}
		}
	}
}
