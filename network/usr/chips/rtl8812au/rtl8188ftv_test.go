package rtl8812au

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func fixture88F() *fixture8188 {
	f := new8188(1)
	f.expected, f.resetMask = nicImage88F[32:], 1
	f.usb.Intf = &gousb.Interface{Setting: gousb.InterfaceSetting{Endpoints: map[gousb.EndpointAddress]gousb.EndpointDesc{
		0x81: {TransferType: gousb.TransferTypeBulk, MaxPacketSize: 512},
		2:    {TransferType: gousb.TransferTypeBulk, MaxPacketSize: 512},
		3:    {TransferType: gousb.TransferTypeBulk, MaxPacketSize: 512},
	}}}
	binary.LittleEndian.PutUint32(f.reg[0xf0:], 1<<18|1<<12)
	f.reg[0x35] = 0x0b // start on the wrong eFuse bank, with the SMIC programming bit set
	write := f.usb.ControlOut
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		if reg == 0x33 && f.reg[0x35]&0xb != 0 {
			return errors.New("wrong eFuse bank or voltage")
		}
		if err := write(req, reg, idx, p); err != nil {
			return err
		}
		switch reg {
		case 5:
			f.reg[5] &^= 2
		case 0x224:
			f.reg[0x226] &^= 1
		case 0xe48: // stable, nonzero internal-loopback measurements
			binary.LittleEndian.PutUint32(f.reg[0xe94:], 0x105<<16)
			binary.LittleEndian.PutUint32(f.reg[0xe9c:], 0x21<<16)
			binary.LittleEndian.PutUint32(f.reg[0xea4:], 0x100<<16)
			binary.LittleEndian.PutUint32(f.reg[0xeac:], 0x85<<16)
		}
		return nil
	}
	return f
}

