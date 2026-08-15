package packets

import (
	"bytes"
	"encoding/binary"
	"net"

	"github.com/bettercap/bettercap/v2/network"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var (
	openFlags      = 1057
	wpaFlags       = 1041
	specManFlag    = 1 << 8
	durationID     = uint16(0x013a)
	capabilityInfo = uint16(0x0411)
	listenInterval = uint16(3)
	//1-24 Mbit
	fakeApRates   = []byte{0x82, 0x84, 0x8b, 0x96, 0x0c, 0x12, 0x18, 0x24}
	fakeApESRates = []byte{0x30, 0x48, 0x60, 0x6c}
	fakeApWpaRSN  = []byte{
		0x01, 0x00, // RSN Version 1
		0x00, 0x0f, 0xac, 0x02, // Group Cipher Suite : 00-0f-ac TKIP
		0x02, 0x00, // 2 Pairwise Cipher Suites (next two lines)
		0x00, 0x0f, 0xac, 0x04, // AES Cipher / CCMP
		0x00, 0x0f, 0xac, 0x02, // TKIP Cipher
		0x01, 0x00, // 1 Authentication Key Management Suite (line below)
		0x00, 0x0f, 0xac, 0x02, // Pre-Shared Key
		0x00, 0x00,
	}
	wpaSignatureBytes = []byte{0, 0x50, 0xf2, 1}

	assocRates        = []byte{0x82, 0x84, 0x8b, 0x96, 0x24, 0x30, 0x48, 0x6c}
	assocESRates      = []byte{0x0C, 0x12, 0x18, 0x60}
	assocRSNInfo      = []byte{0x01, 0x00, 0x00, 0x0F, 0xAC, 0x04, 0x01, 0x00, 0x00, 0x0F, 0xAC, 0x04, 0x01, 0x00, 0x00, 0x0F, 0xAC, 0x02, 0x8C, 0x00}
	assocCapabilities = []byte{0x2C, 0x01, 0x03, 0xFF, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
)

// HTCapabilitiesIE returns a basic HT capabilities information element
// payload, as advertised by real 802.11n access points.
func HTCapabilitiesIE() []byte {
	return assocCapabilities
}

type Dot11ApConfig struct {
	SSID               string
	BSSID              net.HardwareAddr
	Channel            int
	Encryption         bool
	SpectrumManagement bool
	// CustomRSN, when set with Encryption, is advertised verbatim instead of
	// the built-in RSN information element.
	CustomRSN []byte
	// TIM, when set, is advertised as the TIM information element content
	// (defaults to an empty one when nil).
	TIM []byte
}

func Dot11Info(id layers.Dot11InformationElementID, info []byte) *layers.Dot11InformationElement {
	return &layers.Dot11InformationElement{
		ID:     id,
		Length: uint8(len(info) & 0xff),
		Info:   info,
	}
}

func emptyRadioTap() *layers.RadioTap {
	return &layers.RadioTap{
		Present:        []layers.RadioTapPresent{0},
		RadioTapValues: []layers.RadioTapNamespace{{}},
	}
}

// noAckRadioTap is a radiotap header with the TX NOACK flag set (the hardware
// sends the frame once and does not wait for an acknowledgement) and the
// rate pinned to 6 Mbps (the driver default is 1 Mbps, which wastes airtime
// under beacon/probe load).
func noAckRadioTap() *layers.RadioTap {
	return &layers.RadioTap{
		Present:        []layers.RadioTapPresent{layers.RadioTapPresentTxFlags | layers.RadioTapPresentRate},
		RadioTapValues: []layers.RadioTapNamespace{{TxFlags: layers.RadioTapTxFlagsNoACK, Rate: layers.RadioTapRate(12)}},
	}
}

// dataRadioTap is a radiotap header for data frames: 24 Mbps (the driver
// default injection rate is 1 Mbps, unusable for real traffic) and TX NOACK
// (hardware retries of frames sent to a client that just fell asleep would
// hog the radio TX queue, blocking everything else).
func dataRadioTap() *layers.RadioTap {
	return &layers.RadioTap{
		Present:        []layers.RadioTapPresent{layers.RadioTapPresentTxFlags | layers.RadioTapPresentRate},
		RadioTapValues: []layers.RadioTapNamespace{{TxFlags: layers.RadioTapTxFlagsNoACK, Rate: layers.RadioTapRate(48)}},
	}
}

// dataAckRadioTap is like dataRadioTap but with hardware acknowledgements and
// retries, for rare control-path data frames (EAPOL handshake messages).
func dataAckRadioTap() *layers.RadioTap {
	return &layers.RadioTap{
		Present:        []layers.RadioTapPresent{layers.RadioTapPresentRate},
		RadioTapValues: []layers.RadioTapNamespace{{Rate: layers.RadioTapRate(48)}},
	}
}

func NewDot11Beacon(conf Dot11ApConfig, seq uint16, extendDot11Info ...*layers.Dot11InformationElement) (error, []byte) {
	flags := openFlags
	if conf.Encryption {
		flags = wpaFlags
	}
	if conf.SpectrumManagement {
		flags |= specManFlag
	}
	tim := conf.TIM
	if tim == nil {
		tim = []byte{0x00, 0x01, 0x00, 0x00}
	}
	stack := []gopacket.SerializableLayer{
		noAckRadioTap(),
		&layers.Dot11{
			Address1:       network.BroadcastHw,
			Address2:       conf.BSSID,
			Address3:       conf.BSSID,
			Type:           layers.Dot11TypeMgmtBeacon,
			SequenceNumber: seq,
		},
		&layers.Dot11MgmtBeacon{
			Flags:    uint16(flags),
			Interval: 100,
		},
		Dot11Info(layers.Dot11InformationElementIDSSID, []byte(conf.SSID)),
		Dot11Info(layers.Dot11InformationElementIDRates, fakeApRates),
		Dot11Info(layers.Dot11InformationElementIDDSSet, []byte{byte(conf.Channel & 0xff)}),
		// extended rates and TIM, mandatory for strict clients
		Dot11Info(layers.Dot11InformationElementIDESRates, fakeApESRates),
		Dot11Info(layers.Dot11InformationElementIDTIM, tim),
	}
	for _, v := range extendDot11Info {
		stack = append(stack, v)
	}
	if conf.Encryption {
		rsn := fakeApWpaRSN
		if len(conf.CustomRSN) >= 2 {
			rsn = conf.CustomRSN[2:]
		}
		stack = append(stack, &layers.Dot11InformationElement{
			ID:     layers.Dot11InformationElementIDRSNInfo,
			Length: uint8(len(rsn) & 0xff),
			Info:   rsn,
		})
	}

	return Serialize(stack...)
}

func NewDot11ProbeRequest(staMac net.HardwareAddr, seq uint16, ssid string, channel int) (error, []byte) {
	stack := []gopacket.SerializableLayer{
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       network.BroadcastHw,
			Address2:       staMac,
			Address3:       network.BroadcastHw,
			Type:           layers.Dot11TypeMgmtProbeReq,
			SequenceNumber: seq,
		},
		&layers.Dot11InformationElement{
			ID:     layers.Dot11InformationElementIDSSID,
			Length: uint8(len(ssid) & 0xff),
			Info:   []byte(ssid),
		},
		Dot11Info(layers.Dot11InformationElementIDRates, []byte{0x82, 0x84, 0x8b, 0x96}),
		Dot11Info(layers.Dot11InformationElementIDESRates, []byte{0x0c, 0x12, 0x18, 0x24, 0x30, 0x48, 0x60, 0x6c}),
		Dot11Info(layers.Dot11InformationElementIDDSSet, []byte{byte(channel & 0xff)}),
		Dot11Info(layers.Dot11InformationElementIDHTCapabilities, []byte{0x2d, 0x40, 0x1b, 0xff, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}),
		Dot11Info(layers.Dot11InformationElementIDExtCapability, []byte{0x00, 0x00, 0x08, 0x04, 0x00, 0x00, 0x00, 0x40}),
		Dot11Info(0xff /* HE Capabilities */, []byte{0x23, 0x01, 0x08, 0x08, 0x18, 0x00, 0x80, 0x20, 0x30, 0x02, 0x00, 0x0d, 0x00, 0x9f, 0x08, 0x00, 0x00, 0x00, 0xfd, 0xff, 0xfd, 0xff, 0x39, 0x1c, 0xc7, 0x71, 0x1c, 0x07}),
	}

	return Serialize(stack...)
}

func NewDot11Deauth(a1 net.HardwareAddr, a2 net.HardwareAddr, a3 net.HardwareAddr, seq uint16) (error, []byte) {
	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       a1,
			Address2:       a2,
			Address3:       a3,
			Type:           layers.Dot11TypeMgmtDeauthentication,
			SequenceNumber: seq,
		},
		&layers.Dot11MgmtDeauthentication{
			Reason: layers.Dot11ReasonClass2FromNonAuth,
		},
	)
}

