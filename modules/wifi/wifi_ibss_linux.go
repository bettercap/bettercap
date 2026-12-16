package wifi

import (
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
	ibssShadowSSID = "shd-net"
	activeMonName  = "bcap-mon"
)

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
	mod.remanageNetworkManager(activeMonName)
}

// setupIBSSShadow creates the IBSS shadow interface on the same phy as the
// module interface. The IBSS interface keeps its assigned MAC address and the
// module interface's MAC is set to it (drivers refuse duplicate MACs on
// IBSS/managed interfaces but accept them on monitor ones). It returns an
// error when the phy does not support IBSS virtual interfaces.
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

	mod.ensureIBSSShadowType()

	raw, err := os.ReadFile(filepath.Join("/sys/class/net", ibssShadowName, "address"))
	if err != nil {
		return fmt.Errorf("could not read %s MAC address: %v", ibssShadowName, err)
	}
	ibssMAC, err := net.ParseMAC(strings.TrimSpace(string(raw)))
	if err != nil {
		return fmt.Errorf("could not parse %s MAC address: %v", ibssShadowName, err)
	}

	if out, err := core.Exec("ip", []string{"link", "set", ibssShadowName, "up"}); err != nil {
		return fmt.Errorf("could not bring %s up: ip: out=%s err=%v", ibssShadowName, out, err)
	}

	// the ACK filter matches our client address: align the module interface
	// MAC with the shadow one
	mod.ibssShadowOrigMAC = mod.iface.HW
	mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "down")
	if out, err := core.Exec("ip", []string{"link", "set", "dev", mod.iface.Name(), "address", ibssMAC.String()}); err != nil {
		return fmt.Errorf("could not align %s MAC address with the shadow: ip: out=%s err=%v", mod.iface.Name(), out, err)
	}
	mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "up")

	mod.iface.HW = ibssMAC
	mod.iface.HwAddress = network.NormalizeMac(ibssMAC.String())

	// NetworkManager flips the interface to managed mode right after
	// creation: give it a moment to act, then revert and join.
	mod.Debug("waiting for NetworkManager to settle on %s ...", ibssShadowName)
	time.Sleep(1500 * time.Millisecond)
	mod.ensureIBSSShadowType()

	// absorb the initial join transient for the first target
	if len(mod.bruteforce.rawTargets) > 0 {
		first := mod.bruteforce.rawTargets[0]
		mod.Info("joining shadow BSS on channel %d ...", first.channel)
		for attempt := 0; attempt < 3; attempt++ {
			if err := mod.joinIBSSShadow(first.channel, first.target.BSSID); err == nil {
				break
			} else {
				mod.Debug("initial shadow join: %v", err)
				time.Sleep(time.Second)
			}
		}
	}
	return nil
}

// ensureIBSSShadowType makes sure the shadow interface is still of type IBSS:
// NetworkManager likes to take over new interfaces and flip them to managed
// mode (join_ibss would then fail with EOPNOTSUPP).
func (mod *WiFiModule) ensureIBSSShadowType() {
	out, err := core.Exec("iw", []string{"dev", ibssShadowName, "info"})
	if err != nil || strings.Contains(out, "type IBSS") {
		return
	}
	mod.Debug("the IBSS shadow was flipped to managed mode, reverting")
	mod.execLog("ip", "link", "set", ibssShadowName, "down")
	mod.execLog("iw", "dev", ibssShadowName, "set", "type", "ibss")
	mod.execLog("ip", "link", "set", ibssShadowName, "up")
}

// joinIBSSShadow joins the shadow BSS on the given channel and waits for the
// phy to move there. The BSSID pins the IBSS to the target's BSSID so that
// the hardware filter accepts its frames.
func (mod *WiFiModule) joinIBSSShadow(channel int, bssid net.HardwareAddr) error {
	if mod.ibssShadowChannel == channel {
		return nil
	}

	freq := network.Dot11Chan2Freq(channel)
	join := func() {
		// NOTE: no ibss leave here, it provokes NetworkManager into flipping
		// the interface to managed mode again
		args := []string{"dev", ibssShadowName, "ibss", "join", ibssShadowSSID, fmt.Sprintf("%d", freq)}
		if bssid != nil {
			args = append(args, bssid.String())
		}
		if out, err := core.Exec("iw", args); err != nil {
			mod.Debug("ibss join failed: iw: out=%s err=%v", out, err)
		}
	}

	join()
	for i := 0; i < 60; i++ {
		if network.GetInterfaceLiveChannel(ibssShadowName) == channel {
			mod.ibssShadowChannel = channel
			return nil
		}
		if i > 0 && i%20 == 0 {
			mod.ensureIBSSShadowType()
			join()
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

	if mod.ibssShadowOrigMAC != nil {
		mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "down")
		mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "address", mod.ibssShadowOrigMAC.String())
		mod.execLog("ip", "link", "set", "dev", mod.iface.Name(), "up")
		mod.iface.HW = mod.ibssShadowOrigMAC
		mod.iface.HwAddress = network.NormalizeMac(mod.ibssShadowOrigMAC.String())
		mod.ibssShadowOrigMAC = nil
	}
}
