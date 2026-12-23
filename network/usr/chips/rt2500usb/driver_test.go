package rt2500usb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type chip struct {
	usb   usr.USB
	regs  map[uint16]uint16
	rom   [110]byte
	bbp   [128]byte
	rf    []uint32
	wake  int
	setup [][2]uint16
	tx    [][]byte
}

type txSink struct{ e *chip }

func (w txSink) Write(p []byte) (int, error) {
	w.e.tx = append(w.e.tx, bytes.Clone(p))
	return len(p), nil
}

func emulate(t *testing.T, rf uint16) *chip {
	t.Helper()
	e := &chip{regs: map[uint16]uint16{0x0400: 3}}
	for i := range e.rom {
		e.rom[i] = 0xff
	}
	copy(e.rom[4:10], []byte{2, 0xaa, 0xbb, 0xcc, 0xdd, 0xee})
	put := func(word int, v uint16) { binary.LittleEndian.PutUint16(e.rom[2*word:], v) }
	put(11, rf<<11|2<<4)
	put(14, 0x3509)
	put(0x34, 0x123b)
	e.bbp[0] = 0x14
	e.usb.ControlIn = func(req uint8, val, idx uint16, data []byte) error {
		if val != 0 {
			t.Fatalf("unexpected IN value %#x", val)
		}
		switch req {
		case 7:
			if len(data) != 2 {
				t.Fatal("wrong register width")
			}
			binary.LittleEndian.PutUint16(data, e.regs[idx])
		case 9:
			if idx != 0 || len(data) != 110 {
				t.Fatal("expected single EEPROM stream")
			}
			copy(data, e.rom[:])
		default:
			t.Fatalf("unexpected IN request %#x", req)
		}
		return nil
	}
	e.usb.ControlOut = func(req uint8, val, idx uint16, data []byte) error {
		if req == 1 || req == 2 {
			if len(data) != 0 {
				t.Fatal("unexpected command payload")
			}
			e.setup = append(e.setup, [2]uint16{val, idx})
			return nil
		}
		if req != 6 || val != 0 || len(data) != 2 {
			t.Fatalf("unexpected write %d/%x", req, idx)
		}
		v := binary.LittleEndian.Uint16(data)
		switch idx {
		case 0x422:
			if v&1 != 0 {
				e.wake++
				if e.wake >= 2 {
					v |= 0x1e0
				}
			}
		case 0x4ce:
			reg := byte(v>>8) & 0x7f
			if v&0x8000 != 0 {
				v = v&0xff00 | uint16(e.bbp[reg])
			} else {
				e.bbp[reg] = byte(v)
			}
		case 0x4d4:
			if v&0xff00 != 0x9400 {
				t.Fatalf("bad RF width or strobe %#x", v)
			}
			if e.regs[0x444]&1 == 0 {
				t.Fatal("RF change with RX enabled")
			}
			e.rf = append(e.rf, uint32(v&0xff)<<16|uint32(e.regs[0x4d2]))
			v &^= 0x8000
		}
		e.regs[idx] = v
		return nil
	}
	return e
}

func receiver(t *testing.T, e *chip) *driver {
	t.Helper()
	p, ok := usr.Lookup(0x0411, 0x008b)
	if !ok || p.Info.NeedsFirmware || p.Info.ReceiveOnly {
		t.Fatal("reference adapter missing")
	}
	d := p.New().(*driver)
	if err := d.Prepare(t.Context(), &e.usb, nil); err != nil {
		t.Fatal(err)
	}
	d.openTX = func(*usr.USB) (bulkWrite, error) { return txSink{e}, nil }
	return d
}

func sample() []byte {
	// 25-byte MPDU + 4-byte FCS + a USB pad byte, then the 16-byte descriptor.
	b := make([]byte, 46)
	b[0] = 0x80
	b[24] = 0xa5
	copy(b[25:30], []byte{0xde, 0xad, 0xbe, 0xef, 0xc7})
	binary.LittleEndian.PutUint32(b[30:], 29<<16)
	b[34], b[35] = 75, 110
	return b
}