// NewDot11DeauthReason is NewDot11Deauth with an explicit reason code (raw
// 802.11 wire value; gopacket's Dot11Reason names are shifted, do not use
// them). Reason 3 (sender is leaving) is the best choice to steal a client:
// wpa_supplicant treats 4/6/7 as recoverable and rejoins the same BSSID
// without scanning, while ESP32 treats disassociation reason 8 as voluntary
// and stops auto-reconnecting.
func NewDot11DeauthReason(a1 net.HardwareAddr, a2 net.HardwareAddr, a3 net.HardwareAddr, seq uint16, reason uint16) (error, []byte) {
	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       a1,
			Address2:       a2,
			Address3:       a3,
			Type:           layers.Dot11TypeMgmtDeauthentication,
			SequenceNumber: seq,
		},
		&layers.Dot11MgmtDeauthentication{
			Reason: layers.Dot11Reason(reason),
		},
	)
}

// NewDot11CSAAction builds a Channel Switch Announcement spectrum-management
// action frame, spoofed as sent by the given AP: real APs send it alongside
// CSA beacons, and clients that ignore CSA information elements in beacons
// (common on Android when the AP never advertised spectrum management) often
// still honor the action frame.
func NewDot11CSAAction(client net.HardwareAddr, apBSSID net.HardwareAddr, channel int, seq uint16) (error, []byte) {
	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       client,
			Address2:       apBSSID,
			Address3:       apBSSID,
			Type:           layers.Dot11TypeMgmtAction,
			SequenceNumber: seq,
		},
		gopacket.Payload([]byte{
			0, // category: spectrum management
			4, // action: channel switch announcement
			byte(layers.Dot11InformationElementIDSwitchChannelAnnounce), 3, 0, byte(channel), 1,
		}),
	)
}