func Test88FMonitor(t *testing.T) {
	dev, ok := usr.Lookup(0x0bda, 0xf179)
	if len(usbIDs88F) != 1 || !ok || dev.Info.ReceiveOnly || !slices.Equal(dev.Info.Bands, []int{2}) {
		t.Fatal("invalid USB profile")
	}
	if fmt.Sprintf("%x", sha256.Sum256(nicImage88F)) != "e6189d6d7032b83f0ed4284629c43db66262449a866f33fd329e611239f62e1f" {
		t.Fatal("88F firmware changed")
	}
	d := dev.New().(*driver)
	f := fixture88F()
	d.openRX = func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }
	d.openTX = nil
	t.Cleanup(func() { _ = d.Close() })
	ctx := context.Background()
	for run := range 2 {
		if err := d.Prepare(ctx, &f.usb, nil); err != nil {
			t.Fatal(err)
		}
		if d.board.CrystalCap != 0x37 || d.board.Cut != 1 || !bytes.Equal(d.MAC(), []byte{2, 1, 2, 3, 4, 5}) || f.directReads == 0 || f.reg[0xcf] != 0 {
			t.Fatalf("board %v", d.board)
		}
		f.interruptAt = 196
		if err := d.Open(ctx); err != nil {
			t.Fatal(err)
		}
		waitFor(t, f.reads)
		if !bytes.Equal(f.ram[:len(f.expected)], f.expected) || f.reg[0x80]&0xc6 != 0xc6 || f.reg[0x27] != 0x35 || f.reg[R92C_PBP] != 0x22 || f.reg[0x290]&0x3e != 0x1e || f.reg[0x6a5] != 0xff {
			t.Fatal("invalid firmware, USB burst or receiver configuration")
		}
		if binary.LittleEndian.Uint16(f.reg[0xc14:]) != 0x1500 || f.reg[0xca3]>>4 != 2 || f.rf[0][0x51] != 0xe8231 {
			t.Fatalf("RX I/Q or RF table missing: %x %x RF51=%x", f.reg[0xc14:0xc16], f.reg[0xca3], f.rf[0][0x51])
		}
		if f.reg[0x424] != 0xf8 || binary.LittleEndian.Uint16(f.reg[0x116:]) != 0x3f7f || binary.LittleEndian.Uint32(f.reg[0x200:]) != 0x80e9000c {
			t.Fatal("incorrect queue geometry")
		}
		if d.SetChannel(36, false) == nil || len(d.Channels()) != 14 {
			t.Fatal("invalid channels")
		}
		f.fail = 0x840
		if err := d.SetChannel(6, true); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100]&0x80 != 0 {
			t.Fatalf("failed channel transition %v", err)
		}
		// S1 antenna and a spur above the measurement threshold.
		f.reg[0x949] &^= 2
		f.reg[0x948] &^= 0x40
		binary.LittleEndian.PutUint32(f.reg[0x8b4:], 0x16)
		for _, ch := range d.Channels() {
			if err := d.SetChannel(ch, true); err != nil {
				t.Fatal(err)
			}
			notch := slices.Contains([]int{5, 6, 7, 8, 11, 13, 14}, ch)
			if f.rf[0][0x18]&0xfff != 0xc00|uint32(ch) || (f.reg[0xd2f]&0x10 != 0) != notch {
				t.Fatalf("ch%d: RF=%x notch=%x", ch, f.rf[0][0x18], f.reg[0xd2f])
			}
		}
		if binary.LittleEndian.Uint32(f.reg[0xd4c:]) != 0x180000 {
			t.Fatal("channel 14 notch")
		}
		// Discard the transfer queued before tuning, then admit a CCK frame
		// behind a firmware report in the same eight-byte-aligned aggregate.
		f.packets <- []byte{}
		waitFor(t, f.reads)
		aggregate := append(rxRecord(1, 0, true, 3), rxRecord(2, 0, false, 0)...)
		f.packets <- aggregate
		frame := waitFor(t, d.Frames())
		if frame.Freq != 2484 || frame.RSSI != -100 || !bytes.Equal(frame.MPDU, bytes.Repeat([]byte{2}, 10)) {
			t.Fatalf("bad capture %+v", frame)
		}
		waitFor(t, f.reads)
		if run == 1 {
			f.packets <- nil
			<-d.Disconnected()
		}
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
		if f.reg[0x100] != 0 || f.reg[0x80] != 0 || f.reg[5]&8 == 0 || f.reg[0xc4]&0x10 == 0 {
			t.Fatal("receiver did not suspend")
		}
	}
}

func Test88FQueueProfiles(t *testing.T) {
	for _, tc := range []struct {
		outputs, size int
		pages         uint32
		priority      uint16
		burst         byte
	}{
		{1, 64, 0x80eb000c, 0xfff0, 0x2e},
		{2, 512, 0x80e9000c, 0xfaf0, 0x1e},
		{3, 512, 0x80e7020c, 0xf5b0, 0x1e},
	} {
		f := fixture88F()
		eps := f.usb.Intf.Setting.Endpoints
		eps[0x81] = gousb.EndpointDesc{TransferType: gousb.TransferTypeBulk, MaxPacketSize: tc.size}
		delete(eps, 3)
		for ep := 1; ep <= tc.outputs; ep++ {
			eps[gousb.EndpointAddress(ep+1)] = eps[2]
		}
		r := registerIO{ctx: context.Background(), usb: &f.usb, chip: rtl8188ftv}
		r.setupQueues88F()
		if r.err != nil || binary.LittleEndian.Uint32(f.reg[R92C_RQPN:]) != tc.pages || binary.LittleEndian.Uint16(f.reg[R92C_TRXDMA_CTRL:]) != tc.priority|4 || f.reg[0x290] != tc.burst {
			t.Fatalf("%d endpoints / %d bytes: %x %x %x, %v", tc.outputs, tc.size, f.reg[R92C_RQPN:R92C_RQPN+4], f.reg[R92C_TRXDMA_CTRL:R92C_TRXDMA_CTRL+2], f.reg[0x290], r.err)
		}
	}
}

