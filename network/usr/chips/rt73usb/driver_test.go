package rt73usb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type fakeBus struct {
	usb        usr.USB
	regs       map[uint16]uint32
	eeprom     [eepromSize]byte
	bbp        map[byte]byte
	rf         [][]uint32
	fw         []byte
	modes      []uint16
	lastRead   byte
	writeError error
}

type txSink struct {
	writes [][]byte
	err    error
	short  bool
}

func (s *txSink) Write(p []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	s.writes = append(s.writes, bytes.Clone(p))
	if s.short {
		return len(p) - 1, nil
	}
	return len(p), nil
}

func newFakeBus() *fakeBus {
	f := &fakeBus{regs: map[uint16]uint32{macCSR0: 0x2573<<4 | 2}, bbp: map[byte]byte{0: 1}}
	for i := range f.eeprom {
		f.eeprom[i] = 0xff
	}
	copy(f.eeprom[2*eepromMACWord:], []byte{2, 1, 2, 3, 4, 5})
	binary.LittleEndian.PutUint16(f.eeprom[2*eepromAntenna:], rf5226<<eepromAntRFShift)
	binary.LittleEndian.PutUint16(f.eeprom[2*eepromFreq:], 3)
	f.usb.ControlIn = func(req byte, value, index uint16, p []byte) error {
		switch req {
		case usbMultiRead:
			binary.LittleEndian.PutUint32(p, f.regs[index])
			if index == phyCSR3 {
				stored := f.regs[phyCSR3]
				if stored&phyCSR3ReadControl != 0 {
					reg := byte((stored & phyCSR3RegNum) >> 8)
					binary.LittleEndian.PutUint32(p, stored&^phyCSR3Value|uint32(f.bbp[reg])&phyCSR3Value)
				}
			}
			if index == phyCSR4 {
				binary.LittleEndian.PutUint32(p, f.regs[index]&^phyCSR4Busy)
			}
		case usbEEPROMRead:
			copy(p, f.eeprom[:])
		default:
			return errors.New("bad read request")
		}
		return nil
	}
	f.usb.ControlOut = func(req byte, value, index uint16, p []byte) error {
		if f.writeError != nil {
			err := f.writeError
			f.writeError = nil
			return err
		}
		switch req {
		case usbMultiWrite:
			if index >= firmwareImageBase && index < firmwareImageBase+0x200 {
				f.fw = append(f.fw, p...)
				return nil
			}
			v := binary.LittleEndian.Uint32(p)
			if index == phyCSR3 {
				reg := byte(v & phyCSR3RegNum >> 8)
				if v&phyCSR3ReadControl != 0 {
					f.lastRead = reg
				} else {
					f.bbp[reg] = byte(v & phyCSR3Value)
				}
				f.regs[index] = v &^ phyCSR3Busy
				return nil
			}
			if index == phyCSR4 {
				f.rf = append(f.rf, []uint32{v & phyCSR4Value})
				f.regs[index] = v &^ phyCSR4Busy
				return nil
			}
			f.regs[index] = v
		case usbDeviceMode:
			f.modes = append(f.modes, index)
			if index == usbModeFunction {
				f.regs[macCSR0] = 0x2573<<4 | 2
			}
		default:
			return errors.New("bad write request")
		}
		return nil
	}
	return f
}

func (f *fakeBus) eepromSet(word int, value uint16) {
	binary.LittleEndian.PutUint16(f.eeprom[2*word:], value)
}

func TestRT73TXDescriptor(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	unicast := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, tc := range []struct {
		frame []byte
		ch    int
		ack   uint32
		ofdm  uint32
		sig   uint32
	}{
		{mgmt, 1, 0, 0, 0x00},
		{unicast, 1, 1 << 3, 0, 0x00},
		{mgmt, 36, 0, 1 << 5, 0x0b},
		{unicast, 36, 1 << 3, 1 << 5, 0x0b},
	} {
		buf, err := buildTXFrame(tc.frame, tc.ch, 64)
		if err != nil {
			t.Fatal(err)
		}
		total := (txDescSize + len(tc.frame) + 3) &^ 3
		if len(buf) != total || !bytes.Equal(buf[txDescSize:txDescSize+len(tc.frame)], tc.frame) {
			t.Fatalf("layout %d", len(buf))
		}
		w0 := binary.LittleEndian.Uint32(buf)
		if w0&(1<<1) == 0 || w0&(1<<3) != tc.ack || w0&(1<<5) != tc.ofdm || w0>>16 != uint32(len(tc.frame)) {
			t.Fatalf("word0 %#08x", w0)
		}
		w1 := binary.LittleEndian.Uint32(buf[4:])
		if w1&0xf != 2 || (w1>>4)&0xf != 2 || (w1>>8)&0xf != 5 || (w1>>12)&0xf != 10 || w1&(1<<28) == 0 {
			t.Fatalf("word1 %#08x", w1)
		}
		w2 := binary.LittleEndian.Uint32(buf[8:])
		if w2&0xff != tc.sig || (w2>>8)&0xff != 0x04 {
			t.Fatalf("word2 %#08x", w2)
		}
		if binary.LittleEndian.Uint32(buf[20:])&(1<<24) == 0 {
			t.Fatal("missing DMA completed flag")
		}
	}
	// Exact packet-size boundary receives an extra 4 bytes.
	boundary := txDescSize + 24
	buf, err := buildTXFrame(unicast, 1, boundary)
	if err != nil || len(buf) != boundary+4 || len(buf)%4 != 0 {
		t.Fatalf("boundary padding: %d %v", len(buf), err)
	}
	if _, err := buildTXFrame(nil, 1, 64); err == nil {
		t.Fatal("accepted empty frame")
	}
	if _, err := buildTXFrame(make([]byte, txMaxFrame+1), 1, 64); err == nil {
		t.Fatal("accepted oversized frame")
	}
}

