// Package rt73usb drives Ralink RT2571W/RT2671 (RT73) USB adapters.
package rt73usb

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
	info := usr.Info{Name: "Ralink RT73USB (RT2571W/RT2671)", Bands: []int{2}, NeedsFirmware: true, FirmwareName: "rt73.bin", ConflictingModules: []string{"rt73usb"}, ActiveMonitor: usr.ActiveMonitorNone}
	for _, id := range deviceIDs {
		usr.Register(usr.Device{VID: id[0], PID: id[1], Info: info, New: func() usr.Driver {
			return &driver{openRX: openBulkRX, openTX: openBulkOUT}
		}})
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
		return nil, errors.New("rt73usb: no claimed USB interface")
	}
	num := 0
	for addr, ep := range u.Intf.Setting.Endpoints {
		if addr&0x80 != 0 && ep.TransferType == gousb.TransferTypeBulk {
			n := int(addr & 0x0f)
			if num == 0 || n < num {
				num = n
			}
		}
	}
	if num == 0 {
		return nil, errors.New("rt73usb: missing bulk IN endpoint")
	}
	ep, err := u.In(num)
	if err != nil || ep == nil {
		return nil, fmt.Errorf("rt73usb: open bulk IN %#x: %w", num, err)
	}
	return ep.ReadContext, nil
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return errors.New("rt73usb: already prepared")
	}
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return errors.New("rt73usb: missing USB control transport")
	}
	r := registers{ctx: ctx, usb: u}
	var b board
	if err := b.identify(r); err != nil {
		return err
	}
	d.board, d.usb = b, u
	if progress != nil {
		progress(1, fmt.Sprintf("RT2573 rev %d RF%04x, MAC %s", b.revision, b.rf, b.mac))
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
		return errors.New("rt73usb: receiver must be prepared before opening")
	}
	fw, err := loadFirmware()
	if err != nil {
		return err
	}
	r := registers{ctx: ctx, usb: d.usb}
	if err = r.firmware(fw); err != nil {
		return err
	}
	if err = r.configureMAC(d.board.mac); err != nil {
		return err
	}
	if err = d.board.initRegisters(r); err != nil {
		return err
	}
	if err = d.board.initBBP(r); err != nil {
		return err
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
	if err = d.board.tune(r, 1); err != nil {
		return err
	}
	// Enable promiscuous monitoring: keep RX and auto sequence, drop only CRC/version errors.
	if err = r.update(txrxCSR0, txrxCSR0DisableRX|txrxCSR0DropPhysical|txrxCSR0DropACKCTS, 0); err != nil {
		return err
	}
	ch := 1
	d.tuned.Store(&ch)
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
		return errors.New("rt73usb: receiver is closed")
	}
	if channel < 1 || channel > 14 {
		return fmt.Errorf("rt73usb: unsupported channel %d", channel)
	}
	d.tuned.Store(nil)
	if err := d.board.tune(registers{d.ctx, d.usb}, channel); err != nil {
		return err
	}
	d.tuned.Store(&channel)
	return nil
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.cancel != nil {
		d.cancel()
		<-d.done
		err = (registers{context.Background(), d.usb}).update(txrxCSR0, 0, txrxCSR0DisableRX)
		d.cancel = nil
	}
	d.tuned.Store(nil)
	d.out = nil
	d.usb = nil
	return err
}
