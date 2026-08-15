package rogue

import (
	"net"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// handleAction processes 802.11 action frames addressed to us.
func (ap *RogueAP) handleAction(pkt gopacket.Packet, dot11 *layers.Dot11) {
	body := dot11.Payload
	if len(body) < 2 {
		return
	}

	switch body[0] { // category
	case packets.Dot11ActionCatRadioMeasurement:
		if body[1] == 0 { // neighbor report request
			ap.handleNeighborReportRequest(dot11.Address2, body)
		}
	case packets.Dot11ActionCatPublic:
		if body[1] == packets.Dot11ActionGASInitialRequest && ap.cfg.Passpoint {
			ap.handleGASInitialRequest(dot11.Address2, body)
		}
		// GAS comeback requests (0x0C) are ignored on purpose: the full
		// answer always fits in the initial response (comeback delay 0)
	}
}

// handleNeighborReportRequest answers an 802.11k neighbor report request with
// a report listing only ourselves: we are always the best candidate to roam to.
func (ap *RogueAP) handleNeighborReportRequest(from net.HardwareAddr, body []byte) {
	if len(body) < 3 {
		return
	}
	dialogToken := body[2]
	ap.debug("neighbor report request from %s", from)
	report := packets.Dot11NeighborReport{BSSID: ap.cfg.BSSID, Channel: ap.cfg.Channel}
	if err := ap.send(packets.NewDot11NeighborReportResponse(from, ap.cfg.BSSID, dialogToken,
		[]packets.Dot11NeighborReport{report}, ap.nextSeq())); err != nil {
		ap.debug("could not send neighbor report response: %v", err)
	}
}
