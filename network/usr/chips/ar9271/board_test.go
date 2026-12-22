package ar9271

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func testHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

func TestBootControlTrace(t *testing.T) {
	// REG_IN / REG_OUT messages from wifit3's recorded AR9271 cold boot.
	replies := []string{
		"00000008000000000001002101401600",
		"0000000a0000000000030100000106040000", "0000000a0000000000030101000206400000",
		"0000000a0000000000030102000306400000", "0000000a0000000000030103000406400000",
		"0000000a0000000000030104000506400000", "0000000a0000000000030107000606400000",
		"0000000a0000000000030108000706400000", "0000000a0000000000030106000806400000",
		"0000000a0000000000030105000906400000", "000000040000000000060100",
	}
	var out []string
	c := control{
		read: func(_ context.Context, b []byte) (int, error) {
			if len(replies) == 0 {
				return 0, io.EOF
			}
			n := copy(b, testHex(replies[0]))
			replies = replies[1:]
			return n, nil
		},
		write: func(_ context.Context, b []byte) (int, error) {
			out = append(out, hex.EncodeToString(b))
			return len(b), nil
		},
	}
	if err := c.handshake(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(out) != 11 || len(replies) != 0 || c.endpoint != 1 {
		t.Fatalf("handshake consumed %d writes, %d replies left, WMI endpoint %d", len(out), len(replies), c.endpoint)
	}
	expected := []string{"0000000a0000000000020100000003040000", "0000000a0000000000020101000002010000", "0000000a0000000000020102000002010000", "0000000a0000000000020103000002010000", "0000000a0000000000020104000002010000", "0000000a0000000000020107000002010000", "0000000a0000000000020108000002010000", "0000000a0000000000020106000002010000", "0000000a0000000000020105000002010000", "000000040000000000050121", "00000002000000000004"}
	if !slices.Equal(out, expected) {
		t.Fatalf("control writes %v", out)
	}
}

type boardTarget struct {
	regs    map[uint32]uint32
	pending []byte
	writes  []setting
	corrupt bool
}

func factoryBytes() [2 * size_eeprom_4k]byte {
	var data [2 * size_eeprom_4k]byte
	binary.LittleEndian.PutUint16(data[:], uint16(len(data)))
	binary.LittleEndian.PutUint16(data[4:], 0xe00e)
	copy(data[12:], testHex("0011223344550101"))
	data[31] = 1
	fixChecksum(data[:])
	return data
}
func fixChecksum(data []byte) {
	binary.LittleEndian.PutUint16(data[2:], 0)
	checksum := uint16(0xffff)
	for i := 0; i < len(data); i += 2 {
		checksum ^= binary.LittleEndian.Uint16(data[i:])
	}
	binary.LittleEndian.PutUint16(data[2:], checksum)
}
func newBoardTarget() *boardTarget {
	d := &boardTarget{regs: map[uint32]uint32{0x4020: 0x001401ff, 0x7044: 2, 0x407c: 0xa55a, 0x4028: 0x2000, 0x8004: 0x40100}}
	data := factoryBytes()
	for i := 0; i < len(data); i += 2 {
		d.regs[0x2100+uint32(i*2)] = uint32(binary.LittleEndian.Uint16(data[i:]))
	}
	return d
}
func (d *boardTarget) write(_ context.Context, b []byte) (int, error) {
	cmd := be.Uint16(b[8:])
	var response []byte
	switch cmd {
	case 0x03:
		response = []byte{0, 1, 0, 4}
	case 0x14:
		for pos := 12; pos < len(b); pos += 4 {
			response = be.AppendUint32(response, d.regs[be.Uint32(b[pos:])])
		}
	case 0x15:
		for pos := 12; pos < len(b); pos += 8 {
			addr, val := be.Uint32(b[pos:]), be.Uint32(b[pos+4:])
			d.writes = append(d.writes, setting{addr, val})
			d.regs[addr] = val
		}
	default:
		return 0, errors.New("unexpected WMI command")
	}
	d.pending = append(slices.Clone(b[:12]), response...)
	be.PutUint16(d.pending[2:], uint16(len(d.pending)-8))
	return len(b), nil
}
func (d *boardTarget) read(_ context.Context, b []byte) (int, error) {
	if d.pending == nil {
		return 0, io.EOF
	}
	n := copy(b, d.pending)
	d.pending = nil
	if d.corrupt {
		n--
	}
	return n, nil
}

func TestWarmBoardAndColdPower(t *testing.T) {
	d := newBoardTarget()
	c := control{read: d.read, write: d.write}
	b, err := c.inspect(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if b.MAC.String() != "00:11:22:33:44:55" || b.Revision != 1 || b.EEPROMVersion != 0xe00e || b.FirmwareMajor != 1 || b.FirmwareMinor != 4 || b.RXMask != 1 || b.TXMask != 1 || b.GainType != 1 {
		t.Fatalf("unexpected board %+v", b)
	}
	if len(d.writes) != 0 {
		t.Fatalf("warm board inspection wrote registers %v", d.writes)
	}
	if err := c.powerOn(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []setting{{0x704c, 3}, {0x4000, 1}, {0x7040, 0}, {0x4000, 0}, {0x7040, 1}, {0x704c, 3}, {0x402c, 0}, {0x4000, 0x101}, {0x7000, 1}, {0x7000, 0}, {0x4000, 0}, {0x8004, 0x100}}
	if !slices.Equal(d.writes, want) {
		t.Fatalf("cold power-on writes %v", d.writes)
	}
	for _, tc := range []struct {
		name      string
		addr, val uint32
		want      string
	}{{"silicon", 0x4020, 0xffffffff, "silicon"}, {"checksum", 0x2108, 0xaa00, "checksum"}, {"magic", 0x407c, 0xffff, "magic"}} {
		t.Run(tc.name, func(t *testing.T) {
			d := newBoardTarget()
			d.regs[tc.addr] = tc.val
			c := control{read: d.read, write: d.write}
			if _, err := c.inspect(context.Background(), false); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v", err)
			}
		})
	}
	d.corrupt = true
	if _, err := c.inspect(context.Background(), false); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated reply %v", err)
	}
}

func TestEEPROMEndianness(t *testing.T) {
	for _, big := range []bool{false, true} {
		for _, swap := range []bool{false, true} {
			b := Board{eeprom: factoryBytes()}
			data := b.eeprom[:]
			var order binary.ByteOrder = binary.LittleEndian
			if big {
				order = binary.BigEndian
				data[7] = 1
			}
			order.PutUint16(data, uint16(len(data)))
			order.PutUint16(data[4:], 0xe004)
			order.PutUint32(data[52:], 0x12345678)
			order.PutUint16(data[100:], 0x4567)
			fixChecksum(data)
			magic := uint16(0xa55a)
			if swap {
				magic = 0x5aa5
				for i := 0; i < len(data); i += 2 {
					data[i], data[i+1] = data[i+1], data[i]
				}
			}
			if err := b.decodeEEPROM(magic); err != nil {
				t.Fatalf("big=%v swapped=%v: %v", big, swap, err)
			}
			if b.EEPROMVersion != 0xe004 || b.MAC.String() != "00:11:22:33:44:55" || binary.LittleEndian.Uint32(data[52:]) != 0x12345678 || binary.LittleEndian.Uint16(data[100:]) != 0x4567 {
				t.Fatalf("bad normalized EEPROM big=%v swapped=%v", big, swap)
			}
		}
	}
}

func TestFirmwareDownload(t *testing.T) {
	image := make([]byte, 51008)
	for i := 0; i < len(image)-4; i += 4 {
		be.PutUint32(image[i:], uint32(i))
		be.PutUint32(image[len(image)-4:], be.Uint32(image[len(image)-4:])^uint32(i))
	}
	calls := 0
	failAt := -1
	disconnected := errors.New("USB disconnected")
	u := &usr.USB{ControlOut: func(req byte, value, index uint16, b []byte) error {
		pos := calls * 4096
		calls++
		if failAt == calls {
			return disconnected
		}
		if pos < len(image) {
			if req != 0x30 || index != 0 || value != uint16(0x5010+pos/256) || !bytes.Equal(b, image[pos:min(pos+4096, len(image))]) {
				t.Fatalf("firmware chunk %d", calls)
			}
		} else if req != 0x31 || value != 0x9030 || index != 0 || len(b) != 0 {
			t.Fatal("invalid firmware jump")
		}
		return nil
	}}
	if err := download(context.Background(), u, image); err != nil || calls != 14 {
		t.Fatalf("%d writes: %v", calls, err)
	}
	calls, failAt = 0, 3
	if err := download(context.Background(), u, image); !errors.Is(err, disconnected) || calls != 3 {
		t.Fatalf("continued after failed chunk: %d, %v", calls, err)
	}
	calls = 0
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := download(ctx, u, image); !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("cancelled: %v (%d writes)", err, calls)
	}
	image[50] ^= 1
	if err := download(context.Background(), u, image); err == nil || calls != 0 {
		t.Fatal("uploaded corrupt firmware")
	}
}

func TestCommandSkipsStaleAndAsync(t *testing.T) {
	frames := []string{"010000040000000010010001", "010000040000000000030002", "010000040000000000140001", "00c600000102000a020000000003000100010004beef"}
	c := control{endpoint: 1, write: func(_ context.Context, b []byte) (int, error) { return len(b), nil }, read: func(_ context.Context, b []byte) (int, error) {
		if len(frames) == 0 {
			return 0, io.EOF
		}
		n := copy(b, testHex(frames[0]))
		frames = frames[1:]
		return n, nil
	}}
	rsp, err := c.command(context.Background(), 3, nil)
	if err != nil || !bytes.Equal(rsp, testHex("00010004")) {
		t.Fatalf("WMI reply %x: %v", rsp, err)
	}
	for _, frame := range []string{"", "99000000", "0102000002000000", "0100000800000000"} {
		if _, _, err := htcPayload(testHex(frame)); err == nil {
			t.Fatalf("accepted malformed HTC frame %s", frame)
		}
	}
}
