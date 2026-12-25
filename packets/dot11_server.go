package packets

import (
	"encoding/binary"
	"net"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// Server-side 802.11 frame constructors, used by the rogue access point
// implementation (wifi.rogue).

// tsf returns a plausible TSF timestamp (microseconds since an arbitrary
// epoch) for beacon and probe response frames.
func tsf() uint64 {
	return uint64(time.Since(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)).Microseconds())
}

// NewDot11ProbeResponse creates a probe response frame answering a probe
// request from the station at dst, advertising ssid on the given channel.
// rsnIE is the raw RSN information element to include for WPA2 networks, nil
// for open ones; extraIEs are appended verbatim (e.g. the OWE transition
// element).
func NewDot11ProbeResponse(bssid, dst net.HardwareAddr, ssid string, channel int, rsnIE []byte, seq uint16, extraIEs ...*layers.Dot11InformationElement) (error, []byte) {
	flags := uint64(openFlags)
	if rsnIE != nil {
		flags = uint64(wpaFlags)
	}
	stack := []gopacket.SerializableLayer{
		noAckRadioTap(),
		&layers.Dot11{
			Address1:       dst,
			Address2:       bssid,
			Address3:       bssid,
			Type:           layers.Dot11TypeMgmtProbeResp,
			SequenceNumber: seq,
			DurationID:     durationID,
		},
		&layers.Dot11MgmtProbeResp{
			Timestamp: tsf(),
			Interval:  100,
			Flags:     uint16(flags),
		},
		Dot11Info(layers.Dot11InformationElementIDSSID, []byte(ssid)),
		Dot11Info(layers.Dot11InformationElementIDRates, fakeApRates),
		Dot11Info(layers.Dot11InformationElementIDDSSet, []byte{byte(channel & 0xff)}),
		Dot11Info(layers.Dot11InformationElementIDESRates, fakeApESRates),
		// WMM vendor IE, as seen on wireshark for real APs
		&layers.Dot11InformationElement{
			ID:     layers.Dot11InformationElementIDVendor,
			Length: 7,
			OUI:    []byte{0, 0x50, 0xf2, 0x02},
			Info:   []byte{0, 0x01, 0},
		},
	}
	if rsnIE != nil {
		stack = append(stack, gopacket.Payload(rsnIE))
	}
	for _, ie := range extraIEs {
		stack = append(stack, ie)
	}
	return Serialize(stack...)
}

// NewDot11ProbeResponseWithRawIEs creates a probe response like
// NewDot11ProbeResponse and appends raw encoded information elements
// (id+length+body) verbatim, without decoding or validating them. It is meant
// for protocol research and parser tests that need arbitrary IEs.
func NewDot11ProbeResponseWithRawIEs(bssid, dst net.HardwareAddr, ssid string, channel int, rsnIE []byte, seq uint16, extraIEs []byte) (error, []byte) {
	err, raw := NewDot11ProbeResponse(bssid, dst, ssid, channel, rsnIE, seq)
	if err != nil {
		return err, nil
	}
	if len(extraIEs) > 0 {
		raw = append(raw, extraIEs...)
	}
	return nil, raw
}

// NewDot11AuthResponse creates an open-system authentication response
// (transaction 2) with the given status.
func NewDot11AuthResponse(bssid, dst net.HardwareAddr, status layers.Dot11Status, seq uint16) (error, []byte) {
	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       dst,
			Address2:       bssid,
			Address3:       bssid,
			Type:           layers.Dot11TypeMgmtAuthentication,
			SequenceNumber: seq,
			DurationID:     durationID,
		},
		&layers.Dot11MgmtAuthentication{
			Algorithm: layers.Dot11AlgorithmOpen,
			Sequence:  2,
			Status:    status,
		},
	)
}

// NewDot11AssociationResponse creates a successful association response
// assigning the given association ID.
func NewDot11AssociationResponse(bssid, dst net.HardwareAddr, aid uint16, encrypted bool, seq uint16) (error, []byte) {
	return NewDot11AssociationResponseExt(bssid, dst, aid, encrypted, nil, seq)
}