func TestRT73RXDecoder(t *testing.T) {
	frame := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0, 1, 2, 3, 4}
	record := make([]byte, 24+len(frame))
	w0 := uint32(len(frame))<<16 | 0x80 // OFDM, valid payload
	w1 := uint32(0x0b) | uint32(30)<<8 | uint32(2)<<13
	binary.LittleEndian.PutUint32(record, w0)
	binary.LittleEndian.PutUint32(record[4:], w1)
	copy(record[24:], frame)
	f, ok := decodeRX(record, 2412, 0)
	if !ok || !bytes.Equal(f.MPDU, frame[:len(frame)-4]) || f.Rate != 6 || f.Freq != 2412 || f.BadFCS {
		t.Fatalf("decoded %+v ok=%v", f, ok)
	}
	// CCK rate and CRC error.
	w0 = uint32(len(frame))<<16 | 0x40
	w1 = 110 | uint32(20)<<8 | uint32(1)<<13
	binary.LittleEndian.PutUint32(record, w0)
	binary.LittleEndian.PutUint32(record[4:], w1)
	f, ok = decodeRX(record, 2412, 0)
	if !ok || f.Rate != 11 || !f.BadFCS || f.RSSI != int8(40-(64)) {
		t.Fatalf("cck decode %+v ok=%v", f, ok)
	}
	// Truncated, dropped, and zero-length records are rejected.
	if _, ok := decodeRX(record[:23], 2412, 0); ok {
		t.Fatal("accepted truncated descriptor")
	}
	binary.LittleEndian.PutUint32(record, w0|2)
	if _, ok := decodeRX(record, 2412, 0); ok {
		t.Fatal("accepted dropped frame")
	}
	binary.LittleEndian.PutUint32(record, 0)
	if _, ok := decodeRX(record, 2412, 0); ok {
		t.Fatal("accepted zero-size frame")
	}
	// decodeStream walks aligned records.
	rec0 := make([]byte, (24+len(frame)+3)&^3)
	rec1 := make([]byte, (24+24+3)&^3)
	binary.LittleEndian.PutUint32(rec0, uint32(len(frame))<<16)
	binary.LittleEndian.PutUint32(rec0[4:], 0x0b|uint32(30)<<8|uint32(2)<<13)
	copy(rec0[24:], frame)
	binary.LittleEndian.PutUint32(rec1, 2|24<<16) // dropped record skipped
	stream := slices.Concat(rec1, rec0)
	got := slices.Collect(decodeStream(stream, 2412, 0))
	if len(got) != 1 || !bytes.Equal(got[0].MPDU, frame[:len(frame)-4]) {
		t.Fatalf("stream %+v", got)
	}
}

