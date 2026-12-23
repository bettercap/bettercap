package rtw89

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	for _, id := range wlanIDs {
		usr.Register(usr.Device{VID: id[0], PID: id[1], InterfaceClass: gousb.ClassVendorSpec,
			Info: usr.Info{Name: "Realtek RTL8922AU", Bands: []int{2, 5}, NeedsFirmware: true, FirmwareName: "rtw8922a_fw-4.bin",
				ConflictingModules: []string{"rtw89_8922au", "rtw89_8922au_usb"}, ActiveMonitor: usr.ActiveMonitorNone},
			New: func() usr.Driver { return &driver{pipes: openPipes, sender: openTX} }})
	}
}

func openPipes(u *usr.USB) (readUSB, writeFirmware, error) {
	in, out, err := endpoints(u)
	if err != nil {
		return nil, nil, err
	}
	if u.In == nil || u.Out == nil {
		return nil, nil, errors.New("RTL8922AU requires WLAN bulk endpoints")
	}
	receiver, err := u.In(in[0])
	if err != nil {
		return nil, nil, err
	}
	sender, err := u.Out(out[2])
	if err != nil {
		return nil, nil, err
	}
	return receiver.ReadContext, sender.WriteContext, nil
}

type driver struct {
	mu      sync.Mutex
	txMu    sync.Mutex
	pipes   func(*usr.USB) (readUSB, writeFirmware, error)
	sender  func(*usr.USB) (writeFirmware, error)
	read    readUSB
	address net.HardwareAddr
	radio   *radioState
	usb     *usr.USB
	rx      *stream
	tx      writeFirmware
	ctx     context.Context
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.radio != nil {
		return errors.New("RTL8922AU already prepared")
	}
	b, err := Inspect(ctx, u)
	if err != nil {
		return err
	}
	read, write, err := d.pipes(u)
	if err != nil {
		return err
	}
	if progress != nil {
		progress(.15, "Reading RTL8922AU factory configuration")
	}
	r := registers{ctx: ctx, u: u}
	s, err := r.prepareBoard(b, write)
	if err != nil {
		return errors.Join(err, r.shutdown())
	}
	// Check that this firmware describes the board before Open powers WLAN up.
	if err = s.loadTables(); err != nil {
		return err
	}
	d.address = s.factory.Address
	if len(d.address) == 0 || d.address[0]&1 != 0 || bytes.Equal(d.address, make([]byte, 6)) {
		d.address = make(net.HardwareAddr, 6)
		rand.Read(d.address)
		d.address[0] = d.address[0]&0xfc | 2
	}
	d.read, d.radio, d.usb = read, s, u
	if progress != nil {
		progress(1, fmt.Sprintf("RTL8922AU cut %d, RFE %d, MAC %s", s.cut, s.factory.RFE, d.address))
	}
	return nil
}

func (d *driver) MAC() net.HardwareAddr {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.radio == nil {
		return nil
	}
	return bytes.Clone(d.address)
}
func (d *driver) Channels() []int { return slices.Clone(channels[:]) }
func (d *driver) Frames() <-chan usr.Frame {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.rx == nil {
		return nil
	}
	return d.rx.frames
}
func (d *driver) Disconnected() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.rx == nil {
		return nil
	}
	return d.rx.done
}
func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.radio == nil || d.rx != nil {
		return errors.New("prepare RTL8922AU before opening capture")
	}
	s := d.radio
	r := s.commands.r
	r.ctx = ctx
	s.commands.seq = 0
	s.startOperational()
	err := r.err
	if err == nil {
		err = s.programPHY()
	}
	if err != nil {
		d.radio = nil
		return errors.Join(err, r.shutdown())
	}
	var tx writeFirmware
	if d.sender != nil {
		tx, err = d.sender(d.usb)
		if err != nil {
			d.radio = nil
			return errors.Join(err, r.shutdown())
		}
	}
	rx := startStream(ctx, d.read)
	s.coldCalibration(rx)
	s.monitorRole()
	ch, _ := channelFor(1)
	if err = s.tune(rx, ch, nil, false); err != nil {
		rx.stop()
		d.radio = nil
		return errors.Join(err, r.shutdown())
	}
	rx.channel.Store(&ch)
	d.rx, d.tx, d.ctx = rx, tx, ctx
	return nil
}

func (d *driver) SetChannel(n int, scan bool) error {
	ch, err := channelFor(n)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.rx == nil {
		return errors.New("RTL8922AU monitor is closed")
	}
	select {
	case <-d.rx.done:
		return d.rx.err
	default:
	}
	last := d.rx.channel.Load()
	if last != nil && last.number == ch.number {
		return nil
	}
	d.rx.channel.Store(nil)
	if err = d.radio.tune(d.rx, ch, last, scan); err != nil {
		// RFK reports have no command ID. Abort the reader on a failed retune so
		// a late reply cannot satisfy a later tune or label frames with the wrong channel.
		d.rx.stop()
		return err
	}
	d.rx.channel.Store(&ch)
	return nil
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.radio == nil {
		return nil
	}
	s := d.radio
	d.radio = nil
	d.read = nil
	d.tx = nil
	d.ctx = nil
	if d.rx == nil {
		return nil
	} // Prepare already powered the board down.
	d.rx.channel.Store(nil)
	d.rx.stop()
	d.rx = nil
	return s.commands.r.shutdown()
}
