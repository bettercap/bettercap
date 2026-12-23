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
)

// Model the ROM debug window separately from the byte-addressed eFuse
// controller. Only a mailbox rejection should reach the latter.
type fixture8188 struct {
	*receiverFixture
	rejectROM   bool
	romSize     uint16
	directReads int
	commands    []byte
}

func new8188(cut byte) *fixture8188 {
	f := &fixture8188{receiverFixture: monitorFixture(), romSize: 258}
	f.expected = nicImage8188[32:]
	binary.LittleEndian.PutUint32(f.reg[0xf0:], 0x4400137|uint32(cut)<<12)
	copy(f.fuse[:], []byte{
		0x0e, 0x29, 0x81, // signature at logical byte 0
		0xef, 0x2e, 0x21, 0x37, // plan and crystal trim
		0x4f, 0x37, 0xff, 0x02, // start of MAC at 0xd7
		0x6f, 0x38, 1, 2, 3, 4, 5, 0xff, 0xff,
	})
	write := f.usb.ControlOut
	f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
		if err := write(req, reg, idx, p); err != nil {
			return err
		}
		switch reg {
		case 0x33:
			f.directReads++
		case iolMailbox:
			if f.reg[0xf0]&0x80 == 0 || f.reg[3]&4 == 0 {
				return errors.New("inactive MCU/offload")
			}
			cmd := p[0] & 15
			f.commands = append(f.commands, cmd)
			f.reg[reg] = 0
			if f.rejectROM && f.reg[0x80]&0x40 == 0 {
				f.reg[reg] = cmd << 4
			}
		case 0x143:
			if f.reg[0x106] != 0x69 || f.reg[0xcf] != 0x69 {
				return errors.New("closed eFuse or packet debug gate")
			}
			pos := 8 * int(binary.LittleEndian.Uint16(f.reg[0x140:]))
			raw := binary.LittleEndian.AppendUint16(nil, f.romSize)
			raw = append(raw, f.fuse[:]...)
			copy(f.reg[0x144:0x14c], raw[pos:])
			f.reg[reg] = 0x80 // any nonzero status means data ready
		case 0x840:
			v := binary.LittleEndian.Uint32(p)
			f.rf[0][byte(v>>20)] = v & 0xfffff
			if byte(v>>20) == 0x18 {
				f.rf[0][0x18] &^= 1 << 15 // oscillator calibration completed
			}
		case 0x824:
			v := binary.LittleEndian.Uint32(p)
			if v>>31 != 0 {
				rf := f.rf[0][byte(v>>23)]
				binary.LittleEndian.PutUint32(f.reg[0x8b8:], rf)
				binary.LittleEndian.PutUint32(f.reg[0x8a0:], rf)
			}
		}
		return nil
	}
	return f
}

func Test8188Prepare(t *testing.T) {
	for _, direct := range []bool{false, true} {
		f := new8188(8)
		f.rejectROM = direct
		d := driver{chip: rtl8188}
		if err := d.Prepare(context.Background(), &f.usb, nil); err != nil {
			t.Fatal(err)
		}
		if (f.directReads > 0) != direct || d.MAC().String() != "02:01:02:03:04:05" || d.board.CrystalCap != 0x37 || d.board.Cut != 8 {
			t.Fatalf("direct=%t fuse reads=%d board=%+v", direct, f.directReads, d.board)
		}
		if f.reg[0x100] != 0 || f.reg[3]&4 != 0 || f.reg[0x106] != 0 || f.reg[0xf0]&0x80 != 0 || f.reg[0xcf] != 0 {
			t.Fatal("board probe left MAC, MCU, or ROM read gates open")
		}
	}
	for _, why := range []string{"bad size", "truncated word", "short USB write", "autoload", "invalid ID"} {
		t.Run(why, func(t *testing.T) {
			f := new8188(0)
			switch why {
			case "bad size":
				f.romSize = 1
			case "truncated word":
				f.romSize = 4
			case "short USB write":
				f.fail = 0x143
			case "autoload":
				f.reg[0xa] = 0
			case "invalid ID":
				f.fuse[1] = 0xff
			}
			d := driver{chip: rtl8188}
			err := d.Prepare(context.Background(), &f.usb, nil)
			if err == nil || d.usb != nil || f.reg[0x100] != 0 || f.reg[0xf0]&0x80 != 0 || f.reg[0x106] != 0 || f.reg[0xcf] != 0 || f.directReads != 0 {
				t.Fatalf("err=%v direct reads=%d", err, f.directReads)
			}
			if why == "short USB write" && !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("lost USB error: %v", err)
			}
		})
	}
}

