package packets

import (
	"bytes"
	"net"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// Dot11AlgorithmSAE is the authentication algorithm used by WPA3
// (Simultaneous Authentication of Equals). gopacket does not define it.
const Dot11AlgorithmSAE = layers.Dot11Algorithm(3)

// dot11IEChallengeText is the information element ID carrying the
// challenge text in WEP shared-key authentication frames.
const dot11IEChallengeText = layers.Dot11InformationElementID(16)

// NewDot11Authentication creates an authentication frame with an arbitrary
// algorithm and transaction sequence number. body, if not empty, is appended
// verbatim after the fixed authentication header (used for SAE commit/confirm
// payloads and for the WEP shared-key challenge response).
func NewDot11Authentication(sta net.HardwareAddr, apBSSID net.HardwareAddr, algo layers.Dot11Algorithm, transaction uint16, body []byte, seq uint16) (error, []byte) {
	stack := []gopacket.SerializableLayer{
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       apBSSID,
			Address2:       sta,
			Address3:       apBSSID,
			Type:           layers.Dot11TypeMgmtAuthentication,
			SequenceNumber: seq,
			FragmentNumber: 0,
			DurationID:     durationID,
		},
		&layers.Dot11MgmtAuthentication{
			Algorithm: algo,
			Sequence:  transaction,
			Status:    layers.Dot11StatusSuccess,
		},
	}
	if len(body) > 0 {
		stack = append(stack, gopacket.Payload(body))
	}
	return Serialize(stack...)
}

// NewDot11WEPAuthentication creates a WEP encrypted authentication frame
// (transaction 3 of the shared-key authentication handshake). wepBody is the
// full WEP payload: 4 bytes of IV/keyid followed by the encrypted data.
func NewDot11WEPAuthentication(sta net.HardwareAddr, apBSSID net.HardwareAddr, wepBody []byte, seq uint16) (error, []byte) {
	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       apBSSID,
			Address2:       sta,
			Address3:       apBSSID,
			Type:           layers.Dot11TypeMgmtAuthentication,
			Flags:          layers.Dot11FlagsWEP,
			SequenceNumber: seq,
			FragmentNumber: 0,
			DurationID:     durationID,
		},
		gopacket.Payload(wepBody),
	)
}

// NewDot11AssociationRequestEx is like NewDot11AssociationRequest but takes the
// security information element (RSN or WPA vendor IE) to advertise as raw
// serialized bytes, as captured from the AP beacon or probe response. Pass nil
// for open or WEP networks.
func NewDot11AssociationRequestEx(sta net.HardwareAddr, apBSSID net.HardwareAddr, apESSID string, seq uint16, securityIE []byte) (error, []byte) {
	stack := []gopacket.SerializableLayer{
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       apBSSID,
			Address2:       sta,
			Address3:       apBSSID,
			Type:           layers.Dot11TypeMgmtAssociationReq,
			SequenceNumber: seq,
			FragmentNumber: 0,
			DurationID:     durationID,
		},
		// as seen on wireshark ...
		&layers.Dot11MgmtAssociationReq{
			CapabilityInfo: capabilityInfo,
			ListenInterval: listenInterval,
		},
		Dot11Info(layers.Dot11InformationElementIDSSID, []byte(apESSID)),
		Dot11Info(layers.Dot11InformationElementIDRates, assocRates),
		Dot11Info(layers.Dot11InformationElementIDESRates, assocESRates),
	}
	if len(securityIE) > 0 {
		stack = append(stack, gopacket.Payload(securityIE))
	}
	stack = append(stack,
		Dot11Info(layers.Dot11InformationElementIDHTCapabilities, assocCapabilities),
		&layers.Dot11InformationElement{
			// WMM vendor IE, as seen on wireshark for real clients
			ID:     layers.Dot11InformationElementIDVendor,
			Length: 7,
			OUI:    []byte{0, 0x50, 0xf2, 0x02},
			Info:   []byte{0, 0x01, 0},
		},
	)
	return Serialize(stack...)
}

