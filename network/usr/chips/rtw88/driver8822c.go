package rtw88

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	for _, id := range ids8822CU {
		d := usr.Device{VID: id[0], PID: id[1], InterfaceClass: gousb.ClassVendorSpec, Info: usr.Info{
			Name: "Realtek RTL8822CU", Bands: []int{2, 5}, NeedsFirmware: true, FirmwareName: "rtl8822c_fw_nic.bin",
			ActiveMonitor: usr.ActiveMonitorNone, ConflictingModules: []string{"rtw88_8822cu", "8822cu"},
		}, New: func() usr.Driver {
			return &driver8822C{monitorC: newMonitorCWithChecksum("RTL8822CU", 24), phyInput: phyInput8822C}
		}}
		if id == [2]uint16{0x2357, 0x0137} {
			d.MatchConfig = config8822CU
		}
		usr.Register(d)
	}
}

type driver8822C struct {
	monitorC
	phyInput   func(*usr.USB) (readUSB, error)
	board      Board8822CU
	programs   programs8822C
	floors     agcBounds8822C
	grant      uint32
	grantSaved bool
	gain       gain8822C
}

func (d *driver8822C) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return errors.New("RTL8822CU already prepared")
	}
	if err := checkLayout(u); err != nil {
		return err
	}
	b, err := Inspect8822CU(ctx, u)
	if err != nil {
		return err
	}
	programs, err := b.programs()
	if err != nil {
		return err
	}
	d.usb, d.board, d.programs = u, b, programs
	d.floors = agcBoundsFor8822C(programs[1])
	if progress != nil {
		progress(1, fmt.Sprintf("RTL8822CU cut %d, RFE %d, MAC %s", b.Cut, b.RFE, b.MAC))
	}
	return nil
}

func (d *driver8822C) MAC() net.HardwareAddr { return bytes.Clone(d.board.MAC) }

func (d *driver8822C) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb == nil || d.cancel != nil {
		return errors.New("prepare the RTL8822CU before opening capture")
	}
	fw, err := load8822C()
	if err != nil {
		return err
	}
	send, err := d.firmwarePipe(d.usb)
	if err != nil {
		return err
	}
	read, err := d.phyInput(d.usb)
	if err != nil {
		return err
	}
	d.board, err = report8822C(ctx, d.usb, d.board, fw, send)
	if err != nil {
		return err
	}
	r := registers{ctx: ctx, usb: d.usb}
	r.startReceiver8822C(d.board, fw, send, read, d.programs)
	if r.err == nil {
		d.configureMonitor(&r)
		d.gain.initialize(&r)
		d.adapt = d.gain.sample
		d.tune = d.selectChannel
		d.selectChannel(&r, 1, 1)
	}
	if r.err != nil {
		return errors.Join(r.err, d.powerDown())
	}
	if err := d.start(ctx, &r); err != nil {
		return errors.Join(err, d.powerDown())
	}
	return nil
}

func (d *driver8822C) configureMonitor(r *registers) {
	r.update(reg_cr, 1, macGates, 0)
	if !d.board.Bluetooth {
		d.grant = r.coexRead(0x38)
		d.grantSaved = r.err == nil
		r.bb(0x70, 0xff000000, 0xe)
		r.coexWrite(0x38, 0x7700)
		r.write(0x6c0, 4, 0xaaaaaaaa)
		r.write(0x6c4, 4, 0xaaaaaaaa)
	}
	// The board report and the calibration reservation used boxes 0..2.
	r.poll(0x1cc, 1, 8, 0, 100*time.Millisecond)
	r.write(0x1fc, 4, 0)
	r.write(0x1dc, 4, 0x2d1)
	r.write(0x610, 4, binary.LittleEndian.Uint32(d.board.MAC))
	r.write(0x614, 2, uint32(binary.LittleEndian.Uint16(d.board.MAC[4:])))
	r.update(reg_cr+2, 1, 3, 2)
	r.update(reg_fwhw_txq_ctrl+2, 1, 0x40, 0)
	r.write(0x541, 1, 0x64)
	r.update(0x542, 1, 15, 0)
	r.write(reg_bcn_ctrl, 1, 0x18)
	r.update(0x5b0, 1, 1, 1)
	r.update(reg_cr+2, 1, 3, 0)
	r.write(reg_rcr, 4, 0x90000001)
	r.update(0x1610, 2, 0x77, 7)
	r.write(0x60f, 1, 5)
	r.update(reg_wmac_option_function+4, 4, 0x300, 0x200)
	r.update(0x60f, 1, 0x80, 0x80)
	for _, addr := range [...]uint16{0x6a0, 0x6a2, 0x6a4} {
		r.write(addr, 2, 0xffff)
	}
}

func (d *driver8822C) selectChannel(r *registers, ch, previous int) {
	r.frontEnd8822C(d.board, ch)
	r.tune8822C(d.floors, ch)
	d.rssi = r.cckBounds8822C().signal
}

func (d *driver8822C) powerDown() error {
	r := registers{ctx: context.Background(), usb: d.usb}
	r.update(reg_cr, 1, macGates, 0)
	if d.grantSaved {
		restore := registers{ctx: context.Background(), usb: d.usb}
		restore.coexWrite(0x38, d.grant)
		r.err = errors.Join(r.err, restore.err)
		d.grantSaved = false
	}
	return errors.Join(r.err, shutdown8822C(d.usb))
}
func (d *driver8822C) Close() error { return d.closeWith(d.powerDown) }
