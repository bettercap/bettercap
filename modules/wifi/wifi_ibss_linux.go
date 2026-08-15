package wifi

import (
	"crypto/rand"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bettercap/bettercap/v2/core"
	"github.com/bettercap/bettercap/v2/network"
)

// IBSS shadow support.
//
// APs (hostapd since 2002, Broadcom firmwares, ...) drop a station whose
// association response is not ACKed at the 802.11 PHY level, and monitor
// interfaces never ACK. This makes a pure monitor-mode supplicant impossible
// on those APs. Since ACKs are hardware generated and must be sent within
// microseconds, they can not be injected from userspace.
//
// The workaround is an IBSS (ad-hoc) virtual interface with the same MAC
// address as the client: the card's RX filter accepts unicast frames
// addressed to it and the hardware ACKs them, exactly like an associated
// station, while the monitor interface does the real work.

const (
	ibssShadowName = "bcap-ibss"
	activeMonName  = "bcap-mon"
)

// shadowSSIDorDefault returns the configured ack-shadow SSID, or the default.
func (mod *WiFiModule) shadowSSIDorDefault() string {
	if mod.shadowSSID != "" && len(mod.shadowSSID) <= 32 {
		return mod.shadowSSID
	}
	return ibssShadowSSID
}

// stabilizeIBSSShadow reverts NetworkManager's take-over of the shadow
// interface (it flips new IBSS interfaces to managed mode and randomizes
// their MAC, which breaks join_ibss with EOPNOTSUPP) and returns the
// shadow's current MAC address.
func (mod *WiFiModule) stabilizeIBSSShadow() net.HardwareAddr {
	out, err := core.Exec("iw", []string{"dev", ibssShadowName, "info"})
	if err == nil && !strings.Contains(out, "type IBSS") {
		mod.Debug("the IBSS shadow was flipped to managed mode, reverting")
		mod.execLog("ip", "link", "set", ibssShadowName, "down")
		mod.execLog("iw", "dev", ibssShadowName, "set", "type", "ibss")
		mod.execLog("ip", "link", "set", ibssShadowName, "up")
	}

	raw, err := os.ReadFile(filepath.Join("/sys/class/net", ibssShadowName, "address"))
	if err != nil {
		return nil
	}
	mac, err := net.ParseMAC(strings.TrimSpace(string(raw)))
	if err != nil {
		return nil
	}
	return mac
}

// alignInterfaceWithShadow forces the module interface's MAC to the shadow
// one (drivers refuse duplicate MACs on IBSS/managed interfaces but accept
// them on monitor ones) and updates mod.iface accordingly.
func (mod *WiFiModule) alignInterfaceWithShadow(mac net.HardwareAddr) error {
	if mod.iface.HW.String() == mac.String() {
		return nil
	}
	mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "down")
	if out, err := core.Exec("ip", []string{"link", "set", "dev", mod.iface.Name(), "address", mac.String()}); err != nil {
		return fmt.Errorf("could not align %s MAC address with the shadow: ip: out=%s err=%v", mod.iface.Name(), out, err)
	}
	mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "up")
	mod.iface.HW = mac
	mod.iface.HwAddress = network.NormalizeMac(mac.String())
	return nil
}

// setupIBSSShadow creates the IBSS shadow interface on the same phy as the
// module interface and aligns the module interface MAC with it. It returns
// an error when the phy does not support IBSS virtual interfaces.
func (mod *WiFiModule) setupIBSSShadow() error {
	phy := network.InterfacePhy(mod.iface.Name())
	if phy == "" {
		return fmt.Errorf("could not determine the phy of %s", mod.iface.Name())
	}

	mod.Info("creating IBSS shadow interface to handle AP acknowledgements ...")

	// remove leftovers of a previous run, failure is expected if there are none
	mod.execLog("iw", "dev", ibssShadowName, "del")

	if out, err := core.Exec("iw", []string{"phy", phy, "interface", "add", ibssShadowName, "type", "ibss"}); err != nil {
		return fmt.Errorf("could not create IBSS interface: iw: out=%s err=%v", out, err)
	}

	mod.unmanageNetworkManager(ibssShadowName)

	mod.ibssShadowOrigMAC = mod.iface.HW

	// NetworkManager flips the interface to managed mode right after
	// creation: give it a moment to act, then revert
	mod.Debug("waiting for NetworkManager to settle on %s ...", ibssShadowName)
	time.Sleep(1500 * time.Millisecond)

	mac := mod.stabilizeIBSSShadow()
	if mac == nil {
		return fmt.Errorf("could not read %s MAC address", ibssShadowName)
	}

	mod.execLog("ip", "link", "set", ibssShadowName, "up")

	if err := mod.alignInterfaceWithShadow(mac); err != nil {
		return err
	}
	return nil
}

