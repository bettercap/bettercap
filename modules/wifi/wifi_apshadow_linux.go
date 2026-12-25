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

// AP-mode ACK shadow.
//
// An alternative to the IBSS shadow for hardware acknowledgements: an AP-mode
// interface wearing the rogue BSSID ACKs client frames exactly like a real
// access point, while its own beacons and probe responses are ordinary
// infrastructure frames — indistinguishable from the rogue's persona to a
// client. The IBSS shadow instead emits ad-hoc frames with the rogue's BSSID
// as transmitter, which desyncs the association state machine of at least
// iOS 26 firmwares (driver watchdog "AMKS mismatch", ~1 reset/minute).
//
// The kernel AP never learns any stations (all management is answered by our
// injected frames), it only beacons a placeholder SSID and generates ACKs.

const apShadowName = "bcap-ap"

// setupAPShadow creates the AP-mode shadow interface on the same phy as the
// module interface and aligns the module interface MAC with it (the shadow's
// MAC becomes the rogue BSSID). The AP itself is started by startAPShadow
// once the channel is known.
func (mod *WiFiModule) setupAPShadow() error {
	phy := network.InterfacePhy(mod.iface.Name())
	if phy == "" {
		return fmt.Errorf("could not determine the phy of %s", mod.iface.Name())
	}

	mod.Info("creating AP shadow interface to handle client acknowledgements ...")

	// remove leftovers of a previous run, failure is expected if there are none
	mod.execLog("iw", "dev", apShadowName, "del")

	if out, err := core.Exec("iw", []string{"phy", phy, "interface", "add", apShadowName, "type", "__ap"}); err != nil {
		return fmt.Errorf("could not create AP shadow interface: iw: out=%s err=%v", out, err)
	}

	mod.unmanageNetworkManager(apShadowName)

	mod.ibssShadowOrigMAC = mod.iface.HW

	// NetworkManager may race the creation: give it a moment, then go on
	time.Sleep(1500 * time.Millisecond)

	mac := mod.stabilizeAPShadow()
	if mac == nil {
		return fmt.Errorf("could not read %s MAC address", apShadowName)
	}

	mod.execLog("ip", "link", "set", apShadowName, "up")

	if err := mod.alignInterfaceWithShadow(mac); err != nil {
		return err
	}
	return nil
}

// stabilizeAPShadow reverts NetworkManager's take-over of the shadow
// interface (it flips new interfaces to managed mode, which makes ap start
// fail with EOPNOTSUPP) and returns the shadow's current MAC address.
func (mod *WiFiModule) stabilizeAPShadow() net.HardwareAddr {
	out, err := core.Exec("iw", []string{"dev", apShadowName, "info"})
	if err == nil && !strings.Contains(out, "type AP") {
		mod.Debug("the AP shadow was flipped to managed mode, reverting")
		mod.execLog("ip", "link", "set", apShadowName, "down")
		mod.execLog("iw", "dev", apShadowName, "set", "type", "__ap")
		mod.execLog("ip", "link", "set", apShadowName, "up")
	}

	raw, err := os.ReadFile(filepath.Join("/sys/class/net", apShadowName, "address"))
	if err != nil {
		return nil
	}
	mac, err := net.ParseMAC(strings.TrimSpace(string(raw)))
	if err != nil {
		return nil
	}
	return mac
}

// startAPShadow starts the shadow AP on the given channel with a minimal
// placeholder network: long beacon interval, the only job is generating ACKs.
func (mod *WiFiModule) startAPShadow(channel int) error {
	ssid := mod.shadowSSIDorDefault()
	freq := network.Dot11Chan2Freq(channel)
	// the beacon head is a full management frame: 802.11 header with our
	// BSSID, then the fixed fields and the IE set (validated by cfg80211)
	head := []byte{0x80, 0x00, 0, 0}
	head = append(head, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff) // broadcast
	head = append(head, mod.iface.HW...)                    // addr2: BSSID
	head = append(head, mod.iface.HW...)                    // addr3: BSSID
	head = append(head, 0, 0)                               // sequence
	head = append(head, 0, 0, 0, 0, 0, 0, 0, 0)             // timestamp
	head = append(head, 0x10, 0x27)                         // interval: 10000 TU (the most rt2800usb accepts)
	head = append(head, 0x21, 0x04)                         // ESS + short preamble + short slot
	head = append(head, 0x00, byte(len(ssid)))
	head = append(head, []byte(ssid)...)
	head = append(head,
		0x03, 0x01, byte(channel), // DS parameter set
		0x01, 0x08, 0x82, 0x84, 0x8b, 0x96, 0x24, 0x30, 0x48, 0x6c, // rates
		0x05, 0x04, 0x00, 0x05, 0x00, 0x00) // TIM (mandatory for AP beacons)
	out, err := core.Exec("iw", []string{"dev", apShadowName, "ap", "start", ssid,
		fmt.Sprintf("%d", freq), "10000", "5", "head", fmt.Sprintf("%x", head)})
	if err != nil {
		return fmt.Errorf("could not start the AP shadow: iw: out=%s err=%v", out, err)
	}
	mod.ibssShadowChannel = channel
	return nil
}

// moveAPShadow stops the kernel AP shadow and restarts it on another channel,
// preserving its BSSID/MAC. Used by wifi.rogue.move while the rogue AP is
// running with ack_shadow=ap.
func (mod *WiFiModule) moveAPShadow(channel int) error {
	if mod.ibssShadowChannel == channel {
		return nil
	}
	mod.execLog("iw", "dev", apShadowName, "ap", "stop")
	if err := mod.startAPShadow(channel); err != nil {
		return err
	}
	return nil
}

// teardownAPShadow removes the AP shadow interface and restores the module
// interface's original MAC address.
func (mod *WiFiModule) teardownAPShadow() {
	mod.execLog("ip", "link", "set", apShadowName, "down")
	mod.execLog("iw", "dev", apShadowName, "del")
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
