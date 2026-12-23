package rtl8812au

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	for i, cfg := range chips {
		for _, id := range cfg.ids {
			usr.Register(usr.Device{VID: id.vid, PID: id.pid, InterfaceClass: cfg.interfaceClass,
				Info: usr.Info{Name: "Realtek " + cfg.name, Bands: cfg.bands, NeedsFirmware: true, FirmwareName: cfg.firmwareName,
					ActiveMonitor: usr.ActiveMonitorNone, ConflictingModules: cfg.modules},
				New: func() usr.Driver {
					return &driver{chip: chip(i), openRX: bulkReceiver, openTX: openTX, openFW8814: openFirmwarePipe8814}
				},
			})
		}
	}
}

type bulkRead func(context.Context, []byte) (int, error)
type driver struct {
	chip       chip
	mu         sync.Mutex
	txMu       sync.Mutex
	usb        *usr.USB
	board      Board
	openRX     func(*usr.USB) (bulkRead, error)
	openTX     func(*usr.USB) (bulkWrite, error)
	openFW8814 func(*usr.USB) (send8814, error)
	tx         bulkWrite
	ctx        context.Context
	cancel     context.CancelFunc
	frames     chan usr.Frame
	done       chan struct{}
	tuned      atomic.Pointer[int]
}

func bulkReceiver(u *usr.USB) (bulkRead, error) {
	if u.Intf == nil || u.In == nil {
		return nil, errors.New("usb: receiver needs a claimed interface")
	}
	for addr, ep := range u.Intf.Setting.Endpoints {
		if addr&0x80 != 0 && ep.TransferType == gousb.TransferTypeBulk {
			in, err := u.In(int(addr & 15))
			if err != nil {
				return nil, err
			}
			if in == nil {
				break
			}
			// Post one transfer synchronously before opening the MAC receive gate.
			// Closing the stream stops automatic resubmission. Its queued transfer
			// remains readable, then normal reads issue one transfer at a time.
			first, err := in.NewStream(rxBufferSize, 1)
			if err != nil {
				return nil, err
			}
			first.Close()
			return func(ctx context.Context, p []byte) (int, error) {
				if first != nil {
					n, err := first.ReadContext(ctx, p)
					first = nil
					return n, err
				}
				return in.ReadContext(ctx, p)
			}, nil
		}
	}
	return nil, errors.New("usb: missing bulk IN endpoint")
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return fmt.Errorf("%s: already prepared", d.chip)
	}
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return fmt.Errorf("%s: missing USB register access", d.chip)
	}
	r := registerIO{ctx: ctx, usb: u, chip: d.chip}
	b := r.board()
	if r.powered {
		r.stopMCU() // Prepare may be used as a standalone board probe.
	}
	if r.err != nil {
		return r.err
	}
	d.board, d.usb = b, u
	if progress != nil {
		details := fmt.Sprintf("%s cut %d, factory MAC %s", d.chip, b.Cut, b.MAC)
		if d.chip == rtl8192eu && b.eu.bonded1T {
			details += ", RTL8191EU 1T2R"
		}
		if d.chip == rtl8192cu {
			image, _ := b.firmware92C()
			details += fmt.Sprintf(", %d RX chain(s), %s", b.chains92C(), image)
		}
		progress(1, details)
	}
	return nil
}

func (d *driver) MAC() net.HardwareAddr         { return bytes.Clone(d.board.MAC) }
func (d *driver) Channels() []int               { return slices.Clone(d.chip.channels()) }
func (d *driver) Frames() <-chan usr.Frame      { return d.frames }
func (d *driver) Disconnected() <-chan struct{} { return d.done }
func (d *driver) InjectFrame(mpdu []byte) error { return d.injectFrame(mpdu) }