// joinIBSSShadow joins the shadow BSS on the given channel and waits for the
// phy to move there, reverting and rejoining if NetworkManager interferes.
// The cell BSSID is preconfigured: joining without one would make mac80211
// scan for a cell to merge with first, moving the phy (and the monitor
// interface with it) off channel. When the caller does not provide one, a
// random locally administered address is generated once and reused: it can
// not collide with any real AP, which would confuse clients' scan tables.
func (mod *WiFiModule) joinIBSSShadow(channel int, bssid net.HardwareAddr) error {
	if mod.ibssShadowChannel == channel {
		return nil
	}

	// leave the current cell first: mac80211 refuses to join a different
	// channel while joined (EALREADY); the stabilize loop below reverts any
	// NetworkManager interference this provokes
	mod.execLog("iw", "dev", ibssShadowName, "ibss", "leave")
	mod.ibssShadowChannel = 0

	if bssid == nil {
		if mod.ibssShadowCellMAC == nil {
			mod.ibssShadowCellMAC = net.HardwareAddr{0x02, 0xbc, 0xa9, 0, 0, 0}
			if _, err := rand.Read(mod.ibssShadowCellMAC[3:]); err != nil {
				return fmt.Errorf("could not generate a cell BSSID: %v", err)
			}
		}
		bssid = mod.ibssShadowCellMAC
	}

	freq := network.Dot11Chan2Freq(channel)
	join := func() {
		// NOTE: no ibss leave here, it provokes NetworkManager into flipping
		// the interface to managed mode again.
		// fixed-freq disables the periodic scans mac80211 does to find IBSS
		// cells to merge with, which would otherwise steal the phy channel
		// from the monitor interface every ~30 seconds.
		// The long beacon interval keeps the shadow's own IBSS beacons rare:
		// they go out with the rogue's BSSID as transmitter, and an associated
		// iOS client seeing ad-hoc beacons from its infra AP's MAC trips its
		// firmware association state machine (driver watchdog, ~1/min flaps).
		// PHY acknowledgements are generated from the interface MAC regardless
		// of how rarely it beacons. 10000 TU (~10 s) is the most rt2800usb
		// accepts (larger values are rejected with EINVAL).
		args := []string{"dev", ibssShadowName, "ibss", "join", mod.shadowSSIDorDefault(), fmt.Sprintf("%d", freq), "fixed-freq"}
		if bssid != nil {
			args = append(args, bssid.String())
		}
		args = append(args, "beacon-interval", "10000")
		if out, err := core.Exec("iw", args); err != nil {
			mod.Debug("ibss join failed: iw: out=%s err=%v", out, err)
		}
	}

	join()
	for i := 0; i < 160; i++ {
		if i > 0 && i%20 == 0 {
			// revert a possible flip and realign MACs if one happened
			if mac := mod.stabilizeIBSSShadow(); mac != nil {
				if mod.iface.HW.String() != mac.String() {
					mod.Debug("shadow MAC changed to %s, realigning", mac)
					if err := mod.alignInterfaceWithShadow(mac); err != nil {
						mod.Debug("could not realign with the shadow: %v", err)
					}
				}
				join()
			}
		}
		if network.GetInterfaceLiveChannel(ibssShadowName) == channel {
			mod.ibssShadowChannel = channel
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("shadow BSS did not move to channel %d", channel)
}

// teardownIBSSShadow removes the IBSS shadow interface and restores the
// module interface's original MAC address.
func (mod *WiFiModule) teardownIBSSShadow() {
	mod.execLog("ip", "link", "set", ibssShadowName, "down")
	mod.execLog("iw", "dev", ibssShadowName, "del")
	mod.ibssShadowChannel = 0
	mod.ibssShadowCellMAC = nil

	if mod.ibssShadowOrigMAC != nil {
		mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "down")
		mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "address", mod.ibssShadowOrigMAC.String())
		mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "up")
		mod.iface.HW = mod.ibssShadowOrigMAC
		mod.iface.HwAddress = network.NormalizeMac(mod.ibssShadowOrigMAC.String())
		mod.ibssShadowOrigMAC = nil
	}
}

// setupActiveMonitor creates a monitor interface with the active flag: the
// hardware will acknowledge incoming unicast frames addressed to it, which
// some APs require before starting the 4-way handshake. Only available on
// drivers supporting NL80211_FEATURE_ACTIVE_MONITOR (mt76, mt7601u).
func (mod *WiFiModule) setupActiveMonitor(phy string) (string, error) {
	// remove leftovers of a previous run, failure is expected if there are none
	mod.execLog("iw", "dev", activeMonName, "del")

	if out, err := core.Exec("iw", []string{"phy", phy, "interface", "add", activeMonName, "type", "monitor", "flags", "active"}); err != nil {
		return "", fmt.Errorf("could not create active monitor interface: iw: out=%s err=%v", out, err)
	}

	mod.unmanageNetworkManager(activeMonName)

	if out, err := core.Exec("ip", []string{"link", "set", activeMonName, "up"}); err != nil {
		return "", fmt.Errorf("could not bring %s up: ip: out=%s err=%v", activeMonName, out, err)
	}

	return activeMonName, nil
}

// teardownActiveMonitor removes the active monitor interface.
func (mod *WiFiModule) teardownActiveMonitor() {
	mod.execLog("ip", "link", "set", activeMonName, "down")
	mod.execLog("iw", "dev", activeMonName, "del")
}
