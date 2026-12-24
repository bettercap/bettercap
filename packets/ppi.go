package packets

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// LinkTypePPI is the libpcap link type for Per-Packet Information (PPI).
const LinkTypePPI layers.LinkType = 192

// PPI field types used by bettercap.
const (
	PPIFieldType80211Common uint16 = 2
	PPIFieldTypeGPS         uint16 = 30002
)

// PPI header flag: all fields are 32-bit aligned.
const ppiFlagAligned uint8 = 0x01

const (
	ppiVersion        = 0
	ppiHeaderLen      = 8
	ppiFieldHeaderLen = 4
)

// GPS field present-bit mask values from the PPI-GEOLOCATION specification.
const (
	PPIGPSPresentFlags     uint32 = 1 << 0
	PPIGPSPresentLatitude  uint32 = 1 << 1
	PPIGPSPresentLongitude uint32 = 1 << 2
	PPIGPSPresentAltitude  uint32 = 1 << 3
)

// PPI-GEOLOCATION GPS fix type flags.
const (
	PPIGPSFlagNoFix         uint32 = 1 << 0
	PPIGPSFlagGPS           uint32 = 1 << 1
	PPIGPSFlagDGPS          uint32 = 1 << 2
	PPIGPSFlagPPS           uint32 = 1 << 3
	PPIGPSFlagRTK           uint32 = 1 << 4
	PPIGPSFlagFloatRTK      uint32 = 1 << 5
	PPIGPSFlagDeadReckoning uint32 = 1 << 6
	PPIGPSFlagManual        uint32 = 1 << 7
	PPIGPSFlagSimulation    uint32 = 1 << 8
)

const (
	ppiGPSVersion      = 1
	ppiGPSBaseLen      = 8
	ppiGPSMaxTagLen    = 144
	ppiGPSFieldFlags   = 4
	ppiGPSFieldPos     = 4
	ppiGPSFieldAlt     = 4
	ppiGPSFieldOther   = 4
	ppiGPSFieldDesc    = 32
	ppiGPSFieldAppData = 60
)

// LayerTypePPI is the gopacket layer type for a decoded PPI header.
var LayerTypePPI = gopacket.RegisterLayerType(1000, gopacket.LayerTypeMetadata{
	Name:    "PPI",
	Decoder: gopacket.DecodeFunc(decodePPI),
})

func init() {
	// gopacket registers link types by number in a fixed array; hook PPI so
	// captures written by bettercap can be decoded/replayed by gopacket too.
	layers.LinkTypeMetadata[LinkTypePPI] = layers.EnumMetadata{
		DecodeWith: gopacket.DecodeFunc(decodePPI),
		Name:       "PPI",
	}
}

// PPIField is one PPI type-length-value field.
type PPIField struct {
	Type uint16
	Data []byte
}

// PPI implements the Per-Packet Information v0 header as a gopacket layer.
type PPI struct {
	layers.BaseLayer

	Version uint8
	Flags   uint8
	Length  uint16
	DLT     layers.LinkType
	Fields  []PPIField
}

func (p *PPI) LayerType() gopacket.LayerType  { return LayerTypePPI }
func (p *PPI) CanDecode() gopacket.LayerClass { return LayerTypePPI }
func (p *PPI) NextLayerType() gopacket.LayerType {
	return gopacket.LayerTypePayload
}

func padding4(n int) int {
	return (4 - (n & 3)) & 3
}

func (p *PPI) decodeFromBytes(data []byte) error {
	if len(data) < ppiHeaderLen {
		return fmt.Errorf("PPI header too short: %d bytes", len(data))
	}
	if data[0] != ppiVersion {
		return fmt.Errorf("unsupported PPI version %d", data[0])
	}

	p.Version = data[0]
	p.Flags = data[1]
	p.Length = binary.LittleEndian.Uint16(data[2:4])
	dlt := binary.LittleEndian.Uint32(data[4:8])
	if dlt > math.MaxUint16 {
		return fmt.Errorf("PPI DLT %d is out of range", dlt)
	}
	p.DLT = layers.LinkType(dlt)

	if p.Length < ppiHeaderLen {
		return fmt.Errorf("invalid PPI header length %d", p.Length)
	}
	if int(p.Length) > len(data) {
		return fmt.Errorf("PPI header length %d exceeds packet length %d", p.Length, len(data))
	}

	p.Fields = p.Fields[:0]
	offset := ppiHeaderLen
	total := int(p.Length)
	for offset < total {
		if total-offset < ppiFieldHeaderLen {
			return fmt.Errorf("truncated PPI field header at offset %d", offset)
		}
		fieldType := binary.LittleEndian.Uint16(data[offset : offset+2])
		fieldLen := int(binary.LittleEndian.Uint16(data[offset+2 : offset+4]))
		offset += ppiFieldHeaderLen
		if fieldLen > total-offset {
			return fmt.Errorf("PPI field %d length %d exceeds header length %d", fieldType, fieldLen, total)
		}
		p.Fields = append(p.Fields, PPIField{
			Type: fieldType,
			Data: data[offset : offset+fieldLen],
		})
		offset += fieldLen
		if p.Flags&ppiFlagAligned != 0 {
			offset += padding4(offset)
			if offset > total {
				return fmt.Errorf("PPI alignment padding exceeds header length %d", total)
			}
		}
	}

	p.BaseLayer = layers.BaseLayer{
		Contents: data[:total],
		Payload:  data[total:],
	}
	return nil
}