func Test8188Monitor(t *testing.T) {
	if got := fmt.Sprintf("%x", sha256.Sum256(nicImage8188)); got != "2ff74315287529dec2e50eb57d6e0c97d2116f28ae166773ccdf93b6360000c4" {
		t.Fatalf("unexpected firmware image %s", got)
	}
	if len(usbIDs8188) != 13 {
		t.Fatalf("got %d USB IDs", len(usbIDs8188))
	}
	for _, id := range usbIDs8188 {
		device, ok := usr.Lookup(id.vid, id.pid)
		if !ok || device.Info.ReceiveOnly || !slices.Equal(device.Info.Bands, []int{2}) || device.New().(*driver).chip != rtl8188 {
			t.Fatalf("invalid registration %x", id)
		}
	}
	profile, _ := usr.Lookup(0x2357, 0x010c)
	d := profile.New().(*driver)
	f := new8188(8)
	t.Cleanup(func() { _ = d.Close() })
	d.openRX = func(*usr.USB) (bulkRead, error) { return f.readBulk, nil }
	d.openTX = nil
	ctx := context.Background()
	for run := range 2 {
		if err := d.Prepare(ctx, &f.usb, nil); err != nil {
			t.Fatal(err)
		}
		if run == 0 {
			f.fail = 0x1e0
			if err := d.Open(ctx); !errors.Is(err, io.ErrShortWrite) || f.reg[0x100] != 0 || f.reg[0x80] != 0 {
				t.Fatalf("failed open: %v, CR=%x", err, f.reg[0x100])
			}
		}
		f.commands = nil
		f.reg[0x81] = 0xf3 // reserved firmware-extension byte must be cleared
		if err := d.Open(ctx); err != nil {
			t.Fatal(err)
		}
		waitFor(t, f.reads)
		if !slices.Equal(f.commands, []byte{2, 4}) || f.pages[166] != 167 || f.pages[167] != 255 || f.pages[175] != 168 || f.pages[176] != 0 ||
			f.offset != 15230 || f.reg[0x81] != 0 || f.reg[0xfe55]&0x18 != 0x18 || f.reg[0x6a3] != 1 || !bytes.Equal(f.reg[0x610:0x616], d.MAC()) {
			t.Fatal("incorrect firmware, packet memory, or RX configuration")
		}
		if len(d.Channels()) != 14 || d.SetChannel(36, true) == nil {
			t.Fatal("unexpected channel list")
		}
		for _, ch := range d.Channels() {
			if err := d.SetChannel(ch, true); err != nil {
				t.Fatal(err)
			}
			if v := f.rf[0][0x18]; v != uint32(ch)|0x7c00 || (f.reg[0xc41]&2 != 0) != (ch >= 13) {
				t.Fatalf("ch%d RF18=%x notch=%x", ch, v, f.reg[0xc41])
			}
		}
		f.packets <- rxRecord(0, 0, false, 4) // transfer posted before the hop
		waitFor(t, f.reads)
		f.packets <- rxRecord(0x42, 0, false, 4)
		frame := waitFor(t, d.Frames())
		if frame.Freq != 2484 || frame.RSSI != -50 || !bytes.Equal(frame.MPDU, bytes.Repeat([]byte{0x42}, 10)) {
			t.Fatalf("unexpected frame %+v", frame)
		}
		waitFor(t, f.reads)
		f.packets <- nil
		<-d.Disconnected()
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func Test8188Cancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f := new8188(0)
	d := driver{chip: rtl8188}
	if err := d.Prepare(ctx, &f.usb, nil); err != nil {
		t.Fatal(err)
	}
	f.cancel = cancel // cancel as soon as the first chunk reaches firmware RAM
	if err := d.Open(ctx); !errors.Is(err, context.Canceled) || f.reg[0x80] != 0 || f.reg[0x100] != 0 || f.reg[3]&4 != 0 {
		t.Fatalf("cancelled upload: MCUFWDL=%x CR=%x err=%v", f.reg[0x80], f.reg[0x100], err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
}

func Test8188GainCounters(t *testing.T) {
	f := new8188(0)
	r := registerIO{ctx: context.Background(), usb: &f.usb, chip: rtl8188}
	f.reg[0xc50] = 0x24
	binary.LittleEndian.PutUint32(f.reg[0xcf0:], 1000<<16|1000)
	binary.LittleEndian.PutUint32(f.reg[0xda4:], 1000<<16|1000)
	f.reg[0xa5b] = 4 // 1024 CCK failures cross the upper DIG threshold
	r.adjustGain()
	if r.err != nil || f.reg[0xc50] != 0x26 || f.reg[0xc03]&0x80 != 0 || f.reg[0xd03]&0x88 != 0 || f.reg[0xa2d]&0xf0 != 0xa0 {
		t.Fatalf("gain=%x, counter holds %x %x %x: %v", f.reg[0xc50], f.reg[0xc03], f.reg[0xd03], f.reg[0xa2d], r.err)
	}
}

func Test8188Aggregate(t *testing.T) {
	record := func(tag byte) []byte {
		p := make([]byte, 52)
		binary.LittleEndian.PutUint32(p, 1<<26|1<<16|18)
		p[13], p[29] = 1, 0x45
		copy(p[32:], bytes.Repeat([]byte{tag}, 14))
		return p
	}
	report, bad, second := record(2), record(3), record(4)
	report[13] = 0x40
	bad[1] |= 0x40
	second[12] = 4
	second[28] = 120
	for _, cut := range []byte{0, 8} {
		b := Board{chip: rtl8188, Cut: cut}
		got := slices.Collect(b.decode(bytes.Join([][]byte{record(1), report, bad, second, {1, 2}}, nil), 11))
		want := int8(2)
		if cut >= 8 {
			want = -23
		}
		if len(got) != 2 || got[0].RSSI != want || !got[0].ShortPreamble || len(got[0].MPDU) != 14 || got[0].MPDU[0] != 1 || got[1].MPDU[0] != 4 || got[1].RSSI != -50 {
			t.Fatalf("cut %d aggregate %+v", cut, got)
		}
	}
}
