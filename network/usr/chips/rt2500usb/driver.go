// Package rt2500usb implements the firmware-free RT2570 USB monitor receiver.
package rt2500usb

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	info := usr.Info{Name: "Ralink RT2500USB (RT2570)", Bands: []int{2}, ConflictingModules: []string{"rt2500usb"}, ActiveMonitor: usr.ActiveMonitorNone}
	for _, id := range deviceIDs {
		usr.Register(usr.Device{VID: id[0], PID: id[1], Info: info, New: func() usr.Driver { return &driver{openRX: openBulkRX, openTX: openBulkOUT} }})
	}
}

type bulkRead func(context.Context, []byte) (int, error)

type driver struct {
	mu         sync.Mutex
	txMu       sync.Mutex
	board      board
	usb        *usr.USB
	openRX     func(*usr.USB) (bulkRead, error)
	openTX     func(*usr.USB) (bulkWrite, error)
	out        bulkWrite
	packetSize int
	tuned      atomic.Pointer[int]
	ctx        context.Context
	cancel     context.CancelFunc
	done       chan struct{}
	frames     chan usr.Frame
}

func openBulkRX(u *usr.USB) (bulkRead, error) {
	if u.Intf == nil || u.In == nil {
		return nil, errors.New("rt2500usb: no claimed USB interface")
	}
	desc, ok := u.Intf.Setting.Endpoints[0x81]
	if !ok || desc.TransferType != gousb.TransferTypeBulk {
		return nil, errors.New("rt2500usb: missing bulk IN endpoint 0x81")
	}
	ep, err := u.In(1)
	if err != nil {
		return nil, err
	}
	if ep == nil {
		return nil, errors.New("rt2500usb: opening bulk IN returned no endpoint")
	}
	return ep.ReadContext, nil
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return errors.New("rt2500usb: already prepared")
	}
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return errors.New("rt2500usb: missing USB control transport")
	}
	var b board
	if err := b.identify(registers{ctx, u}); err != nil {
		return err
	}
	d.board, d.usb = b, u
	if progress != nil {
		progress(1, fmt.Sprintf("RT2570 revision %d, factory MAC %s", b.revision, b.mac))
	}
	return nil
}

func (d *driver) MAC() net.HardwareAddr         { return bytes.Clone(d.board.mac) }
func (d *driver) Channels() []int               { return []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} }
func (d *driver) Frames() <-chan usr.Frame      { return d.frames }
func (d *driver) Disconnected() <-chan struct{} { return d.done }

func (d *driver) Open(ctx context.Context) (err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb == nil || d.cancel != nil {
		return errors.New("rt2500usb: receiver must be prepared before opening")
	}
	read, err := d.openRX(d.usb)
	if err != nil {
		return err
	}
	var out bulkWrite
	if d.openTX != nil {
		out, err = d.openTX(d.usb)
		if err != nil {
			return err
		}
	}
	r := registers{ctx, d.usb}
	defer func() {
		if err != nil {
			err = errors.Join(err, d.stopRX())
		}
	}()
	// Initialize on every claim. A previous owner can leave HOST_READY set
	// while the RF or baseband is asleep.
	if err = r.initialize(d.board.revision); err != nil {
		return err
	}
	if err = r.configureTX(d.board.mac); err != nil {
		return err
	}
	if err = d.board.initBBP(r); err != nil {
		return err
	}
	channel := 1
	if err = d.board.tune(r, channel); err != nil {
		return err
	}
	d.tuned.Store(&channel)
	d.out = out
	d.packetSize = 64
	if d.usb.Intf != nil {
		for _, ep := range d.usb.Intf.Setting.Endpoints {
			if ep.TransferType == gousb.TransferTypeBulk && ep.Address&0x80 == 0 && ep.MaxPacketSize > 0 {
				d.packetSize = int(ep.MaxPacketSize)
				break
			}
		}
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames = make(chan usr.Frame, 64)
	d.done = make(chan struct{})
	go d.receive(read)
	return nil
}

func (d *driver) SetChannel(channel int, _ bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return errors.New("rt2500usb: receiver is closed")
	}
	select {
	case <-d.done:
		return errors.New("rt2500usb: receiver disconnected")
	default:
	}
	if channel < 1 || channel > 14 {
		return fmt.Errorf("rt2500usb: unsupported channel %d", channel)
	}
	d.tuned.Store(nil)
	if err := d.board.tune(registers{d.ctx, d.usb}, channel); err != nil {
		return errors.Join(err, d.stopRX())
	}
	d.tuned.Store(&channel)
	return nil
}

func (d *driver) stopRX() error {
	d.tuned.Store(nil)
	return (registers{context.Background(), d.usb}).write(TXRX_CSR2, filter|TXRX_CSR2_DISABLE_RX)
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.cancel != nil {
		d.cancel()
		<-d.done
		err = d.stopRX()
		d.cancel = nil
	}
	d.out = nil
	d.usb = nil
	return err
}
