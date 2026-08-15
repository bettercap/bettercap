package rogue

import (
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// PHY capability cloning: scan-selection on modern clients is scored on
// estimated throughput/PHY generation (Android ThroughputScorer, Apple's
// auto-join ranking), and a bare 802.11g beacon loses that tie-break against
// the real AP. Cloning the real AP's PHY information elements (or
// synthesizing conservative ones) makes the twin score like the original.

// ieBytesToElements converts raw information elements (id+len+body each) to
// gopacket layers for frame builders.
func ieBytesToElements(raw []byte) []*layers.Dot11InformationElement {
	var out []*layers.Dot11InformationElement
	for i := 0; i+2 <= len(raw); {
		l := int(raw[i+1])
		if i+2+l > len(raw) {
			break
		}
		body := raw[i+2 : i+2+l]
		out = append(out, &layers.Dot11InformationElement{
			ID:     layers.Dot11InformationElementID(raw[i]),
			Length: uint8(l),
			Info:   body,
		})
		i += 2 + l
	}
	return out
}

// LearnBeaconIEs stores a sanitized copy of a real AP's PHY-related
// information elements, to make our impersonation score and behave like the
// original network in client selection.
func (ap *RogueAP) LearnBeaconIEs(ssid string, pkt gopacket.Packet) {
	if ssid == "" || ssid == ap.cfg.SSID || ssid == "<hidden>" {
		return
	}

	var out []byte
	for _, layer := range pkt.Layers() {
		ie, ok := layer.(*layers.Dot11InformationElement)
		if !ok {
			continue
		}
		raw := ie.LayerContents() // id+len+body
		if len(raw) < 2 || int(raw[1]) != len(raw)-2 {
			continue
		}
		switch ie.ID {
		case layers.Dot11InformationElementIDHTCapabilities:
			out = append(out, raw...)
		case 61: // HT Operation: body byte 0 is the primary channel, rewrite it
			if len(raw) >= 3 {
				cp := append([]byte(nil), raw...)
				cp[2] = byte(ap.cfg.Channel)
				out = append(out, cp...)
			}
		case 191, 192: // VHT capabilities / operation
			// VHT is 5 GHz only: cloning it onto a 2.4 GHz beacon is nonsense
			if ap.cfg.Channel > 14 {
				out = append(out, raw...)
			}
		case 46: // QBSS Load
			// advertise an empty AP: roam-candidate scoring reads utilization
			out = append(out, raw[0], 5, 0, 0, 0, 0, 0)
		case layers.Dot11InformationElementIDExtCapability:
			// mask off interworking (bit 31): Passpoint IEs are added by the
			// passpoint path when configured
			if body := raw[2:]; len(body) >= 4 {
				cp := append([]byte(nil), body...)
				cp[3] &^= 0x80
				out = append(out, raw[0], byte(len(cp)))
				out = append(out, cp...)
			} else {
				out = append(out, raw...)
			}
		case 0xff: // extension elements: HE capabilities (35) / HE operation (36)
			if len(raw) >= 3 && (raw[2] == 35 || raw[2] == 36) {
				out = append(out, raw...)
			}
		}
	}

	if len(out) == 0 {
		return
	}
	ap.mu.Lock()
	ap.phyIE[ssid] = out
	ap.mu.Unlock()
}

// extraIEsFor returns the PHY information elements to advertise for the given
// SSID: the sanitized clone of the real AP's, or conservative synthesized
// ones when the real network was never seen.
func (ap *RogueAP) extraIEsFor(ssid string) []*layers.Dot11InformationElement {
	if !ap.cfg.ModernPhy {
		return nil
	}
	ap.mu.RLock()
	blob := ap.phyIE[ssid]
	ap.mu.RUnlock()
	if blob == nil {
		// conservative 802.11n single-stream persona + an empty QBSS (46)
		blob = append([]byte{45, 26}, packets.HTCapabilitiesIE()...)
		blob = append(blob, 46, 5, 0, 0, 0, 0, 0)
	}
	return ieBytesToElements(blob)
}
