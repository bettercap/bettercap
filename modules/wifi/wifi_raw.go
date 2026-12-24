package wifi

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// minMPDULength is the shortest buffer that can hold an 802.11 frame control,
// duration and the three default addresses.
const minMPDULength = 10

// rawFilterMaxLength bounds the hexadecimal pattern a reader can wait for.
const rawFilterMaxLength = 64

// wifi.radio.read waits this long for a frame unless given a timeout, and
// never longer than rawReadMaxTimeout.
const (
	rawReadDefaultTimeout = 5 * time.Second
	rawReadMaxTimeout     = 10 * time.Minute
)

// errNoCapture is returned by the raw frame commands when the module has no
// open capture: both reading and writing go through the capture handle that
// wifi.recon owns.
var errNoCapture = errors.New("this command requires wifi.recon on")

// rawFrameRequest is one pending wifi.radio.read: the frames it is interested
// in (every frame when filter is nil) and where to deliver the first match.
type rawFrameRequest struct {
	filter []byte
	result chan usr.Frame
}

// rawFrameTap hands frames from the capture loop to waiting readers. It never
// holds up capture and never keeps frames: a reader registers, and the capture
// loop offers frames only while at least one reader is registered.
type rawFrameTap struct {
	mu       sync.Mutex
	requests []*rawFrameRequest
}

func (t *rawFrameTap) waiting() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.requests) > 0
}

func (t *rawFrameTap) offer(frame usr.Frame) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i, request := range t.requests {
		if !request.matches(frame.MPDU) {
			continue
		}
		// The reader owns this slot: deliver without blocking and retire the
		// request, whatever the reader is doing.
		select {
		case request.result <- frame:
		default:
		}
		t.requests = append(t.requests[:i], t.requests[i+1:]...)
		return
	}
}

func (r *rawFrameRequest) matches(mpdu []byte) bool {
	return r.filter == nil || bytes.Contains(mpdu, r.filter)
}

// next waits for a frame matching filter (every frame when filter is nil) or
// for the context to end. The request is always removed before returning, so
// a timed out reader cannot leak into a later capture.
func (t *rawFrameTap) next(ctx context.Context, filter []byte) (usr.Frame, error) {
	request := &rawFrameRequest{filter: filter, result: make(chan usr.Frame, 1)}
	t.mu.Lock()
	t.requests = append(t.requests, request)
	t.mu.Unlock()
	defer t.remove(request)

	select {
	case frame := <-request.result:
		return frame, nil
	case <-ctx.Done():
		return usr.Frame{}, ctx.Err()
	}
}

func (t *rawFrameTap) remove(request *rawFrameRequest) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i, other := range t.requests {
		if other == request {
			t.requests = append(t.requests[:i], t.requests[i+1:]...)
			return
		}
	}
}

// rawFrameFromPacket turns what the capture loop decoded into the same shape
// the USB path uses, so both backends produce identical wifi.radio.read
// output. It is called for every frame the capture receives, before the
// checksum filter and the 802.11 parser of recon, so that a reader also sees
// damaged or non 802.11 frames.
func rawFrameFromPacket(packet gopacket.Packet) usr.Frame {
	data := packet.Data()
	frame := usr.Frame{MPDU: bytes.Clone(data), Timestamp: packet.Metadata().Timestamp}
	radiotap, _ := packet.Layer(layers.LayerTypeRadioTap).(*layers.RadioTap)
	if radiotap == nil {
		return frame
	}
	// gopacket splits a frame into a header layer and body layers, so the
	// frame is everything that follows the radiotap header.
	if radiotap.Length > 0 && int(radiotap.Length) < len(data) {
		frame.MPDU = bytes.Clone(data[radiotap.Length:])
	}
	if len(radiotap.RadioTapValues) == 0 {
		return frame
	}
	values := radiotap.RadioTapValues[0]
	if values.Flags.FCS() && len(frame.MPDU) > 4 {
		// Keep the documented format: frames without the FCS.
		frame.MPDU = frame.MPDU[:len(frame.MPDU)-4]
	}
	frame.Freq = int(values.ChannelFrequency)
	frame.RSSI = values.DBMAntennaSignal
	frame.Noise = values.DBMAntennaNoise
	frame.Rate = uint8(values.Rate)
	frame.ShortPreamble = values.Flags.ShortPreamble()
	frame.BadFCS = values.Flags.BadFCS()
	return frame
}

