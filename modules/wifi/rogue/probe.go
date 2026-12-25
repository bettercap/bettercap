package rogue

import (
	"fmt"
	"net"

	"github.com/bettercap/bettercap/v2/packets"
)

// SendCustomProbeResponse transmits a probe response from the rogue BSSID to
// the given station on the requested channel, appending extraIEs verbatim
// (raw id+length+body information elements). The frame always leaves on the
// radio's current channel: the DS Parameter Set can announce a different
// channel, which cfg80211 uses when caching the BSS.
func (ap *RogueAP) SendCustomProbeResponse(to net.HardwareAddr, ssid string, channel int, extraIEs []byte) error {
	if len(to) != 6 {
		return fmt.Errorf("invalid client MAC address")
	}
	if channel < 1 || channel > 255 {
		return fmt.Errorf("invalid channel %d", channel)
	}
	if len(ssid) > 32 {
		return fmt.Errorf("SSID is longer than 32 bytes")
	}
	if ap.tx == nil {
		return fmt.Errorf("rogue AP transport is unavailable")
	}
	err, raw := packets.NewDot11ProbeResponseWithRawIEs(
		ap.cfg.BSSID, to, ssid, channel, ap.rsnIEFor(ssid), ap.nextSeq(), extraIEs)
	return ap.sendBestEffort(err, raw)
}