// NewDot11ReassociationResponseExt is NewDot11AssociationResponseExt for a
// reassociation request: the response subtype must match (0x03) or picky
// clients (iOS) discard it.
func NewDot11ReassociationResponseExt(bssid, dst net.HardwareAddr, aid uint16, encrypted bool, extra []byte, seq uint16) (error, []byte) {
	caps := uint16(openFlags)
	if encrypted {
		caps |= 0x0010 // privacy bit
	}
	// gopacket's Dot11MgmtReassociationResp has no serializer: emit the
	// fixed body (capability, status, aid) as a raw payload
	body := make([]byte, 6)
	binary.LittleEndian.PutUint16(body[0:2], caps)
	binary.LittleEndian.PutUint16(body[2:4], uint16(layers.Dot11StatusSuccess))
	binary.LittleEndian.PutUint16(body[4:6], aid)
	stack := []gopacket.SerializableLayer{
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       dst,
			Address2:       bssid,
			Address3:       bssid,
			Type:           layers.Dot11TypeMgmtReassociationResp,
			SequenceNumber: seq,
			DurationID:     durationID,
		},
		gopacket.Payload(body),
		Dot11Info(layers.Dot11InformationElementIDRates, assocRates),
		Dot11Info(layers.Dot11InformationElementIDESRates, assocESRates),
	}
	if len(extra) > 0 {
		stack = append(stack, gopacket.Payload(extra))
	}
	return Serialize(stack...)
}

// NewDot11AssociationResponseExt is NewDot11AssociationResponse with extra
// raw information element bytes appended (e.g. the OWE DH parameter element).
func NewDot11AssociationResponseExt(bssid, dst net.HardwareAddr, aid uint16, encrypted bool, extra []byte, seq uint16) (error, []byte) {
	// match the beacon capabilities: the privacy bit is only set on
	// encrypted networks, some clients refuse the association otherwise
	caps := uint16(openFlags)
	if encrypted {
		caps |= 0x0010 // privacy bit
	}
	stack := []gopacket.SerializableLayer{
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       dst,
			Address2:       bssid,
			Address3:       bssid,
			Type:           layers.Dot11TypeMgmtAssociationResp,
			SequenceNumber: seq,
			DurationID:     durationID,
		},
		&layers.Dot11MgmtAssociationResp{
			CapabilityInfo: caps,
			Status:         layers.Dot11StatusSuccess,
			AID:            aid,
		},
		Dot11Info(layers.Dot11InformationElementIDRates, assocRates),
		Dot11Info(layers.Dot11InformationElementIDESRates, assocESRates),
	}
	if len(extra) > 0 {
		stack = append(stack, gopacket.Payload(extra))
	}
	return Serialize(stack...)
}

// NewDot11DataFromDSRaw wraps a raw payload (already LLC/SNAP prefixed or
// encrypted) into an 802.11 data frame sent from the AP (FromDS), optionally
// setting the protected flag.
func NewDot11DataFromDSRaw(client, bssid, src net.HardwareAddr, protected bool, payload []byte, seq uint16) (error, []byte) {
	flags := layers.Dot11FlagsFromDS
	if protected {
		flags |= layers.Dot11FlagsWEP
	}
	return Serialize(
		dataRadioTap(),
		&layers.Dot11{
			Address1:       client,
			Address2:       bssid,
			Address3:       src,
			Type:           layers.Dot11TypeData,
			Flags:          flags,
			SequenceNumber: seq,
			DurationID:     durationID,
		},
		gopacket.Payload(payload),
	)
}

// NewDot11DataFromDS wraps an ethernet payload into an 802.11 data frame sent
// from the AP to a client station (FromDS). The LLC/SNAP header is assembled
// by hand because gopacket does not serialize it for data frames.
func NewDot11DataFromDS(client, bssid, src net.HardwareAddr, etherType uint16, payload []byte, seq uint16) (error, []byte) {
	body := append([]byte{
		0xaa, 0xaa, 0x03, // LLC SNAP
		0x00, 0x00, 0x00, // OUI
		byte(etherType >> 8), byte(etherType & 0xff),
	}, payload...)

	return NewDot11DataFromDSRaw(client, bssid, src, false, body, seq)
}