// DecodeFromBytes implements gopacket's DecodingLayer-style decoder.
func (p *PPI) DecodeFromBytes(data []byte, df gopacket.DecodeFeedback) error {
	if err := p.decodeFromBytes(data); err != nil {
		if df != nil {
			df.SetTruncated()
		}
		return err
	}
	return nil
}

func decodePPI(data []byte, p gopacket.PacketBuilder) error {
	ppi := &PPI{}
	if err := ppi.DecodeFromBytes(data, p); err != nil {
		return err
	}
	p.AddLayer(ppi)
	if int(ppi.DLT) < len(layers.LinkTypeMetadata) {
		if meta := layers.LinkTypeMetadata[ppi.DLT]; meta.DecodeWith != nil {
			return p.NextDecoder(meta.DecodeWith)
		}
	}
	return p.NextDecoder(gopacket.LayerTypePayload)
}

// ParsePPI parses a PPI header from data. The encapsulated payload remains
// available through PPI.LayerPayload().
func ParsePPI(data []byte) (*PPI, error) {
	ppi := &PPI{}
	if err := ppi.decodeFromBytes(data); err != nil {
		return nil, err
	}
	return ppi, nil
}

// Header returns the serialized PPI header including all fields.
func (p *PPI) Header() ([]byte, error) {
	if p.Version != ppiVersion {
		return nil, fmt.Errorf("unsupported PPI version %d", p.Version)
	}

	var fields bytes.Buffer
	offset := ppiHeaderLen
	for _, field := range p.Fields {
		if len(field.Data) > math.MaxUint16 {
			return nil, fmt.Errorf("PPI field %d is too large: %d bytes", field.Type, len(field.Data))
		}
		var hdr [ppiFieldHeaderLen]byte
		binary.LittleEndian.PutUint16(hdr[0:2], field.Type)
		binary.LittleEndian.PutUint16(hdr[2:4], uint16(len(field.Data)))
		fields.Write(hdr[:])
		fields.Write(field.Data)
		offset += ppiFieldHeaderLen + len(field.Data)
		if p.Flags&ppiFlagAligned != 0 {
			if pad := padding4(offset); pad > 0 {
				fields.Write(make([]byte, pad))
				offset += pad
			}
		}
	}

	total := ppiHeaderLen + fields.Len()
	if total > math.MaxUint16 {
		return nil, fmt.Errorf("PPI header is too large: %d bytes", total)
	}

	out := make([]byte, total)
	out[0] = p.Version
	out[1] = p.Flags
	binary.LittleEndian.PutUint16(out[2:4], uint16(total))
	binary.LittleEndian.PutUint32(out[4:8], uint32(p.DLT))
	copy(out[ppiHeaderLen:], fields.Bytes())
	return out, nil
}

// SerializeTo implements gopacket.SerializableLayer.
func (p *PPI) SerializeTo(b gopacket.SerializeBuffer, opts gopacket.SerializeOptions) error {
	header, err := p.Header()
	if err != nil {
		return err
	}
	dst, err := b.PrependBytes(len(header))
	if err != nil {
		return err
	}
	copy(dst, header)
	return nil
}

// GPS returns the parsed PPI GPS field, or nil when no GPS field is present.
func (p *PPI) GPS() (*PPIGPS, error) {
	for _, field := range p.Fields {
		if field.Type == PPIFieldTypeGPS {
			gps := &PPIGPS{}
			if err := gps.UnmarshalBinary(field.Data); err != nil {
				return nil, err
			}
			return gps, nil
		}
	}
	return nil, nil
}

// WrapPPI wraps a captured packet payload in a PPI header for the given
// inner link type. If gps is non-nil, a PPI GPS field is included.
func WrapPPI(dlt layers.LinkType, payload []byte, gps *PPIGPS) ([]byte, error) {
	ppi := &PPI{
		Version: ppiVersion,
		DLT:     dlt,
	}
	if gps != nil {
		data, err := gps.MarshalBinary()
		if err != nil {
			return nil, err
		}
		ppi.Fields = append(ppi.Fields, PPIField{
			Type: PPIFieldTypeGPS,
			Data: data,
		})
	}
	header, err := ppi.Header()
	if err != nil {
		return nil, err
	}
	out := make([]byte, len(header)+len(payload))
	copy(out, header)
	copy(out[len(header):], payload)
	return out, nil
}

