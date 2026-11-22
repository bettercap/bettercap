package rtw88

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type radio8822B struct {
	t                                                *testing.T
	regs                                             [1 << 16]byte
	otp                                              [1024]byte
	fw                                               microcode
	page                                             []byte
	pages, offs, segment, readFuse, ready, powerDown int
	confirm                                          bool
	confirmByte                                      byte
	checksumFault, usbFault                          bool
}

func testRadio(t *testing.T) *radio8822B {
	t.Helper()
	d := &radio8822B{t: t}
	var err error
	if d.fw, err = parse8822B(nic8822B); err != nil {
		t.Fatal(err)
	}
	d.regs[0xfc], d.regs[0xf1], d.regs[0xf7] = 0x0a, 0x30, 0x20
	d.regs[0x100], d.regs[0x06], d.regs[0x41a], d.regs[0x41b] = 0xea, 2, 0xff, 6
	d.regs[0x35], d.regs[0x37], d.regs[0x1703] = 2, 0x80, 0x20
	copy(d.otp[:], bytes.Repeat([]byte{0xff}, 1024))
	// Ordinary section 0 (signature), extended sections 23 (trim), 25 (RFE),
	// 32 and 33 (MAC across the section boundary).
	copy(d.otp[:], []byte{0x0e, 0x29, 0x81, 0xef, 0x2e, 0x7f, 0x2a, 0x2f, 0x3d, 3, 0xff, 0x0f, 0x47, 0, 2, 0x2f, 0x48, 0x11, 0x22, 0x33, 0x44, 0x55, 0, 0xff})
	return d
}
func (d *radio8822B) bus() *usr.USB {
	return &usr.USB{
		ControlIn:  func(req byte, reg, idx uint16, p []byte) error { return d.control(false, req, reg, idx, p) },
		ControlOut: func(req byte, reg, idx uint16, p []byte) error { return d.control(true, req, reg, idx, p) },
	}
}
func (d *radio8822B) control(write bool, req byte, reg, idx uint16, p []byte) error {
	d.t.Helper()
	if req != 5 || idx != 0 {
		d.t.Fatal("invalid vendor transfer")
	}
	if d.confirm {
		if !write || reg != 0x4e0 || len(p) != 1 || p[0] != d.confirmByte {
			d.t.Fatalf("missing ON-page confirmation before %#x", reg)
		}
		d.confirm = false
		return nil
	}
	if reg == 0x4e0 {
		d.t.Fatal("unexpected mirror")
	}
	if write {
		copy(d.regs[reg:], p)
		switch reg {
		case 0x30:
			w := binary.LittleEndian.Uint32(p)
			programmingVoltage := d.regs[0x37]&0x80 != 0
			if d.regs[0xfc] == 0x13 {
				programmingVoltage = d.regs[0x29]&1 != 0
			}
			if w&(1<<31) != 0 || d.regs[0x35]&3 != 0 || programmingVoltage {
				d.t.Fatal("eFuse command is not a Wi-Fi read")
			}
			addr := int(w >> 8 & 0x3ff)
			binary.LittleEndian.PutUint32(d.regs[0x30:], w|1<<31|uint32(d.otp[addr]))
			d.readFuse++
		case 5:
			if p[0]&3 != 0 {
				if p[0]&2 != 0 {
					d.regs[0x100] = 0xea
					d.regs[0x80], d.regs[0x81] = 0, 0
					d.powerDown++
				} else {
					d.regs[0x100] = 0
				}
				d.regs[5] &^= 3
			}
		case 0x208:
			d.regs[reg] &^= 1 // auto LLT completes
		case 0xc90, 0xe90:
			word := binary.LittleEndian.Uint32(p)
			off := 0x2800 + 2*(int(reg)-0xc90) + 4*int(word>>20)
			binary.LittleEndian.PutUint32(d.regs[off:], word&0xfffff)
		case 0x1700:
			d.regs[0x1703] |= 0x20
		case 0x204:
			d.regs[0x205] &^= 0x80 // beacon-valid is W1C
		case 0x1208:
			ctrl := binary.LittleEndian.Uint32(p)
			if ctrl&(1<<31) != 0 {
				src := binary.LittleEndian.Uint32(d.regs[0x1200:])
				dest := binary.LittleEndian.Uint32(d.regs[0x1204:])
				segments := [...]segment{d.fw.dmem, d.fw.imem, d.fw.emem}
				if d.segment >= len(segments) {
					d.t.Fatal("unexpected extra DMA transfer")
				}
				seg := segments[d.segment]
				n := int(ctrl & 0x3ffff)
				if len(seg.data) == 0 || src != 0x18780030 || dest != seg.addr+uint32(d.offs) || n != min(4096, len(seg.data)-d.offs) || ctrl&(1<<29) == 0 || (ctrl&(1<<24) != 0) != (d.offs != 0) {
					d.t.Fatalf("bad DDMA src=%#x dest=%#x ctrl=%#x", src, dest, ctrl)
				}
				if len(d.page) < 48+n || !bytes.Equal(seg.data[d.offs:d.offs+n], d.page[48:48+n]) {
					d.t.Fatal("bad reserved page")
				}
				d.offs += n
				if d.offs == len(seg.data) {
					d.offs = 0
					d.segment++
				}
				d.regs[0x120b] &^= 0x80
				if d.checksumFault {
					d.regs[0x120b] |= 8
				}
			}
		case 3:
			if p[0]&4 != 0 && binary.LittleEndian.Uint16(d.regs[0x80:]) == 0x4078 {
				want := 2
				if len(d.fw.emem.data) != 0 {
					want++
				}
				if d.segment != want {
					d.t.Fatal("started CPU with incomplete image")
				}
				d.regs[0x81] = 0xc0
				d.ready++
			}
		}
	} else {
		copy(p, d.regs[reg:])
	}
	if reg <= 0xff || reg >= 0x1000 && reg <= 0x10ff {
		d.confirm, d.confirmByte = true, p[0]
	}
	return nil
}
func (d *radio8822B) send(ctx context.Context, p []byte) error {
	d.t.Helper()
	if d.usbFault {
		return errors.New("bulk OUT failed")
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(p) < 48 || int(binary.LittleEndian.Uint16(p)) != len(p)-48 || p[2] != 48 || p[5] != 0x10 || len(p)%512 == 0 {
		d.t.Fatal("invalid firmware reserved-page envelope")
	}
	if d.pages == 0 {
		golden, _ := hex.DecodeString("001030000010000000000000000000000000000000000000000000003000000000000000000000000000000000000000")
		if !bytes.Equal(p[:48], golden) {
			d.t.Fatalf("first firmware descriptor %x", p[:48])
		}
	}
	d.page = bytes.Clone(p)
	d.pages++
	d.regs[0x205] |= 0x80
	return nil
}

func Test8822BUBoot(t *testing.T) {
	if len(ids8822B) != 36 || !Matches8822BU(0x2357, 0x0138) || Matches8822BU(0x0bda, 0x8812) {
		t.Fatal("unexpected RTL8822BU USB IDs")
	}
	for _, warm := range []bool{false, true} {
		d := testRadio(t)
		if warm {
			d.regs[0x100], d.regs[0x80], d.regs[0x81] = 0, 0x78, 0xc0
		}
		board, err := boot8822B(context.Background(), d.bus(), d.fw, d.send, false)
		if err != nil {
			t.Fatal(err)
		}
		if board.Cut != 3 || board.ROM != 2 || board.RFE != 3 || board.CrystalCap != 0x2a || board.MAC.String() != "02:11:22:33:44:55" {
			t.Fatalf("unexpected board %s %d %d %d %d", board.MAC, board.Cut, board.ROM, board.RFE, board.CrystalCap)
		}
		off := 1
		if warm {
			off++
		}
		if d.readFuse != 1024 || d.confirm || d.ready != 1 || d.pages != 40 || d.powerDown != off || d.regs[0x100] != 0xea || !bytes.Equal(d.regs[0xff0c:0xff0f], []byte{0x81, 0x41, 0xa8}) {
			t.Fatalf("eFuse=%d pages=%d ready=%d off=%d", d.readFuse, d.pages, d.ready, d.powerDown)
		}
	}
}

func TestFirmwareFailures(t *testing.T) {
	for _, fault := range []string{"checksum", "bulk"} {
		d := testRadio(t)
		d.checksumFault, d.usbFault = fault == "checksum", fault == "bulk"
		if _, err := boot8822B(context.Background(), d.bus(), d.fw, d.send, false); err == nil || d.ready != 0 || d.powerDown != 1 {
			t.Fatalf("fault %s: err=%v ready=%d off=%d", fault, err, d.ready, d.powerDown)
		}
	}
	d := testRadio(t)
	d.regs[0xfc] = 9
	if _, err := boot8822B(context.Background(), d.bus(), d.fw, d.send, false); err == nil || d.readFuse != 0 || d.pages != 0 || d.powerDown != 0 {
		t.Fatal("wrong silicon reached power or eFuse")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Inspect8822BU(ctx, d.bus()); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestFirmwareLayout(t *testing.T) {
	d := testRadio(t)
	if d.fw.major != 30 || d.fw.minor != 20 || len(d.fw.dmem.data) != 11216 || len(d.fw.imem.data) != 149960 {
		t.Fatal("reference image mismatch")
	}
	for _, off := range []int{0, 24, 32, 36, 48, 60} {
		im := bytes.Clone(nic8822B)
		im[off] ^= 0x10
		if _, err := parse8822B(im); err == nil {
			t.Errorf("accepted changed header at %d", off)
		}
	}
	for _, n := range []int{0, 63, 65, len(nic8822B) - 1} {
		if _, err := parse8822B(nic8822B[:n]); err == nil {
			t.Errorf("accepted truncated firmware at %d", n)
		}
	}
	p := firmwarePage(make([]byte, 464))
	if len(p) != 513 || binary.LittleEndian.Uint16(p) != 465 {
		t.Fatal("exact USB packet lacked transport padding")
	}
}

func TestEEPROMBounds(t *testing.T) {
	for _, bad := range [][]byte{{0x0f}, {0xe, 0x29}, {0xef, 0xfe, 1, 2}} {
		if _, err := decodeEEPROM(bad, 768); err == nil {
			t.Errorf("accepted %x", bad)
		}
	}
	m, err := decodeEEPROM([]byte{0xe, 0, 1, 0xe, 2, 3, 0xff, 1, 2}, 768)
	if err != nil || !bytes.Equal(m[:2], []byte{2, 3}) {
		t.Fatal("last programmed word should win")
	}
}

func TestReceiveAggregate(t *testing.T) {
	hdr := func(flags uint32, status byte) []byte {
		buf := make([]byte, 48)
		binary.LittleEndian.PutUint32(buf, flags|9|1<<16|1<<24|1<<26)
		buf[11], buf[12] = status, 4
		copy(buf[24:], []byte{1, 130, 35}) // OFDM, discard impossible path A sample
		copy(buf[33:], "frameFCS!")
		return buf
	}
	data := append(hdr(1<<14, 0), hdr(0, 0x10)...)
	data = append(data, hdr(1<<15, 0)...)
	data = append(data, hdr(0, 0)...)
	data = append(data, hdr(0, 0)[:40]...)
	frames := slices.Collect(decode8822B(data, 5180))
	clear(data)
	if len(frames) != 1 || string(frames[0].MPDU) != "frame" || frames[0].Freq != 5180 || frames[0].RSSI != -75 || frames[0].Rate != 12 {
		t.Fatal(frames)
	}
	for _, s := range []struct {
		p    []byte
		want int8
	}{{nil, -128}, {[]byte{3, 10}, -128}, {[]byte{0, 43}, -67}, {[]byte{2, 130, 140}, -110}, {[]byte{2, 254, 253}, -112}} {
		if got := signal8822B(s.p); got != s.want {
			t.Errorf("%x: got %d want %d", s.p, got, s.want)
		}
	}
}
