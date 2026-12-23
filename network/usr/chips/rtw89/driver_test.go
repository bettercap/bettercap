package rtw89

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type simulatedRadio struct {
	*romUSB
	input   chan []byte
	packets int
	report  byte
}

func newSimulatedRadio() *simulatedRadio {
	b := &simulatedRadio{romUSB: newROM(MAC_AX_MAC_ON), input: make(chan []byte, 32), report: 1}
	b.put(R_AX_SYS_CFG1, field(B_AX_CHIP_VER_MASK, 2))
	copy(b.fuse[4:], []byte{2, 1, 0x9d, 1, 0xff, 0xff})
	read := b.u.ControlIn
	b.u.ControlIn = func(req byte, lo, hi uint16, p []byte) error {
		if err := read(req, lo, hi, p); err != nil {
			return err
		}
		var raw [4]byte
		copy(raw[:], p)
		binary.LittleEndian.PutUint32(raw[:], macStatus(uint32(hi)<<16|uint32(lo), binary.LittleEndian.Uint32(raw[:])))
		copy(p, raw[:])
		return nil
	}
	return b
}
func (b *simulatedRadio) rx(ctx context.Context, p []byte) (int, error) {
	select {
	case frame := <-b.input:
		if frame == nil {
			return 0, errors.New("USB unplugged")
		}
		return copy(p, frame), nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
func beacon() []byte {
	p := make([]byte, 32+28)
	binary.LittleEndian.PutUint32(p, 1<<22|28)
	binary.LittleEndian.PutUint16(p[24:], 200)
	p[32] = 0x80
	p[33] = 0
	return p
}
func (b *simulatedRadio) send(ctx context.Context, p []byte) (int, error) {
	ctrl := b.get(R_BE_WCPU_FW_CTRL)
	if b.quota != 0 || ctrl&(B_BE_WLANCPU_FWDL_EN|B_BE_BBMCU0_FWDL_EN) != 0 {
		return b.bulk(ctx, p)
	}
	if len(p) < H2C_DESC_SIZE+8 {
		return 0, errors.New("short command")
	}
	hdr := binary.LittleEndian.Uint32(p[H2C_DESC_SIZE:])
	if seq := byte(hdr >> 24); seq != byte(b.packets) {
		return 0, fmt.Errorf("firmware sequence %d, expected %d", seq, byte(b.packets))
	}
	b.packets++
	if hdr&255 == H2C_CAT_OUTSRC|H2C_CL_OUTSRC_RF_FW_RFK<<2 {
		pkt := make([]byte, 48)
		binary.LittleEndian.PutUint32(pkt, 10<<24|12)
		binary.LittleEndian.PutUint32(pkt[24:], 2|9<<2)
		pkt[32] = b.report
		select {
		case b.input <- pkt:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	return len(p), nil
}
func (b *simulatedRadio) capture(t *testing.T, d *driver, n int) {
	t.Helper()
	// The first already submitted transfer may span two channel dwells.
	b.input <- beacon()
	b.input <- beacon()
	select {
	case f := <-d.Frames():
		if len(f.MPDU) != 24 || f.MPDU[0] != 0x80 || f.RSSI != -60 || f.Freq != usr.ChannelFreq(n) {
			t.Fatalf("channel %d frame %+v", n, f)
		}
	case <-time.After(time.Second):
		t.Fatal("capture timed out")
	}
}

func TestMissingFactoryAddress(t *testing.T) {
	b := newSimulatedRadio()
	b.put(R_BE_EFUSE_USB_MACADDR, 0xffffffff)
	b.put(R_BE_EFUSE_USB_MACADDR+4, 0xffff)
	d := &driver{pipes: func(*usr.USB) (readUSB, writeFirmware, error) { return b.rx, b.send, nil }}
	if err := d.Prepare(t.Context(), &b.u, nil); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	address := d.MAC()
	if len(address) != 6 || address[0]&3 != 2 || !slices.Equal(d.MAC(), address) || d.radio.factory.Address.String() != "ff:ff:ff:ff:ff:ff" {
		t.Fatalf("monitor address %s, factory address %s", address, d.radio.factory.Address)
	}
}

func TestRegisteredReceiver(t *testing.T) {
	var d *driver
	for _, id := range wlanIDs {
		p, ok := usr.Lookup(id[0], id[1])
		if !ok || p.Info.Name != "Realtek RTL8922AU" || p.Info.ReceiveOnly || p.InterfaceClass != gousb.ClassVendorSpec {
			t.Fatal(id, p)
		}
		d = p.New().(*driver)
	}
	b := newSimulatedRadio()
	d.pipes = func(*usr.USB) (readUSB, writeFirmware, error) { return b.rx, b.send, nil }
	d.sender = nil
	ctx := context.Background()
	for cycle := range 2 {
		b.packets = 0
		if err := d.Prepare(ctx, &b.u, nil); err != nil {
			t.Fatal(err)
		}
		if d.MAC().String() != "02:11:22:33:44:55" || !slices.Equal(d.Channels(), channels[:]) {
			t.Fatal(d.MAC(), d.Channels())
		}
		if err := d.Open(ctx); err != nil {
			t.Fatal(err)
		}
		if err := d.InjectFrame(nil); err == nil {
			t.Fatal("accepted empty TX frame")
		}
		b.capture(t, d, 1)
		var last = 1
		for _, n := range d.Channels() {
			if err := d.SetChannel(n, true); err != nil {
				t.Fatal(n, err)
			}
			if current := d.rx.channel.Load(); current == nil || int(current.number) != n {
				t.Fatal(current)
			}
			last = n
		}
		if err := d.SetChannel(15, false); err == nil || int(d.rx.channel.Load().number) != last {
			t.Fatal(err, last)
		}
		// Drain any channel-1 data delivered before the hops, then capture on the last channel.
		for len(d.Frames()) > 0 {
			<-d.Frames()
		}
		b.capture(t, d, last)
		if cycle == 0 {
			b.report = 2
			if err := d.SetChannel(1, false); err == nil || d.rx.channel.Load() != nil {
				t.Fatal("failed calibration advertised as a working channel")
			}
			b.report = 1
		} else {
			b.input <- nil
		}
		select {
		case <-d.Disconnected():
		case <-time.After(time.Second):
			t.Fatal("missing disconnect")
		}
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
		if b.get(R_BE_IC_PWR_STATE)&B_BE_WLMAC_PWR_STE_MASK != 0 || b.mem[R_BE_SCOREBOARD+3] != MAC_AX_NOTIFY_PWR_MAJOR {
			t.Fatal("WLAN still powered")
		}
	}
	if !slices.Equal(b.blocks, []int{213, 213, 19, 213, 213, 19}) {
		t.Fatal(b.blocks)
	}
}