func Test88FFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*fixture8188)
	}{
		{"EEPROM", func(f *fixture8188) { f.reg[0x0a] |= 0x10 }},
		{"prototype", func(f *fixture8188) { f.reg[0xf2] |= 0x80 }},
		{"autoload", func(f *fixture8188) { f.reg[0xa] = 0 }},
		{"signature", func(f *fixture8188) { f.fuse[1] = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture88F()
			tc.change(f)
			d := driver{chip: rtl8188ftv}
			if d.Prepare(context.Background(), &f.usb, nil) == nil || d.usb != nil || f.reg[0xcf] != 0 {
				t.Fatal("invalid board admitted")
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func(*fixture8188)
	}{
		{"missing endpoint", func(f *fixture8188) { delete(f.usb.Intf.Setting.Endpoints, 0x81) }},
		{"firmware checksum", func(f *fixture8188) { f.checksum = false }},
		{"IQ calibration USB failure", func(f *fixture8188) { f.fail = 0xe48 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture88F()
			tc.change(f)
			d := driver{chip: rtl8188ftv}
			ctx := context.Background()
			if err := d.Prepare(ctx, &f.usb, nil); err != nil {
				t.Fatal(err)
			}
			if err := d.Open(ctx); err == nil || d.cancel != nil || f.reg[0x100] != 0 || f.reg[0x80] != 0 || f.reg[0xc4]&0x10 == 0 {
				t.Fatalf("failed startup did not unwind %v", err)
			}
		})
	}
}

// Independently calculated by walking wifit3's tables with cut 1 and the USB
// interface selector, serializing each emitted register and value as LE32.
func Test88FPrograms(t *testing.T) {
	hash := sha256.New()
	row := func(reg, value uint32) {
		var data [8]byte
		binary.LittleEndian.PutUint32(data[:], reg)
		binary.LittleEndian.PutUint32(data[4:], value)
		hash.Write(data[:])
	}
	for _, r := range mac88F {
		row(r.reg, r.value)
	}
	for _, r := range bb88F {
		row(r.reg, r.value)
	}
	for _, v := range agc88F {
		row(0xc78, v)
	}
	row(0xc50, 0x69553422)
	row(0xc50, 0x69553420)
	for _, r := range rf88F {
		row(r.reg, r.value)
	}
	if got := fmt.Sprintf("%x", hash.Sum(nil)); got != "7a5a1f9f5b70a4e219ce4bf9a6d508dc082a688f83ed663794b528b2b7f8294e" {
		t.Fatalf("RTL8188FTV cut B table digest %s", got)
	}
}

func Test88FReceiveAndGain(t *testing.T) {
	b := Board{chip: rtl8188ftv}
	for _, a := range []struct {
		agc  byte
		want int8
	}{{7<<5 | 27, -100}, {7<<5 | 30, -100}, {5<<5 | 15, -62}, {3<<5 | 12, -44}, {1<<5 | 10, -26}, {2 << 5, 0}} {
		if got := b.cckRSSI(a.agc); got != a.want {
			t.Fatalf("AGC %#x: %d", a.agc, got)
		}
	}
	good := rxRecord(3, 0, false, 4)
	for _, prefix := range [][]byte{rxRecord(1, 1<<14, false, 0), rxRecord(1, 1<<15, false, 0)} {
		if frames := slices.Collect(b.decode(append(prefix, good...), 1)); len(frames) != 0 {
			t.Fatal("corrupt aggregate tail leaked")
		}
	}
	got := slices.Collect(b.decode(good, 1))
	if len(got) != 1 || got[0].Freq != 2412 || got[0].RSSI != -50 {
		t.Fatalf("OFDM %+v", got)
	}
	f := fixture88F()
	r := registerIO{ctx: context.Background(), chip: rtl8188ftv, usb: &f.usb}
	f.reg[0xc50] = 0x22
	binary.LittleEndian.PutUint16(f.reg[0xcf0:], 6000)
	f.reg[0xa5b] = 4
	r.adjustGain()
	if f.reg[0xc50] != 0x26 || f.reg[0xa0a] != 0x83 {
		t.Fatal("88F dynamic gain")
	}
}