// parseRawFilter decodes the hexadecimal pattern of wifi.radio.read. An empty
// pattern matches every frame.
func parseRawFilter(encoded string) ([]byte, error) {
	if encoded == "" {
		return nil, nil
	}
	if len(encoded) > rawFilterMaxLength {
		return nil, fmt.Errorf("wifi.radio.read: hexadecimal filter longer than %d characters", rawFilterMaxLength)
	}
	filter, err := hex.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("wifi.radio.read: invalid hexadecimal filter: %w", err)
	}
	return filter, nil
}

// rawFrameReport is the JSON document of wifi.radio.read.
type rawFrameReport struct {
	Radio         string  `json:"radio"`
	Timestamp     string  `json:"timestamp"`
	Hex           string  `json:"hex"`
	Length        int     `json:"length"`
	Channel       int     `json:"channel"`
	FrequencyMHz  int     `json:"frequency_mhz"`
	RSSIDBm       int8    `json:"rssi_dbm"`
	NoiseDBm      int8    `json:"noise_dbm"`
	RateMbps      float64 `json:"rate_mbps"`
	ShortPreamble bool    `json:"short_preamble"`
	L2Padding     bool    `json:"l2_padding"`
	BadFCS        bool    `json:"bad_fcs"`
	Decoded       any     `json:"decoded"`
}

func newRawFrameReport(radio string, frame usr.Frame) rawFrameReport {
	return rawFrameReport{
		Radio:         radio,
		Timestamp:     frame.Timestamp.UTC().Format(time.RFC3339Nano),
		Hex:           hex.EncodeToString(frame.MPDU),
		Length:        len(frame.MPDU),
		Channel:       network.Dot11Freq2Chan(frame.Freq),
		FrequencyMHz:  frame.Freq,
		RSSIDBm:       frame.RSSI,
		NoiseDBm:      frame.Noise,
		RateMbps:      float64(frame.Rate) / 2,
		ShortPreamble: frame.ShortPreamble,
		L2Padding:     frame.L2Pad,
		BadFCS:        frame.BadFCS,
		Decoded:       decodeRawFrame(frame.MPDU),
	}
}