func NewDot11Auth(sta net.HardwareAddr, apBSSID net.HardwareAddr, seq uint16) (error, []byte) {
	return Serialize(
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
			Algorithm: layers.Dot11AlgorithmOpen,
			Sequence:  1,
			Status:    layers.Dot11StatusSuccess,
		},
	)
}

func NewDot11AssociationRequest(sta net.HardwareAddr, apBSSID net.HardwareAddr, apESSID string, seq uint16) (error, []byte) {
	return Serialize(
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
		Dot11Info(layers.Dot11InformationElementIDRSNInfo, assocRSNInfo),
		Dot11Info(layers.Dot11InformationElementIDHTCapabilities, assocCapabilities),
		&layers.Dot11InformationElement{
			ID:     layers.Dot11InformationElementIDVendor,
			Length: 7,
			OUI:    []byte{0, 0x50, 0xf2, 0x02},
			Info:   []byte{0, 0x01, 0},
		},
	)
}

// 802.11 action frame categories used by the rogue tooling.
const (
	Dot11ActionCatPublic           = 4
	Dot11ActionCatRadioMeasurement = 5
	Dot11ActionCatWNM              = 10
)

// 802.11v BSS Transition Management request mode bits.
const (
	BTMModePreferredCandidateList    = 0x01
	BTMModeAbridged                  = 0x02
	BTMModeDisassociationImminent    = 0x04
	BTMModeBSSTerminationIncluded    = 0x08
	BTMModeESSDisassociationImminent = 0x10
)

// Dot11NeighborReport is one candidate of a neighbor report element (802.11k)
// or of a BTM request candidate list (802.11v).
type Dot11NeighborReport struct {
	BSSID net.HardwareAddr
	// BSSID information field: reachability/capability flags, 0 is accepted.
	BSSIDInfo uint32
	Channel   int
	// Preference, when set, is encoded as the preference subelement (0 = never
	// transition here, 255 = most preferred).
	Preference *uint8
}

