package rtw88

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	for _, id := range ids8821CU {
		usr.Register(usr.Device{VID: id[0], PID: id[1], InterfaceClass: gousb.ClassVendorSpec, Info: usr.Info{
			Name: "Realtek RTL8821CU", Bands: []int{2, 5}, NeedsFirmware: true, FirmwareName: "rtl8821cu_fw_nic.bin",
			ReceiveOnly: true, ActiveMonitor: usr.ActiveMonitorNone, ConflictingModules: []string{"rtw88_8821cu", "8821cu"},
		}, New: func() usr.Driver { return &driver8821C{monitorC: newMonitorC("RTL8821CU")} }})
	}
}

type driver8821C struct {
	monitorC
	board  Board8821CU
	filter cckFilter8821C
	coex   coex8821C
	gain   gain8821C
}

func (d *driver8821C) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return errors.New("RTL8821CU already prepared")
	}
	if err := checkLayout(u); err != nil {
		return err
	}
	b, err := Inspect8821CU(ctx, u)
	if err != nil {
		return err
	}
	d.usb, d.board = u, b
	if progress != nil {
		progress(1, fmt.Sprintf("RTL8821CU cut %d, RFE %d, MAC %s", b.Cut, b.RFE, b.MAC))
	}
	return nil
}
func (d *driver8821C) MAC() net.HardwareAddr { return bytes.Clone(d.board.MAC) }
func (d *driver8821C) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb == nil || d.cancel != nil {
		return errors.New("prepare the RTL8821CU before opening capture")
	}
	fw, err := load8821C()
	if err != nil {
		return err
	}
	send, err := d.firmwarePipe(d.usb)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r := registers{ctx: ctx, usb: d.usb}
	// The cold package report precedes the operational firmware boot.
	d.board.PackageType = r.readPackage8821C(d.board, fw, send)
	off := registers{ctx: context.Background(), usb: d.usb}
	off.powerOff8821C(d.board)
	if err := errors.Join(r.err, off.err); err != nil {
		return err
	}
	r.powerOn8821C(d.board)
	r.download(fw, send)
	r.initQueues(fifo8821C, 1)
	r.sendRadioInfo(d.board.Board, fifo8821C, fwRadioInfo{phyRF: 4, antennas: 0x11, pkg: d.board.PackageType}, send)
	r.initPHY8821C(d.board)
	r.rxOptions()
	r.usbRX()
	if r.err != nil {
		return errors.Join(r.err, d.powerDown())
	}
	d.filter = r.cckFilter8821C()
	d.rssi = cck8821C{newAGC: r.read(0xa9c, 4)&(1<<17) != 0, btg: d.board.frontEnd().btg}.signal
	d.gain.initialize(&r)
	d.coex.setup(&r, d.board)
	r.monitorFilters()
	// Prime 2.4 GHz after routing the antenna. No bulk IN may overlap RF18.
	d.tune(&r, 36, 0)
	d.tune(&r, 1, 36)
	if r.err != nil {
		return errors.Join(r.err, d.powerDown())
	}
	d.monitorC.tune = d.tune
	d.adapt = d.gain.sample
	if err := d.start(ctx, &r); err != nil {
		return errors.Join(err, d.powerDown())
	}
	return nil
}

func (d *driver8821C) tune(r *registers, ch, previous int) {
	if previous == 0 || (ch > 14) != (previous > 14) {
		d.coex.route(r, d.board, ch > 14)
	}
	r.tune8821C(d.board, d.filter, ch, previous)
}

func (d *driver8821C) powerDown() error {
	r := registers{ctx: context.Background(), usb: d.usb}
	r.update(reg_cr, 1, macGates, 0)
	if d.coex.saved {
		r.coexWrite(0x38, d.coex.grant)
		d.coex.saved = false
	}
	off := registers{ctx: context.Background(), usb: d.usb}
	off.powerOff8821C(d.board)
	return errors.Join(r.err, off.err)
}

func (d *driver8821C) Close() error { return d.closeWith(d.powerDown) }