func TestNintendoCapture(t *testing.T) {
	e := emulate(t, 5)
	d := receiver(t, e)
	if d.MAC().String() != "02:aa:bb:cc:dd:ee" || len(d.Channels()) != 14 {
		t.Fatal("factory identity or channel list")
	}
	reads := make(chan chan []byte)
	d.openRX = func(*usr.USB) (bulkRead, error) {
		return func(ctx context.Context, buf []byte) (int, error) {
			reply := make(chan []byte)
			select {
			case reads <- reply:
			case <-ctx.Done():
				return 0, ctx.Err()
			}
			select {
			case b := <-reply:
				if b == nil {
					return 0, io.EOF
				}
				return copy(buf, b), nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}, nil
	}
	if err := d.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if !slices.Equal(e.setup, [][2]uint16{{4, 1}, {0xf0, 0x308}}) || e.wake != 2 || e.bbp[17] != 0x3b || e.bbp[24] != 0x40 || e.bbp[53] != 9 || e.bbp[14]&7 != 2 || e.regs[0x444] != 0x46 {
		t.Fatal("incorrect cold boot, antenna, AGC or monitor filter")
	}
	want := []uint32{0x8aa, 0xe1b, 0x22010, 0x89a, 0x60111, 0xe1b}
	if !slices.Equal(e.rf, want) {
		t.Fatalf("channel 1 pre-tune/PLL %#x", e.rf)
	}
	pending := <-reads
	if err := d.SetChannel(14, true); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(e.rf[len(want):], []uint32{0x906, 0xe23, 0x22010, 0x8b6, 0x60111, 0xe23}) {
		t.Fatalf("channel 14 PLL %#x", e.rf)
	}
	pending <- sample()
	pending = <-reads
	select {
	case <-d.Frames():
		t.Fatal("frame spans channel hop")
	default:
	}
	pending <- sample()
	f := <-d.Frames()
	if f.Freq != 2484 || f.RSSI != -45 || f.Rate != 22 || !bytes.Equal(f.MPDU, sample()[:25]) {
		t.Fatalf("bad RX %+v", f)
	}
	if err := d.SetChannel(36, true); err == nil || *d.tuned.Load() != 14 {
		t.Fatal("invalid channel changed radio")
	}
	mpdu := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 2, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0, 0}
	if err := d.InjectFrame(mpdu); err != nil {
		t.Fatal(err)
	}
	if len(e.tx) != 1 || len(e.tx[0]) != txDescSize+len(mpdu) {
		t.Fatalf("bad TX length %d", len(e.tx))
	}
	w0 := binary.LittleEndian.Uint32(e.tx[0][:4])
	if w0&txWord0NewSeq == 0 || (w0>>16)&0xfff != uint32(len(mpdu)) || w0&txWord0ACK != 0 {
		t.Fatalf("bad TX word0 %#08x", w0)
	}
	if w1 := binary.LittleEndian.Uint32(e.tx[0][4:8]); w1 != txWord1AIFS|txWord1CWMin|txWord1CWMax {
		t.Fatalf("bad TX word1 %#08x", w1)
	}
	if w2 := binary.LittleEndian.Uint32(e.tx[0][8:12]); w2&0xff != txPLCPCCK1 || (w2>>8)&0xff != txService {
		t.Fatalf("bad TX PLCP %#08x", w2)
	}
	if !bytes.Equal(e.tx[0][txDescSize:], mpdu) {
		t.Fatalf("TX payload mismatch: %x", e.tx[0])
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty frame")
	}
	if e.regs[0x404] != 0xaa02 || e.regs[0x406] != 0xccbb || e.regs[0x408] != 0xeedd || e.regs[0x442]&0x8000 == 0 {
		t.Fatalf("MAC/auto-sequence registers %#x %#x %#x %#x", e.regs[0x404], e.regs[0x406], e.regs[0x408], e.regs[0x442])
	}
	pending = <-reads
	pending <- nil
	<-d.Disconnected()
	if _, ok := <-d.Frames(); ok {
		t.Fatal("capture stream remained open after unplug")
	}
	if err := d.Close(); err != nil || e.regs[0x444] != 0x47 {
		t.Fatalf("close: %v", err)
	}
	// The next owner can reopen a chip left with HOST_READY set.
	again := receiver(t, e)
	again.openRX = d.openRX
	if err := again.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := again.Close(); err != nil || e.regs[0x444] != 0x47 {
		t.Fatalf("warm close: %v", err)
	}
}

