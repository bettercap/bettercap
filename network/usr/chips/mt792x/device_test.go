package mt792x

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestUSBIdentity(t *testing.T) {
	ids := map[Family][]uint32{MT7921AU: {0x0e8d7961, 0x35746211, 0x08469060, 0x08469065, 0x35bc0107}, MT7925AU: {0x0e8d7925, 0x08469072}}
	for f, list := range ids {
		for _, id := range list {
			if got := FamilyForUSB(uint16(id>>16), uint16(id)); got != f {
				t.Fatal(id, got)
			}
		}
		for fail := -1; fail < 5; fail++ {
			calls := 0
			b, err := identify(f, func(typ, req uint8, hi, lo uint16, b []byte) (int, error) {
				i := calls
				calls++
				addr := uint32(hi)<<16 | uint32(lo)
				wantType := byte(0xdf)
				if f == MT7921AU && i < 2 {
					wantType = 0xc0
				}
				if req != 0x63 || len(b) != 4 || addr != [...]uint32{0x70010200, 0x70010204, 0x7c0600f0}[i] || typ != wantType {
					t.Fatalf("read %x %x %x", typ, req, addr)
				}
				if fail == i {
					return 3, nil
				}
				value := [...]uint32{0xcafe0000 | uint32(f), 0x120a, 0x83}[i]
				if fail == 3 && i == 0 {
					value = 0
				}
				if fail == 4 && i == 2 {
					return 0, io.ErrClosedPipe
				}
				binary.LittleEndian.PutUint32(b, value)
				return 4, nil
			})
			if fail < 0 && (err != nil || b.Family != f || b.Revision != 10 || b.PowerState != 3) {
				t.Fatal(b, err)
			}
			if fail >= 0 && (err == nil || b != (Board{})) {
				t.Fatal(fail, b, err)
			}
			if fail == 3 && calls != 1 {
				t.Fatal("access after mismatched ID")
			}
		}
	}
	if FamilyForUSB(0x0e8d, 0x7612) != 0 {
		t.Fatal("legacy MT76 matched")
	}
}

// wifit3 2a2d91e, get_nic_capability and build_mcu_frame with sequence 1.
func TestCapabilityWire(t *testing.T) {
	for f, want := range map[Family]string{
		MT7921AU: "400000004000004100000180000000000000000000000000000000000000000000000000200000808aa0010100000000000000000000000000000000000000000000000000000000",
		MT7925AU: "38000000380000410040000000000000000000000000000000000000000000000000000018000e0000a000010000000600000000000000000300040000000000",
	} {
		if got := hex.EncodeToString(capabilityCommand(f).wire(f, 1)); got != want {
			t.Fatalf("%s: %s", f, got)
		}
		event := make([]byte, f.eventHeader()+4)
		le := binary.LittleEndian
		le.PutUint16(event[f.eventHeader():], 4)
		tlv := func(tag uint16, data []byte) {
			if f == MT7925AU {
				event = le.AppendUint16(event, tag)
				event = le.AppendUint16(event, uint16(len(data)+4))
			} else {
				event = le.AppendUint32(event, uint32(tag))
				event = le.AppendUint32(event, uint32(len(data)))
			}
			event = append(event, data...)
		}
		tlv(0x308, []byte{1})
		tlv(7, []byte{2, 3, 4, 5, 6, 7})
		tlv(8, []byte{0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 3})
		tlv(24, []byte{1})
		le.PutUint32(event, 7<<27|uint32(len(event)))
		event[f.eventHeader()-7] = 1
		reads := 0
		read := func(_ context.Context, b []byte) (int, error) {
			n := copy(b, event)
			reads++
			switch reads {
			case 1:
				b[f.eventHeader()-7] = 2
			case 2:
				b[2] = 1
			}
			return n, nil
		}
		write := func(_ context.Context, b []byte) (int, error) { return len(b), nil }
		c, err := queryCapabilities(context.Background(), f, read, write)
		if err != nil || c.MAC.String() != "02:03:04:05:06:07" || c.AntennaMask != 3 || !c.Band2GHz || !c.Band5GHz || !c.Band6GHz || reads != 3 {
			t.Fatal(c, reads, err)
		}
		for i := 0; i < len(event); i++ {
			if _, err := parseCapabilities(f, event[:i]); err == nil {
				t.Fatal(i, "accepted incomplete capability report")
			}
		}
		_, err = queryCapabilities(context.Background(), f, read, func(context.Context, []byte) (int, error) { return 3, nil })
		if !errors.Is(err, io.ErrShortWrite) {
			t.Fatal(err)
		}
	}
}

// Digests from the Python decoder for all group, padding and antenna masks.
func TestReferenceFrames(t *testing.T) {
	for f, want := range map[Family]string{MT7921AU: "4b63fe656c0607142c9472a5c916a4bc0a17f4de36634303509bd94c9426badb", MT7925AU: "b18c0eeafa9c911244770769536ff4cad732f89b756880c59ccee9857dffa35e"} {
		h := sha256.New()
		for g := range 32 {
			pads, groupShift, padShift := 4, 11, 14
			if f == MT7925AU {
				pads, groupShift, padShift = 8, 16, 13
			}
			for pad := range pads {
				for mask := 1; mask < 16; mask++ {
					b := make([]byte, 236)
					for i := range b {
						b[i] = byte(i*17 + g*11 + pad*19 + mask*7)
					}
					le := binary.LittleEndian
					le.PutUint32(b, 2<<27|231)
					flags := uint32(g << groupShift)
					if f == MT7921AU {
						flags |= uint32(mask&1) << 27
					}
					le.PutUint32(b[4:], flags)
					le.PutUint32(b[8:], uint32(pad<<padShift))
					le.PutUint32(b[12:], uint32(mask&1)<<24)
					frame, ok := decode(f, b, uint8(mask))
					if !ok {
						t.Fatal(f, g, mask)
					}
					bad := byte(0)
					if frame.BadFCS {
						bad = 1
					}
					h.Write([]byte{byte(231 - len(frame.MPDU)), 231, byte(frame.RSSI), bad})
					h.Write(frame.MPDU)
					if !bytes.Equal(frame.MPDU, b[231-len(frame.MPDU):231]) {
						t.Fatal("incorrect MPDU")
					}
					if _, ok := decode(f, b[:230], uint8(mask)); ok {
						t.Fatal("truncated frame")
					}
				}
			}
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
			t.Errorf("%s reference %s", f, got)
		}
	}
}