func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb == nil || d.cancel != nil {
		return fmt.Errorf("%s: prepare before opening the receiver", d.chip)
	}
	r := registerIO{ctx: ctx, usb: d.usb, chip: d.chip}
	if d.chip == rtl8814 {
		fw, err := loadFirmware8814()
		if err != nil {
			return err
		}
		send, err := d.openFW8814(d.usb)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		r.powerOn8814()
		r.download8814(fw, send)
		r.phy8814(d.board)
		if r.err == nil {
			d.board.monitor8814(&r)
		}
	} else {
		fw, err := d.board.loadFirmware()
		if err != nil {
			return err
		}
		r.start(fw)
		if r.err == nil {
			d.board.initializeMonitor(&r)
		}
	}
	if r.err != nil {
		return errors.Join(r.err, d.stop())
	}
	read, err := d.openRX(d.usb)
	if err != nil {
		return errors.Join(err, d.stop())
	}
	var tx bulkWrite
	if d.openTX != nil {
		tx, err = d.openTX(d.usb)
		if err != nil {
			return errors.Join(err, d.stop())
		}
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames = make(chan usr.Frame, 64)
	d.done = make(chan struct{})
	d.tx = tx
	ch := 1
	d.tuned.Store(&ch)
	go d.receive(read, &ch)
	if tx != nil {
		r.update8(R92C_CR, 0, R92C_CR_MACTXEN|R92C_CR_MACRXEN)
	} else {
		r.update8(R92C_CR, R92C_CR_MACTXEN, R92C_CR_MACRXEN)
	}
	if r.err != nil {
		d.cancel()
		<-d.done
		d.cancel = nil
		d.tx = nil
		return errors.Join(r.err, d.stop())
	}
	return nil
}

func (d *driver) SetChannel(ch int, _ bool) error {
	if !slices.Contains(d.chip.channels(), ch) {
		return fmt.Errorf("%s: unsupported channel %d", d.chip, ch)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return fmt.Errorf("%s: receiver closed", d.chip)
	}
	select {
	case <-d.done:
		return fmt.Errorf("%s: receiver disconnected", d.chip)
	default:
	}
	old := d.tuned.Load()
	if old != nil && *old == ch {
		return nil
	}
	d.tuned.Store(nil)
	r := registerIO{ctx: d.ctx, usb: d.usb, chip: d.chip}
	txOn := d.tx != nil
	r.update8(R92C_CR, R92C_CR_MACTXEN|R92C_CR_MACRXEN, 0)
	d.board.tune(&r, ch, old == nil || (*old > 14) != (ch > 14))
	if txOn {
		r.update8(R92C_CR, 0, R92C_CR_MACTXEN|R92C_CR_MACRXEN)
	} else {
		r.update8(R92C_CR, R92C_CR_MACTXEN, R92C_CR_MACRXEN)
	}
	if r.err != nil {
		r.cleanup(func(c *registerIO) { c.update8(R92C_CR, R92C_CR_MACTXEN|R92C_CR_MACRXEN, 0) })
		return r.err
	}
	d.tuned.Store(&ch)
	return nil
}

func (d *driver) stop() error {
	d.tuned.Store(nil)
	r := registerIO{ctx: context.Background(), usb: d.usb, chip: d.chip}
	if d.chip == rtl8814 {
		r.powerOff8814()
		return r.err
	}
	if d.chip == rtl8192fu {
		r.powerOff92F()
		return r.err
	}
	if d.chip == rtl8192eu {
		r.powerOff92E()
		return r.err
	}
	if d.chip == rtl8188ftv {
		r.powerOff88F()
		return r.err
	}
	if d.chip == rtl8192cu {
		r.powerOff92C()
		return r.err
	}
	r.stopMCU()
	r.cleanup(func(c *registerIO) { c.update8(R92C_SYS_FUNC_EN, 3, 0) })
	r.cleanup(func(c *registerIO) { c.write8(R92C_RF_CTRL, 0) })
	if d.chip == rtl8812 {
		r.cleanup(func(c *registerIO) { c.write8(R12A_RF_B_CTRL, 0) })
	}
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
	d.tx = nil
	d.usb = nil
	return err
}