// decodeRawFrame extracts what an agent needs to understand a frame without
// parsing the bytes itself. It never fails: a frame gopacket cannot decode is
// reported as such and its bytes stay available in the hex field.
func decodeRawFrame(mpdu []byte) map[string]any {
	decoded := map[string]any{}
	// Frames are documented without an FCS, but gopacket's 802.11 decoder
	// always strips the last 4 bytes as the FCS. Append a placeholder so the
	// whole frame is decoded, the same way gopacket's radiotap decoder does.
	framed := make([]byte, len(mpdu)+4)
	copy(framed, mpdu)
	packet := gopacket.NewPacket(framed, layers.LayerTypeDot11, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	layer := packet.Layer(layers.LayerTypeDot11)
	dot11, _ := layer.(*layers.Dot11)
	if dot11 == nil {
		decoded["error"] = "not a decodable 802.11 frame"
		return decoded
	}

	decoded["type"] = rawFrameType(mpdu[0])
	decoded["subtype"] = rawFrameSubtype(mpdu[0])
	decoded["type_subtype"] = mpdu[0]
	decoded["flags"] = map[string]bool{
		"to_ds":            dot11.Flags.ToDS(),
		"from_ds":          dot11.Flags.FromDS(),
		"more_fragments":   dot11.Flags.MF(),
		"retry":            dot11.Flags.Retry(),
		"power_management": dot11.Flags.PowerManagement(),
		"more_data":        dot11.Flags.MD(),
		"protected":        dot11.Flags.WEP(),
	}
	decoded["duration"] = dot11.DurationID
	for i, address := range [][]byte{dot11.Address1, dot11.Address2, dot11.Address3, dot11.Address4} {
		if len(address) == 6 {
			decoded[fmt.Sprintf("addr%d", i+1)] = net.HardwareAddr(address).String()
		}
	}
	// gopacket keeps the raw sequence control field: the fragment number in
	// the low 4 bits and the sequence number above it.
	decoded["sequence"] = dot11.SequenceNumber >> 4
	decoded["fragment"] = dot11.FragmentNumber

	info := map[string]any{}
	// The fixed fields that follow the header depend on the management
	// subtype. They are read from the frame itself: gopacket stops decoding
	// a management body at the first information element it considers short.
	headerLen := len(layer.LayerContents())
	if dot11.Type.MainType() == layers.Dot11TypeMgmt && headerLen < len(mpdu) {
		body := mpdu[headerLen:]
		subtype := mpdu[0] >> 4
		switch subtype {
		case 0, 2, 4, 5, 8: // (re)association request, probe request, probe response, beacon
			if elements := parseInformationElements(body[rawManagementFixed[subtype]:]); len(elements) > 0 {
				info["information_elements"] = elements
				if ssid, ok := informationElementSSID(elements); ok {
					info["ssid"] = ssid
				}
			}
		}
		switch subtype {
		case 0, 2: // (re)association request
			if interval, ok := rawLE16(body, 2); ok {
				info["listen_interval"] = interval
			}
		case 8: // beacon
			if interval, ok := rawLE16(body, 8); ok {
				info["beacon_interval_tu"] = interval
			}
		case 11: // authentication
			authentication := map[string]any{}
			if algorithm, ok := rawLE16(body, 0); ok {
				authentication["algorithm"] = rawAlgorithm(layers.Dot11Algorithm(algorithm))
				authentication["algorithm_number"] = algorithm
			}
			if transaction, ok := rawLE16(body, 2); ok {
				authentication["transaction"] = transaction
			}
			if status, ok := rawLE16(body, 4); ok {
				authentication["status"] = status
				authentication["status_string"] = strings.ToLower(layers.Dot11Status(status).String())
			}
			info["authentication"] = authentication
		case 10, 12: // disassociation, deauthentication
			if reason, ok := rawLE16(body, 0); ok {
				info["reason"] = reason
				info["reason_string"] = strings.ToLower(layers.Dot11Reason(reason).String())
			}
		case 1, 3: // (re)association response
			if status, ok := rawLE16(body, 2); ok {
				info["status"] = status
				info["status_string"] = strings.ToLower(layers.Dot11Status(status).String())
			}
			if aid, ok := rawLE16(body, 4); ok {
				info["aid"] = aid & 0x3fff
			}
		case 13, 14: // action, action no acknowledgement
			if len(body) > 0 {
				info["action_category"] = body[0]
			}
		}
	}
	if eapol, ok := packet.Layer(layers.LayerTypeEAPOLKey).(*layers.EAPOLKey); ok && eapol != nil {
		info["eapol"] = decodeRawEAPOL(eapol)
	}
	if snap, ok := packet.Layer(layers.LayerTypeSNAP).(*layers.SNAP); ok && snap != nil {
		info["ethertype"] = fmt.Sprintf("0x%04x", uint16(snap.Type))
	}
	decoded["info"] = info
	return decoded
}

// rawLE16 reads the little endian 16 bit value at offset of a management
// body, if it is there.
func rawLE16(body []byte, offset int) (uint16, bool) {
	if len(body) < offset+2 {
		return 0, false
	}
	return uint16(body[offset]) | uint16(body[offset+1])<<8, true
}

// rawManagementFixed is the size in bytes of the fixed fields of the
// management subtypes that carry information elements after them.
var rawManagementFixed = [16]int{0: 4, 2: 10, 4: 0, 5: 12, 8: 12}

// parseInformationElements decodes the type, length, value elements that
// follow the fixed fields of a management frame. It stops at the first
// element that does not fit.
func parseInformationElements(body []byte) []map[string]any {
	var elements []map[string]any
	for len(body) >= 2 {
		id, length := body[0], int(body[1])
		if length > len(body)-2 {
			break
		}
		element := map[string]any{"id": int(id), "length": length, "info": hex.EncodeToString(body[2 : 2+length])}
		if id == 221 && length >= 3 { // vendor specific: the OUI starts the value
			element["oui"] = hex.EncodeToString(body[2:5])
		}
		elements = append(elements, element)
		body = body[2+length:]
	}
	return elements
}

// informationElementSSID returns the SSID of an information element list, as
// bettercap displays it: an empty one is a hidden network.
func informationElementSSID(elements []map[string]any) (string, bool) {
	for _, element := range elements {
		if element["id"] == 0 {
			info, _ := element["info"].(string)
			if info == "" {
				return "<hidden>", true
			}
			value, err := hex.DecodeString(info)
			if err != nil {
				return "", false
			}
			return string(value), true
		}
	}
	return "", false
}

func decodeRawEAPOL(eapol *layers.EAPOLKey) map[string]any {
	message := 0
	switch {
	case eapol.KeyACK && !eapol.Install:
		message = 1
	case !eapol.KeyACK && eapol.KeyMIC && !eapol.Secure:
		message = 2
	case eapol.KeyACK && eapol.Install:
		message = 3
	case !eapol.KeyACK && eapol.KeyMIC && eapol.Secure:
		message = 4
	}
	return map[string]any{
		"key_type":            strings.ToLower(eapol.KeyType.String()),
		"message":             message,
		"ack":                 eapol.KeyACK,
		"key_index":           int(eapol.KeyIndex),
		"install":             eapol.Install,
		"mic":                 eapol.KeyMIC,
		"secure":              eapol.Secure,
		"replay_counter":      eapol.ReplayCounter,
		"nonce":               hex.EncodeToString(eapol.Nonce),
		"descriptor_version":  int(eapol.KeyDescriptorVersion),
		"key_descriptor_type": strings.ToLower(eapol.KeyDescriptorType.String()),
	}
}

// rawFrameType names the type bits of the frame control field.
func rawFrameType(control byte) string {
	switch (control & 0x0c) >> 2 {
	case 0:
		return "management"
	case 1:
		return "control"
	case 2:
		return "data"
	default:
		return "extension"
	}
}

// rawFrameSubtype names the subtype bits of the frame control field.
func rawFrameSubtype(control byte) string {
	var names []string
	switch (control & 0x0c) >> 2 {
	case 0:
		names = []string{"association-request", "association-response", "reassociation-request", "reassociation-response",
			"probe-request", "probe-response", "timing-advertisement", "reserved",
			"beacon", "atim", "disassociation", "authentication", "deauthentication", "action", "action-no-ack", "reserved"}
	case 1:
		names = []string{"reserved", "reserved", "reserved", "reserved",
			"beamform-report-poll", "ndpa", "cf-end", "cf-end-cf-ack",
			"block-ack-request", "block-ack", "ps-poll", "rts", "cts", "ack", "cf-ack", "multi-sta-ack"}
	case 2:
		names = []string{"data", "data-cf-ack", "data-cf-poll", "data-cf-ack-cf-poll",
			"null", "cf-ack", "cf-poll", "cf-ack-cf-poll",
			"qos-data", "qos-cf-ack", "qos-cf-poll", "reserved",
			"qos-null", "reserved", "reserved", "reserved"}
	default:
		return "extension"
	}
	return names[control>>4]
}

// rawAlgorithm names the authentication algorithm of a management
// authentication frame.
func rawAlgorithm(algorithm layers.Dot11Algorithm) string {
	switch algorithm {
	case layers.Dot11AlgorithmOpen:
		return "open"
	case layers.Dot11AlgorithmSharedKey:
		return "shared-key"
	case 3:
		return "sae"
	default:
		return "unknown"
	}
}