// NewDot11EAPOLFrame wraps an EAPOL PDU into an 802.11 QoS data frame (ToDS)
// with an LLC/SNAP header, as sent by a client during the 4-way handshake.
// The QoS control field (TID 0) and the LLC/SNAP header are assembled by hand
// because gopacket does not serialize them for data frames.
func NewDot11EAPOLFrame(sta net.HardwareAddr, apBSSID net.HardwareAddr, seq uint16, eapol []byte) (error, []byte) {
	payload := append([]byte{
		0x00, 0x00, // QoS control: TID 0
		0xaa, 0xaa, 0x03, // LLC SNAP
		0x00, 0x00, 0x00, // OUI
		0x88, 0x8e, // EAPOL
	}, eapol...)

	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       apBSSID,
			Address2:       sta,
			Address3:       apBSSID,
			Type:           layers.Dot11TypeDataQOSData,
			Flags:          layers.Dot11FlagsToDS,
			SequenceNumber: seq,
			FragmentNumber: 0,
			DurationID:     durationID,
		},
		gopacket.Payload(payload),
	)
}

// Dot11AuthFrame holds the parsed contents of an authentication frame.
type Dot11AuthFrame struct {
	Algorithm   layers.Dot11Algorithm
	Transaction uint16
	Status      layers.Dot11Status
	// Challenge is the contents of the challenge text IE, if present
	// (transaction 2 of the WEP shared-key authentication).
	Challenge []byte
	// Body is the raw frame body after the fixed authentication header,
	// used to parse SAE commit/confirm payloads.
	Body []byte
}

// Dot11ParseAuthFrame parses an authentication frame addressed to staMac from
// apMac. Returns ok=false if the packet is not a matching authentication frame.
func Dot11ParseAuthFrame(packet gopacket.Packet, dot11 *layers.Dot11, apMac, staMac net.HardwareAddr) (bool, *Dot11AuthFrame) {
	if dot11.Type != layers.Dot11TypeMgmtAuthentication {
		return false, nil
	}
	if !bytes.Equal(dot11.Address1, staMac) || !bytes.Equal(dot11.Address2, apMac) {
		return false, nil
	}

	authLayer := packet.Layer(layers.LayerTypeDot11MgmtAuthentication)
	if authLayer == nil {
		return false, nil
	}
	auth, ok := authLayer.(*layers.Dot11MgmtAuthentication)
	if !ok {
		return false, nil
	}

	frame := &Dot11AuthFrame{
		Algorithm:   auth.Algorithm,
		Transaction: auth.Sequence,
		Status:      auth.Status,
		Body:        auth.Payload,
	}

	for _, layer := range packet.Layers() {
		if layer.LayerType() != layers.LayerTypeDot11InformationElement {
			continue
		}
		if info, ok := layer.(*layers.Dot11InformationElement); ok && info.ID == dot11IEChallengeText {
			frame.Challenge = info.Info
			break
		}
	}

	return true, frame
}

// Dot11ParseAssocResp parses an association response addressed to staMac from
// apMac, returning its status code and association ID.
func Dot11ParseAssocResp(packet gopacket.Packet, dot11 *layers.Dot11, apMac, staMac net.HardwareAddr) (ok bool, status layers.Dot11Status, aid uint16) {
	if dot11.Type != layers.Dot11TypeMgmtAssociationResp {
		return false, 0, 0
	}
	if !bytes.Equal(dot11.Address1, staMac) || !bytes.Equal(dot11.Address2, apMac) {
		return false, 0, 0
	}

	respLayer := packet.Layer(layers.LayerTypeDot11MgmtAssociationResp)
	if respLayer == nil {
		return false, 0, 0
	}
	resp, ok := respLayer.(*layers.Dot11MgmtAssociationResp)
	if !ok {
		return false, 0, 0
	}

	return true, resp.Status, resp.AID
}