func TestRT73Driver(t *testing.T) {
	dir := t.TempDir()
	fw := bytes.Repeat([]byte{0xa5}, 140)
	if err := os.WriteFile(filepath.Join(dir, "rt73.bin"), fw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", dir)
	f := newFakeBus()
	dev, ok := usr.Lookup(0x148f, 0x2573)
	if !ok || dev.Info.ReceiveOnly || !dev.Info.NeedsFirmware || dev.Info.FirmwareName != "rt73.bin" {
		t.Fatalf("profile %+v", dev)
	}
	d := dev.New().(*driver)
	var in chan []byte = make(chan []byte, 4)
	in <- make([]byte, 24) // filtered before any tuned channel
	d.openRX = func(*usr.USB) (bulkRead, error) {
		return func(ctx context.Context, p []byte) (int, error) {
			select {
			case b := <-in:
				return copy(p, b), nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}, nil
	}
	sink := &txSink{}
	d.openTX = func(*usr.USB) (bulkWrite, error) { return sink, nil }
	ctx := context.Background()
	if err := d.Prepare(ctx, &f.usb, nil); err != nil {
		t.Fatal(err)
	}
	if d.MAC().String() != "02:01:02:03:04:05" || !slices.Equal(d.Channels(), []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}) {
		t.Fatalf("board %+v", d.board)
	}
	if err := d.InjectFrame([]byte{0x80}); err == nil {
		t.Fatal("transmit before open")
	}
	if err := d.Open(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if !bytes.Equal(f.fw, fw) || !slices.Equal(f.modes, []uint16{usbModeFirmware, usbModeFunction, usbModeWakeup}) {
		t.Fatalf("firmware upload / modes %d %v", len(f.fw), f.modes)
	}
	if f.regs[0x3008] != binary.LittleEndian.Uint32(d.MAC()) || f.regs[0x300c]&0xffff != uint32(binary.LittleEndian.Uint16(d.MAC()[4:])) {
		t.Fatal("MAC registers not programmed")
	}
	if f.bbp[3]&1 == 0 || f.bbp[94] != 6 || len(f.rf) != 12 || f.regs[txrxCSR0]&txrxCSR0DisableRX != 0 {
		t.Fatalf("BBP/RF/TX config bbp3=%x bbp94=%x rf=%d csr0=%x", f.bbp[3], f.bbp[94], len(f.rf), f.regs[txrxCSR0])
	}
	// In-band TX descriptor and payload.
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if len(sink.writes) != 1 || len(sink.writes[0]) != 48 || !bytes.Equal(sink.writes[0][24:], mgmt) {
		t.Fatalf("TX writes %d", len(sink.writes))
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX")
	}
	sink.err = errors.New("failed")
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("lost TX error")
	}
	sink.err = nil
	sink.short = true
	if err := d.InjectFrame(mgmt); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
	sink.short = false
	// Received frame is delivered with tuned frequency.
	frame := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	rec := make([]byte, 24+len(frame))
	binary.LittleEndian.PutUint32(rec, uint32(len(frame))<<16)
	binary.LittleEndian.PutUint32(rec[4:], 0x0b|uint32(30)<<8|uint32(2)<<13)
	copy(rec[24:], frame)
	in <- rec
	select {
	case got := <-d.Frames():
		if got.Freq != 2412 || !bytes.Equal(got.MPDU, frame[:len(frame)-4]) {
			t.Fatalf("frame %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("missing received frame")
	}
	if err := d.SetChannel(15, false); err == nil {
		t.Fatal("accepted invalid channel")
	}
	rfBefore := len(f.rf)
	if err := d.SetChannel(11, false); err != nil {
		t.Fatal(err)
	}
	if len(f.rf) != rfBefore+12 {
		t.Fatalf("tune RF writes %d", len(f.rf)-rfBefore)
	}
	if err := d.Close(); err != nil || f.regs[txrxCSR0]&txrxCSR0DisableRX == 0 {
		t.Fatalf("close %v CSRs %x", err, f.regs[txrxCSR0])
	}
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit after close")
	}
	// Open error paths: missing firmware, bad firmware write, bad EEPROM/RF ID.
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(dir, "absent"))
	d2 := dev.New().(*driver)
	if err := d2.Prepare(ctx, &f.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := d2.Open(ctx); err == nil {
		t.Fatal("opened without firmware")
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", dir)
	f.writeError = errors.New("usb write failed")
	if err := d2.Open(ctx); err == nil {
		t.Fatal("ignored firmware write failure")
	}
	bad := newFakeBus()
	bad.regs[macCSR0] = 0x1234<<4 | 2
	if err := (&driver{}).Prepare(ctx, &bad.usb, nil); err == nil {
		t.Fatal("accepted wrong chip ID")
	}
	bad = newFakeBus()
	bad.eepromSet(eepromAntenna, 7<<eepromAntRFShift)
	if err := (&driver{}).Prepare(ctx, &bad.usb, nil); err == nil {
		t.Fatal("accepted wrong RF")
	}
	bad = newFakeBus()
	copy(bad.eeprom[4:10], make([]byte, 6))
	if err := (&driver{}).Prepare(ctx, &bad.usb, nil); err == nil {
		t.Fatal("accepted zero MAC")
	}
	bad = newFakeBus()
	bad.regs[macCSR0] = 0x2573 << 4 // zero revision
	if err := (&driver{}).Prepare(ctx, &bad.usb, nil); err == nil {
		t.Fatal("accepted zero revision")
	}
	// Alternate RF tables.
	for _, rf := range []uint16{rf2528, rf5225, rf2527} {
		fb := newFakeBus()
		fb.eepromSet(eepromAntenna, rf<<eepromAntRFShift)
		d3 := dev.New().(*driver)
		d3.openRX = d.openRX
		d3.openTX = d.openTX
		if err := d3.Prepare(ctx, &fb.usb, nil); err != nil {
			t.Fatal(err)
		}
		if err := d3.Open(ctx); err != nil {
			t.Fatal(err)
		}
		if len(fb.rf) != 12 || (fb.regs[phyCSR1]>>16)&1 != map[bool]uint32{true: 1, false: 0}[rf == rf5225 || rf == rf2527] {
			t.Fatalf("RF %x init writes %d phy1=%x", rf, len(fb.rf), fb.regs[phyCSR1])
		}
		_ = d3.Close()
	}
}
