package wifi

import (
	"context"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/network"
)

func (mod *WiFiModule) isInterfaceConnected() bool {
	if mod.radio != nil {
		return mod.radio.Healthy()
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		mod.Error("error while enumerating interfaces: %s", err)
		return false
	}

	for _, iface := range ifaces {
		if mod.iface.HwAddress == network.NormalizeMac(iface.HardwareAddr.String()) {
			return true
		}
	}

	return false
}

func (mod *WiFiModule) hopUnlocked(channel int) (mustStop bool) {
	return mod.tuneUnlocked(channel, mod.radio.SetChannel)
}

func (mod *WiFiModule) tuneUnlocked(channel int, tune func(int) error) (mustStop bool) {
	// mod.Debug("hopping on channel %d", channel)

	if err := tune(channel); err != nil {
		mod.State.Store("channel", network.NO_CHANNEL)
		// check if the device has been disconnected
		if !mod.radio.Healthy() {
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

func (mod *WiFiModule) onChannel(channel int, cb func()) {
	mod.chanLock.Lock()
	defer mod.chanLock.Unlock()

	prev := mod.stickChan
	mod.stickChan = channel

	mod.hopUnlocked(channel)

	cb()

	mod.stickChan = prev
}

func (mod *WiFiModule) notifyHopper() {
	if !mod.Running() {
		return
	}
	// Coalesce changes while the hopper is busy.
	select {
	case mod.hopChanges <- true:
	default:
	}
}

func (mod *WiFiModule) hopNext(index int) (next int, delay time.Duration, stop bool) {
	mod.chanLock.Lock()
	defer mod.chanLock.Unlock()

	n := len(mod.frequencies)
	delay = mod.hopPeriod
	if n == 0 {
		return 0, delay, false
	}
	if n > 14 {
		delay *= 2
	}
	index %= n
	channel := mod.stickChan
	if channel == 0 {
		channel = network.Dot11Freq2Chan(mod.frequencies[index])
	}
	next = (index + 1) % n
	if _, usb := mod.radio.(diagnosticRadio); usb {
		if !mod.radio.Healthy() {
			return next, delay, true
		}
		if current, _ := mod.State.Load("channel"); current == channel {
			return next, delay, false
		}
	}
	// A sweep only visits each channel briefly, so a radio with a lighter
	// tuning path may use it. A pinned or selected channel is tuned in full.
	tune := mod.radio.SetChannel
	if hopper, ok := mod.radio.(network.ChannelHopper); ok && mod.stickChan == 0 && n > 1 {
		tune = hopper.HopChannel
	}
	return next, delay, mod.tuneUnlocked(channel, tune)
}

// Readers schedule this after returning from their loop. Stop joins those
// readers, and a canceled context identifies an old session after a reopen.
func (mod *WiFiModule) stopCaptureSession(ctx context.Context) {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	if ctx.Err() == nil {
		_ = mod.stopLocked()
	}
}

func (mod *WiFiModule) channelHopper(ctx context.Context) {
	mod.Info("channel hopper started.")
	index := 0
	for ctx.Err() == nil && mod.Running() {
		next, delay, stop := mod.hopNext(index)
		if stop {
			go mod.stopCaptureSession(ctx)
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-mod.hopChanges:
			index = 0
		case <-time.After(delay):
			index = next
		}
	}
}