// PPIGPS is the payload of a PPI GPS info field (field type 30002).
type PPIGPS struct {
	Flags       uint32
	HasPosition bool
	Latitude    float64
	Longitude   float64
	HasAltitude bool
	Altitude    float64
}

func encodeFixed3_7(value float64) (uint32, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < -180 || value > 180 {
		return 0, fmt.Errorf("coordinate %v is out of range [-180, 180]", value)
	}
	raw := math.Round((value + 180.0) * 10000000.0)
	if raw < 0 || raw > math.MaxUint32 {
		return 0, fmt.Errorf("coordinate %v cannot be encoded", value)
	}
	return uint32(raw), nil
}

func decodeFixed3_7(raw uint32) float64 {
	remapped := int32(raw - uint32(180*10000000))
	return float64(remapped) / 10000000.0
}

func encodeFixed6_4(value float64) (uint32, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < -180000 || value > 180000 {
		return 0, fmt.Errorf("altitude %v is out of range [-180000, 180000]", value)
	}
	raw := math.Round((value + 180000.0) * 10000.0)
	if raw < 0 || raw > math.MaxUint32 {
		return 0, fmt.Errorf("altitude %v cannot be encoded", value)
	}
	return uint32(raw), nil
}

func decodeFixed6_4(raw uint32) float64 {
	remapped := int32(raw - uint32(180000*10000))
	return float64(remapped) / 10000.0
}

// MarshalBinary encodes the PPI GPS field payload.
func (g *PPIGPS) MarshalBinary() ([]byte, error) {
	if g == nil {
		return nil, nil
	}
	if g.HasPosition {
		if g.Latitude < -90 || g.Latitude > 90 {
			return nil, fmt.Errorf("latitude %v is out of range [-90, 90]", g.Latitude)
		}
		if g.Longitude < -180 || g.Longitude > 180 {
			return nil, fmt.Errorf("longitude %v is out of range [-180, 180]", g.Longitude)
		}
	}

	present := PPIGPSPresentFlags
	length := ppiGPSBaseLen + ppiGPSFieldFlags
	if g.HasPosition {
		present |= PPIGPSPresentLatitude | PPIGPSPresentLongitude
		length += ppiGPSFieldPos * 2
	}
	if g.HasAltitude {
		present |= PPIGPSPresentAltitude
		length += ppiGPSFieldAlt
	}
	if length > math.MaxUint16 || length > ppiGPSMaxTagLen {
		return nil, fmt.Errorf("PPI GPS field is too large: %d bytes", length)
	}

	out := make([]byte, length)
	out[0] = ppiGPSVersion
	out[1] = 0
	binary.LittleEndian.PutUint16(out[2:4], uint16(length))
	binary.LittleEndian.PutUint32(out[4:8], present)

	offset := ppiGPSBaseLen
	binary.LittleEndian.PutUint32(out[offset:offset+4], g.Flags)
	offset += 4
	if g.HasPosition {
		lat, err := encodeFixed3_7(g.Latitude)
		if err != nil {
			return nil, err
		}
		lon, err := encodeFixed3_7(g.Longitude)
		if err != nil {
			return nil, err
		}
		binary.LittleEndian.PutUint32(out[offset:offset+4], lat)
		offset += 4
		binary.LittleEndian.PutUint32(out[offset:offset+4], lon)
		offset += 4
	}
	if g.HasAltitude {
		alt, err := encodeFixed6_4(g.Altitude)
		if err != nil {
			return nil, err
		}
		binary.LittleEndian.PutUint32(out[offset:offset+4], alt)
		offset += 4
	}
	return out, nil
}

