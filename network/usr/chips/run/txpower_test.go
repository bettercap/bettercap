package run

import (
	"errors"
	"testing"
)

func TestTxPowerPreservesFactoryCalibration(t *testing.T) {
	e := emulate5370(t)
	d := &Driver{usb: &e.usb, macVer: 0x3070}
	e.bbp[1] = 0xa5
	table := [5]uint32{0x456789ab, 0x88888888, 0, 0xffffffff, 0x11111111}
	d.txpow20 = table
	for i, word := range table {
		e.regs[txPowerCfg(i)] = word
	}

	// Reject targets both before Open and while capturing. Even an explicit
	// auto request must leave vendor BBP attenuation and per-rate power intact.
	for _, open := range []bool{false, true} {
		d.open.Store(open)
		for _, dbm := range []int{0, 15, 20} {
			if err := d.SetTxPower(dbm); !errors.Is(err, errors.ErrUnsupported) {
				t.Fatalf("open=%t SetTxPower(%d): %v", open, dbm, err)
			}
		}
		if err := d.SetTxPowerAuto(); err != nil {
			t.Fatal(err)
		}
		state, err := d.TxPower()
		if err != nil || !state.AutoOnly || state.Mode != "auto" || state.DBM != nil {
			t.Fatalf("power state %+v: %v", state, err)
		}
	}

	write := e.usb.ControlOut
	e.usb.ControlOut = func(req uint8, val, off uint16, p []byte) error {
		if off >= txPowerCfg(0) && off < txPowerCfg(len(table)) {
			return errors.New("power register unavailable")
		}
		return write(req, val, off, p)
	}
	if err := d.SetChannel(6, false); err != nil || d.channel.Load() != 6 {
		t.Fatalf("tune to channel 6: channel %d, err %v", d.channel.Load(), err)
	}
	if e.bbp[1] != 0xa5 {
		t.Errorf("factory BBP_R1 changed to %#x", e.bbp[1])
	}
	for i, word := range table {
		if got := e.regs[txPowerCfg(i)]; got != word {
			t.Errorf("power[%d] = %#x, want %#x", i, got, word)
		}
	}
}

func TestTxPowerRejectsUnsupportedRadios(t *testing.T) {
	e := emulate5370(t)
	for _, d := range []*Driver{
		{usb: &e.usb, macVer: 0x3572},
		{usb: &e.usb, macVer: 0x5390, monitorMAC: 0x5390},
	} {
		if _, err := d.TxPower(); !errors.Is(err, errors.ErrUnsupported) {
			t.Errorf("readback: %v", err)
		}
		if err := d.SetTxPowerAuto(); !errors.Is(err, errors.ErrUnsupported) {
			t.Errorf("auto: %v", err)
		}
	}
}
