package mt76

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func Test7610RetailBoards(t *testing.T) {
	for _, id := range [][2]uint16{{0x13b1, 0x003e}, {0x0b05, 0x17d1}, {0x148f, 0x761a}, {0x2357, 0x0105}} {
		profile, ok := usr.Lookup(id[0], id[1])
		if !ok || profile.Info.ProbeRequestsOnly || profile.Info.ReceiveOnly {
			t.Fatalf("unexpected profile for %04x:%04x: %+v", id[0], id[1], profile)
		}
		d := profile.New().(*mt7610)
		if got := slices.Contains(d.Channels(), 1); got != slices.Contains(profile.Info.Bands, 2) {
			t.Fatalf("%04x:%04x driver and declared bands disagree", id[0], id[1])
		}
	}

	profile, _ := usr.Lookup(0x2357, 0x0105)
	d := profile.New().(*mt7610)
	e := emulate7610(t)
	d.usb7610, d.rom = e.bus, e.rom
	binary.LittleEndian.PutUint16(d.rom[0x22:], 0x8000) // dual antenna
	if err := d.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if got := d.channel.Load(); got != 36 || slices.Contains(d.Channels(), 1) || e.regs[MTW_WLAN_CTRL]&(1<<6) != 0 {
		t.Fatalf("T1U startup: channel %d, list %v, antenna %#x", got, d.Channels(), e.regs[MTW_WLAN_CTRL])
	}
	if err := d.SetChannel(1, false); err == nil || d.channel.Load() != 36 {
		t.Fatal("T1U accepted a 2.4 GHz tune")
	}
}

func Test7610ConflictingBoardBands(t *testing.T) {
	e := emulate7610(t)
	d := &mt7610{usb7610: e.bus, no2GHz: true}
	binary.LittleEndian.PutUint16(d.rom[0x34:], 1<<12) // 2.4 GHz only
	if err := d.Open(t.Context()); err == nil || len(e.commands) > 0 {
		t.Fatal("started the radio with an empty intersection of supported bands")
	}
}