// UnmarshalBinary decodes a PPI GPS field payload.
func (g *PPIGPS) UnmarshalBinary(data []byte) error {
	if len(data) < ppiGPSBaseLen {
		return fmt.Errorf("PPI GPS field too short: %d bytes", len(data))
	}
	version := data[0]
	if version != 1 && version != 2 {
		return fmt.Errorf("unsupported PPI GPS version %d", version)
	}
	length := int(binary.LittleEndian.Uint16(data[2:4]))
	if length < ppiGPSBaseLen || length > ppiGPSMaxTagLen || length > len(data) {
		return fmt.Errorf("invalid PPI GPS length %d (data %d bytes)", length, len(data))
	}
	present := binary.LittleEndian.Uint32(data[4:8])

	g.Flags = 0
	g.HasPosition = false
	g.Latitude = 0
	g.Longitude = 0
	g.HasAltitude = false
	g.Altitude = 0

	offset := ppiGPSBaseLen
	remaining := length - ppiGPSBaseLen
	readUint32 := func(kind string) (uint32, error) {
		if remaining < 4 {
			return 0, fmt.Errorf("PPI GPS %s field is truncated", kind)
		}
		value := binary.LittleEndian.Uint32(data[offset : offset+4])
		offset += 4
		remaining -= 4
		return value, nil
	}

	for bit := 0; bit < 32; bit++ {
		if present&(uint32(1)<<bit) == 0 {
			continue
		}
		switch {
		case bit == 0:
			value, err := readUint32("flags")
			if err != nil {
				return err
			}
			g.Flags = value
		case bit == 1:
			value, err := readUint32("latitude")
			if err != nil {
				return err
			}
			g.Latitude = decodeFixed3_7(value)
		case bit == 2:
			value, err := readUint32("longitude")
			if err != nil {
				return err
			}
			g.Longitude = decodeFixed3_7(value)
			g.HasPosition = present&PPIGPSPresentLatitude != 0
		case bit == 3:
			value, err := readUint32("altitude")
			if err != nil {
				return err
			}
			g.Altitude = decodeFixed6_4(value)
			g.HasAltitude = true
		case bit == 4, bit == 7, bit == 8, bit == 9, bit == 29:
			if _, err := readUint32("fixed field"); err != nil {
				return err
			}
		case bit == 5:
			// GPSTime is 4 bytes, followed immediately by fractional time
			// when bit 6 is also present.
			size := 4
			if present&(uint32(1)<<6) != 0 {
				size = 8
			}
			if remaining < size {
				return fmt.Errorf("PPI GPS timestamp field is truncated")
			}
			offset += size
			remaining -= size
		case bit == 6:
			if present&(uint32(1)<<5) != 0 {
				continue // consumed together with GPSTime
			}
			if _, err := readUint32("fractional time"); err != nil {
				return err
			}
		case bit == 28:
			if remaining < ppiGPSFieldDesc {
				return fmt.Errorf("PPI GPS description field is truncated")
			}
			offset += ppiGPSFieldDesc
			remaining -= ppiGPSFieldDesc
		case bit == 30:
			if remaining < ppiGPSFieldAppData {
				return fmt.Errorf("PPI GPS application data field is truncated")
			}
			offset += ppiGPSFieldAppData
			remaining -= ppiGPSFieldAppData
		case bit == 31:
			return fmt.Errorf("PPI GPS extension fields are not supported")
		default:
			return fmt.Errorf("unknown PPI GPS present bit %d", bit)
		}
	}
	if offset > length {
		return fmt.Errorf("PPI GPS field overrun: parsed %d of %d bytes", offset, length)
	}
	return nil
}

// PPIGPSFromFix converts a session GPS fix into a PPI GPS field. It returns
// nil when no GPS update was recorded so callers can omit the field.
func PPIGPSFromFix(updated time.Time, lat, lon, alt float64, fixQuality string) *PPIGPS {
	if updated.IsZero() {
		return nil
	}

	quality := strings.ToLower(strings.TrimSpace(fixQuality))
	flags := PPIGPSFlagManual
	switch quality {
	case "0", "invalid", "nofix", "no fix", "novalueseen", "no value seen":
		return &PPIGPS{Flags: PPIGPSFlagNoFix}
	case "1", "gps", "mode2d", "mode3d":
		flags = PPIGPSFlagGPS
	case "2", "dgps":
		flags = PPIGPSFlagDGPS
	case "3", "pps":
		flags = PPIGPSFlagPPS
	case "4", "rtk":
		flags = PPIGPSFlagRTK
	case "5", "frtk", "floatrtk", "float rtk":
		flags = PPIGPSFlagFloatRTK
	case "6", "est", "estimated", "dead_reck", "dead reckoning":
		flags = PPIGPSFlagDeadReckoning
	case "manual":
		flags = PPIGPSFlagManual
	case "sim", "simulation":
		flags = PPIGPSFlagSimulation
	case "":
		flags = PPIGPSFlagManual
	}

	if math.IsNaN(lat) || math.IsNaN(lon) || math.IsNaN(alt) ||
		lat < -90 || lat > 90 || lon < -180 || lon > 180 ||
		alt < -180000 || alt > 180000 {
		return &PPIGPS{Flags: PPIGPSFlagNoFix}
	}

	return &PPIGPS{
		Flags:       flags,
		HasPosition: true,
		Latitude:    lat,
		Longitude:   lon,
		HasAltitude: true,
		Altitude:    alt,
	}
}