func TestRFVariants(t *testing.T) {
	for _, tc := range []struct {
		id     uint16
		last   uint32
		writes int
	}{
		{0, 0x101, 3}, {1, 0xa03, 4}, {2, 0xa03, 4}, {3, 0xa03, 4}, {5, 0xe23, 6}, {16, 0xa1b, 4},
	} {
		e := emulate(t, tc.id)
		d := receiver(t, e)
		if err := d.board.tune(registers{t.Context(), &e.usb}, 14); err != nil {
			t.Fatal(err)
		}
		if len(e.rf) != tc.writes || e.rf[len(e.rf)-1] != tc.last {
			t.Errorf("RF %#x channel 14 wrote %#x", tc.id, e.rf)
		}
	}
}

func TestRT2570FailureHandling(t *testing.T) {
	e := emulate(t, 5)
	d := receiver(t, e)
	errBusy := errors.New("USB disconnected on RF latch")
	orig := e.usb.ControlOut
	fail := true
	e.usb.ControlOut = func(req uint8, v, idx uint16, b []byte) error {
		if idx == 0x4d4 {
			return errBusy
		}
		if idx == 0x444 && fail {
			fail = false
			return gousb.ErrorPipe
		}
		return orig(req, v, idx, b)
	}
	d.openRX = func(*usr.USB) (bulkRead, error) {
		return func(context.Context, []byte) (int, error) { t.Fatal("RX started after failed RF tune"); return 0, nil }, nil
	}
	if err := d.Open(t.Context()); !errors.Is(err, errBusy) || d.tuned.Load() != nil || e.regs[0x444] != 0x47 || fail {
		t.Fatalf("partial bring-up: %v", err)
	}
	unknown := emulate(t, 7)
	if err := new(driver).Prepare(t.Context(), &unknown.usb, nil); err == nil {
		t.Fatal("accepted an unknown RF")
	}
	e.regs[0x400] = 0x3070
	if err := new(driver).Prepare(t.Context(), &e.usb, nil); err == nil {
		t.Fatal("accepted different MAC silicon")
	}
}

func TestTrailingDescriptor(t *testing.T) {
	b := sample()
	d := b[len(b)-16:]
	binary.LittleEndian.PutUint32(d, 29<<16|0x40)
	d[5] = 0xc
	f, ok := decode(b, 1, 120)
	if !ok || f.Rate != 108 {
		t.Fatal("bad OFDM rate")
	}
	b[0] = 0
	if f.MPDU[0] != 0x80 {
		t.Fatal("returned borrowed buffer")
	}
	for _, flags := range []uint32{29<<16 | 0x20, 29<<16 | 0x80, 31 << 16, 0, 3 << 16} {
		binary.LittleEndian.PutUint32(d, flags)
		if _, ok := decode(b, 1, 120); ok {
			t.Fatalf("accepted malformed RX %#x", flags)
		}
	}
}

func TestRT2500TXFrameBuilder(t *testing.T) {
	frame := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	buf, err := buildTXFrame(frame, 64)
	if err != nil {
		t.Fatal(err)
	}
	if len(buf) != txDescSize+len(frame) || !bytes.Equal(buf[txDescSize:], frame) {
		t.Fatalf("unexpected frame layout %d", len(buf))
	}
	if w0 := binary.LittleEndian.Uint32(buf); w0&txWord0ACK == 0 {
		t.Fatalf("unicast frame missing ACK request: %#x", w0)
	}
	// The transfer must avoid an exact USB packet-size multiple, adding 2 bytes.
	long := make([]byte, 44)
	copy(long, frame)
	buf, err = buildTXFrame(long, 64)
	if err != nil || len(buf) != txDescSize+44+2 {
		t.Fatalf("packet-boundary padding: len=%d err=%v", len(buf), err)
	}
	// Odd frame length rounds up to 2 bytes.
	odd := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0}
	buf, err = buildTXFrame(odd, 0)
	if err != nil || len(buf) != txDescSize+len(odd)+1 {
		t.Fatalf("odd padding: len=%d err=%v", len(buf), err)
	}
	buf, err = buildTXFrame(make([]byte, 4095), 64)
	if err == nil {
		t.Fatalf("accepted oversized frame: %d", len(buf))
	}
	if _, err := buildTXFrame(nil, 64); err == nil {
		t.Fatal("accepted empty frame")
	}
	e := emulate(t, 5)
	d := receiver(t, e)
	if err := d.InjectFrame(frame); err == nil {
		t.Fatal("transmit before open")
	}
}