// dot11OpClass maps a channel to its global operating class for neighbor
// report elements.
func dot11OpClass(channel int) byte {
	switch {
	case channel <= 13:
		return 81
	case channel == 14:
		return 82
	case channel <= 48:
		return 115
	case channel <= 64:
		return 118
	case channel <= 140:
		return 121
	default:
		return 125
	}
}

// dot11PhyType maps a channel to its PHY type for neighbor report elements.
func dot11PhyType(channel int) byte {
	if channel <= 14 {
		return 6 // ERP (802.11g)
	}
	return 4 // OFDM (802.11a)
}

// encode serializes the report as a neighbor report information element
// (element id 52 included).
func (r Dot11NeighborReport) encode() []byte {
	body := make([]byte, 0, 16)
	body = append(body, r.BSSID...)
	var info [4]byte
	binary.LittleEndian.PutUint32(info[:], r.BSSIDInfo)
	body = append(body, info[:]...)
	body = append(body, dot11OpClass(r.Channel), byte(r.Channel), dot11PhyType(r.Channel))
	if r.Preference != nil {
		body = append(body, 3, 1, *r.Preference)
	}
	return append([]byte{52, byte(len(body))}, body...)
}

// NewDot11BTMRequest builds an 802.11v BSS Transition Management Request
// action frame, spoofed as sent by the given AP to the given client. Clients
// accept unsolicited requests when the source is their current BSSID
// (wpa_supplicant wnm_sta.c), so this steers them to a candidate list of our
// choosing: with the abridged bit set, every BSS not listed is excluded from
// roam selection.
func NewDot11BTMRequest(client net.HardwareAddr, apBSSID net.HardwareAddr, dialogToken byte, mode byte, disassocTimer uint16, validity byte, candidates []Dot11NeighborReport, seq uint16) (error, []byte) {
	body := []byte{
		Dot11ActionCatWNM,
		7, // action: BSS Transition Management Request
		dialogToken,
		mode,
		byte(disassocTimer & 0xff), byte(disassocTimer >> 8),
		validity,
	}
	for _, candidate := range candidates {
		body = append(body, candidate.encode()...)
	}

	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       client,
			Address2:       apBSSID,
			Address3:       apBSSID,
			Type:           layers.Dot11TypeMgmtAction,
			SequenceNumber: seq,
		},
		gopacket.Payload(body),
	)
}

// NewDot11NeighborReportResponse builds an 802.11k neighbor report response
// action frame listing the given reports.
func NewDot11NeighborReportResponse(client net.HardwareAddr, bssid net.HardwareAddr, dialogToken byte, reports []Dot11NeighborReport, seq uint16) (error, []byte) {
	body := []byte{
		Dot11ActionCatRadioMeasurement,
		1, // action: neighbor report response
		dialogToken,
	}
	for _, report := range reports {
		body = append(body, report.encode()...)
	}

	return Serialize(
		emptyRadioTap(),
		&layers.Dot11{
			Address1:       client,
			Address2:       bssid,
			Address3:       bssid,
			Type:           layers.Dot11TypeMgmtAction,
			SequenceNumber: seq,
		},
		gopacket.Payload(body),
	)
}

func Dot11Parse(packet gopacket.Packet) (ok bool, radiotap *layers.RadioTap, dot11 *layers.Dot11) {
	ok = false
	radiotap = nil
	dot11 = nil

	radiotapLayer := packet.Layer(layers.LayerTypeRadioTap)
	if radiotapLayer == nil {
		return
	}
	radiotap, ok = radiotapLayer.(*layers.RadioTap)
	if !ok || radiotap == nil {
		return
	}

	dot11Layer := packet.Layer(layers.LayerTypeDot11)
	if dot11Layer == nil {
		ok = false
		return
	}

	dot11, ok = dot11Layer.(*layers.Dot11)
	return
}

func Dot11ParseIDSSID(packet gopacket.Packet) (bool, string) {
	for _, layer := range packet.Layers() {
		if layer.LayerType() == layers.LayerTypeDot11InformationElement {
			dot11info, ok := layer.(*layers.Dot11InformationElement)
			if ok && dot11info.ID == layers.Dot11InformationElementIDSSID {
				if len(dot11info.Info) == 0 {
					return true, "<hidden>"
				}
				return true, string(dot11info.Info)
			}
		}
	}

	return false, ""
}