// NewDot11EAPOLData wraps a raw EAPOL PDU into a FromDS QoS data frame, the
// envelope used for the 4-way handshake messages.
func NewDot11EAPOLData(bssid, client net.HardwareAddr, eapol []byte, seq uint16) (error, []byte) {
	// FromDS QoS data frame: radiotap + dot11 + qos ctrl + llc/snap + eapol
	payload := append([]byte{
		0x00, 0x00, // QoS control: TID 0
		0xaa, 0xaa, 0x03, // LLC SNAP
		0x00, 0x00, 0x00, // OUI
		0x88, 0x8e, // EAPOL
	}, eapol...)

	return Serialize(
		dataAckRadioTap(),
		&layers.Dot11{
			Address1:       client,
			Address2:       bssid,
			Address3:       bssid,
			Type:           layers.Dot11TypeDataQOSData,
			Flags:          layers.Dot11FlagsFromDS,
			SequenceNumber: seq,
			DurationID:     durationID,
		},
		gopacket.Payload(payload),
	)
}

// NewDot11EAPOLM1 builds message 1 of the 4-way handshake (ANonce from the
// AP) as a FromDS QoS data frame.
func NewDot11EAPOLM1(bssid, client net.HardwareAddr, anonce []byte, replay uint64, seq uint16) (error, []byte) {
	key := &layers.EAPOLKey{
		KeyDescriptorType:    layers.EAPOLKeyDescriptorTypeDot11,
		KeyDescriptorVersion: layers.EAPOLKeyDescriptorVersionAESHMACSHA1,
		KeyType:              layers.EAPOLKeyTypePairwise,
		KeyACK:               true,
		KeyLength:            16,
		ReplayCounter:        replay,
		Nonce:                anonce,
		IV:                   make([]byte, 16),
		MIC:                  make([]byte, 16),
	}

	eap := &layers.EAPOL{
		Version: 2,
		Type:    layers.EAPOLTypeKey,
		Length:  uint16(95),
	}

	buf := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(buf, gopacket.SerializeOptions{}, eap, key); err != nil {
		return err, nil
	}

	return NewDot11EAPOLData(bssid, client, buf.Bytes(), seq)
}

// NewDot11SAEAuth builds an SAE authentication frame (algorithm 3) from the
// AP with the given transaction sequence (1 = commit, 2 = confirm), status
// and SAE payload.
func NewDot11SAEAuth(bssid, client net.HardwareAddr, transaction uint16, status layers.Dot11Status, body []byte, seq uint16) (error, []byte) {
	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       client,
			Address2:       bssid,
			Address3:       bssid,
			Type:           layers.Dot11TypeMgmtAuthentication,
			SequenceNumber: seq,
			DurationID:     durationID,
		},
		&layers.Dot11MgmtAuthentication{
			Algorithm: Dot11AlgorithmSAE,
			Sequence:  transaction,
			Status:    status,
		},
		gopacket.Payload(body),
	)
}

// NewDot11EAPOLM1Ver is NewDot11EAPOLM1 with an explicit key descriptor
// version (2 = HMAC-SHA1 for WPA2/CCMP, 3 = AES-128-CMAC for SAE/OWE/802.11w).
func NewDot11EAPOLM1Ver(bssid, client net.HardwareAddr, anonce []byte, replay uint64, version layers.EAPOLKeyDescriptorVersion, seq uint16) (error, []byte) {
	key := &layers.EAPOLKey{
		KeyDescriptorType:    layers.EAPOLKeyDescriptorTypeDot11,
		KeyDescriptorVersion: version,
		KeyType:              layers.EAPOLKeyTypePairwise,
		KeyACK:               true,
		KeyLength:            16,
		ReplayCounter:        replay,
		Nonce:                anonce,
		IV:                   make([]byte, 16),
		MIC:                  make([]byte, 16),
	}

	eap := &layers.EAPOL{
		Version: 2,
		Type:    layers.EAPOLTypeKey,
		Length:  uint16(95),
	}

	buf := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(buf, gopacket.SerializeOptions{}, eap, key); err != nil {
		return err, nil
	}

	return NewDot11EAPOLData(bssid, client, buf.Bytes(), seq)
}
