// Package rtl8187 drives RTL8187L and RTL8187B USB monitor receivers.
package rtl8187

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
	for _, id := range usbIDs {
		info := usr.Info{Name: "Realtek RTL8187L/B", Bands: []int{2}, ActiveMonitor: usr.ActiveMonitorNone, ConflictingModules: []string{"rtl8187"}}
		if id.b {
			info.Name = "Realtek RTL8187B"
		}
		usr.Register(usr.Device{VID: id.vendor, PID: id.product, Info: info, New: func() usr.Driver { return &driver{product: id.product, bModel: id.b, openRX: openRX, openTX: openTX} }})
	}
}

type readBulk func(context.Context, []byte) (int, error)
type driver struct {
	mu         sync.Mutex
	txMu       sync.Mutex
	product    uint16
	bModel     bool
	board      board
	usb        *usr.USB
	openRX     func(*usr.USB, int) (readBulk, error)
	openTX     func(*usr.USB, bool) (bulkWrite, bulkWrite, error)
	outMgmt    bulkWrite
	outData    bulkWrite
	packetSize int
	tuned      atomic.Pointer[int]
	ctx        context.Context
	cancel     context.CancelFunc
	done       chan struct{}
	frames     chan usr.Frame
}

func openRX(u *usr.USB, number int) (readBulk, error) {
	addr := gousb.EndpointAddress(0x80 | number)
	if u.Intf == nil || u.In == nil {
		return nil, errors.New("rtl8187: receiver needs a claimed interface")
	}
	ep, ok := u.Intf.Setting.Endpoints[addr]
	if !ok || ep.TransferType != gousb.TransferTypeBulk {
		return nil, fmt.Errorf("rtl8187: missing receive endpoint %#02x", uint8(addr))
	}
	in, err := u.In(number)
	if err != nil {
		return nil, err
	}
	if in == nil {
		return nil, fmt.Errorf("rtl8187: no endpoint at %#02x", uint8(addr))
	}
	return in.ReadContext, nil
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return errors.New("rtl8187: already prepared")
	}
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return errors.New("rtl8187: missing USB register access")
	}
	r := registers{ctx: ctx, usb: u}
	b := identify(&r, d.product, d.bModel)
	if r.err != nil {
		return r.err
	}
	d.board, d.usb = b, u
	if progress != nil {
		progress(1, fmt.Sprintf("%s, ASIC %d, factory MAC %s", b.name(), b.asic, b.mac))
	}
	return nil
}

func (d *driver) MAC() net.HardwareAddr         { return bytes.Clone(d.board.mac) }
func (d *driver) ProductName() string           { return d.board.name() }
func (d *driver) Channels() []int               { return []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} }
func (d *driver) Frames() <-chan usr.Frame      { return d.frames }
func (d *driver) Disconnected() <-chan struct{} { return d.done }
func (d *driver) InjectFrame(mpdu []byte) error { return d.injectFrame(mpdu) }

func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb == nil || d.cancel != nil {
		return errors.New("rtl8187: prepare before opening the receiver")
	}
	num := 1
	if d.board.b {
		num = 3
	}
	read, err := d.openRX(d.usb, num)
	if err != nil {
		return err
	}
	var mgmt, data bulkWrite
	if d.openTX != nil {
		mgmt, data, err = d.openTX(d.usb, d.board.b)
		if err != nil {
			return err
		}
	}
	r := registers{ctx: ctx, usb: d.usb}
	d.board.checkSwitch(&r)
	if r.err != nil {
		return r.err
	}
	d.board.initialize(&r)
	d.board.enableTX(&r)
	if r.err != nil {
		return errors.Join(r.err, d.stop())
	}
	ch := 1
	d.tuned.Store(&ch)
	d.outMgmt, d.outData = mgmt, data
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

func (d *driver) SetChannel(ch int, _ bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return errors.New("rtl8187: receiver is closed")
	}
	select {
	case <-d.done:
		return errors.New("rtl8187: receiver disconnected")
	default:
	}
	if ch < 1 || ch >= len(pllChannels) {
		return fmt.Errorf("rtl8187: unsupported channel %d", ch)
	}
	d.tuned.Store(nil)
	r := registers{ctx: d.ctx, usb: d.usb}
	d.board.tune(&r, ch)
	if r.err != nil {
		r.cleanup(func(c *registers) { c.w8(URTW_CMD, 0) })
		return r.err
	}
	d.tuned.Store(&ch)
	return nil
}

func (d *driver) stop() error {
	d.tuned.Store(nil)
	r := registers{ctx: context.Background(), usb: d.usb}
	r.w8(URTW_CMD, 0)
	r.cleanup(func(c *registers) { c.w16(URTW_INTR_MASK, 0) })
	r.cleanup(func(c *registers) { c.rfWrite(d.board.asic, 4, 0x1f) })
	r.cleanup(func(c *registers) { d.board.analog(c, false) })
	r.cleanup(func(c *registers) {
		c.w8(URTW_EPROM_CMD, 0xc0)
		c.w8(URTW_CONFIG4, c.r8(URTW_CONFIG4)|URTW_CONFIG4_VCOOFF)
	})
	r.cleanup(func(c *registers) { c.w8(URTW_EPROM_CMD, 0) })
	return r.err
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.cancel != nil {
		d.cancel()
		<-d.done
		err = d.stop()
		d.cancel = nil
	}
	d.outMgmt, d.outData = nil, nil
	d.usb = nil
	return err
}