func Dot11ParseEncryption(packet gopacket.Packet, dot11 *layers.Dot11) (bool, string, string, string) {
	var i uint16
	enc := ""
	cipher := ""
	auth := ""
	found := false

	if dot11.Flags.WEP() {
		found = true
		enc = "WEP"
	} else {
		// beacons and probe responses carry the privacy flag in the
		// capability information field, not in the frame control
		capability := uint16(0)
		if beacon, ok := packet.Layer(layers.LayerTypeDot11MgmtBeacon).(*layers.Dot11MgmtBeacon); ok {
			capability = beacon.Flags
		} else if resp, ok := packet.Layer(layers.LayerTypeDot11MgmtProbeResp).(*layers.Dot11MgmtProbeResp); ok {
			capability = resp.Flags
		}
		if capability&0x0010 != 0 { // privacy bit
			found = true
			enc = "WEP"
		}
	}

	for _, layer := range packet.Layers() {
		if layer.LayerType() == layers.LayerTypeDot11InformationElement {
			info, ok := layer.(*layers.Dot11InformationElement)
			if ok {
				found = true
				if info.ID == layers.Dot11InformationElementIDRSNInfo {
					enc = "WPA2"
					rsn, err := Dot11InformationElementRSNInfoDecode(info.Info)
					if err == nil {
						for i = 0; i < rsn.Pairwise.Count; i++ {
							cipher = rsn.Pairwise.Suites[i].Type.String()
						}
						for i = 0; i < rsn.AuthKey.Count; i++ {
							// https://balramdot11b.com/2020/11/08/wpa3-deep-dive/
							if rsn.AuthKey.Suites[i].Type == 8 {
								auth = "SAE"
								enc = "WPA3"
							} else {
								auth = rsn.AuthKey.Suites[i].Type.String()
							}
						}
					}
				} else if enc == "" && info.ID == layers.Dot11InformationElementIDVendor && info.Length >= 8 && bytes.Equal(info.OUI, wpaSignatureBytes) && bytes.HasPrefix(info.Info, []byte{1, 0}) {
					enc = "WPA"
					vendor, err := Dot11InformationElementVendorInfoDecode(info.Info)
					if err == nil {
						for i = 0; i < vendor.Unicast.Count; i++ {
							cipher = vendor.Unicast.Suites[i].Type.String()
						}
						for i = 0; i < vendor.AuthKey.Count; i++ {
							auth = vendor.AuthKey.Suites[i].Type.String()
						}
					}
				}
			}
		}
	}

	if found && enc == "" {
		enc = "OPEN"
	}

	return found, enc, cipher, auth

}

func Dot11IsDataFor(dot11 *layers.Dot11, station net.HardwareAddr) bool {
	// only check data packets of connected stations
	if dot11.Type.MainType() != layers.Dot11TypeData {
		return false
	}
	// packet going to this specific BSSID?
	return bytes.Equal(dot11.Address1, station)
}

func Dot11ParseDSSet(packet gopacket.Packet) (bool, int) {
	channel := 0
	found := false
	for _, layer := range packet.Layers() {
		info, ok := layer.(*layers.Dot11InformationElement)
		if ok {
			if info.ID == layers.Dot11InformationElementIDDSSet {
				channel, _ = Dot11InformationElementIDDSSetDecode(info.Info)
				found = true
				break
			}
		}
	}

	return found, channel
}

func Dot11ParseEAPOL(packet gopacket.Packet, dot11 *layers.Dot11) (ok bool, key *layers.EAPOLKey, apMac net.HardwareAddr, staMac net.HardwareAddr) {
	ok = false
	// ref. https://wlan1nde.wordpress.com/2014/10/27/4-way-handshake/
	if keyLayer := packet.Layer(layers.LayerTypeEAPOLKey); keyLayer != nil {
		if key = keyLayer.(*layers.EAPOLKey); key.KeyType == layers.EAPOLKeyTypePairwise {
			ok = true
			if dot11.Flags.FromDS() {
				staMac = dot11.Address1
				apMac = dot11.Address2
			} else if dot11.Flags.ToDS() {
				staMac = dot11.Address2
				apMac = dot11.Address1
			}
		}
	}
	return
}
