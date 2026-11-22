package rtw88

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	for _, id := range ids8821CU {
		usr.Register(usr.Device{VID: id[0], PID: id[1], InterfaceClass: gousb.ClassVendorSpec, Info: usr.Info{
			Name: "Realtek RTL8821CU", Bands: []int{2, 5}, NeedsFirmware: true, FirmwareName: "rtl8821cu_fw_nic.bin",
			ReceiveOnly: true, ActiveMonitor: usr.ActiveMonitorNone, ConflictingModules: []string{"rtw88_8821cu", "8821cu"},
		}, New: func() usr.Driver { return &driver8821C{firmwarePipe: firmwarePipe, receiver: openRX} }})
	}
}

type driver8821C struct {
	mu           sync.Mutex
	ioMu         sync.Mutex // serializes bulk IN with tuning and register access
	firmwarePipe func(*usr.USB) (sendFirmware, error)
	receiver     func(*usr.USB) (readUSB, error)
	usb          *usr.USB
	board        Board8821CU
	ctx          context.Context
	cancel       context.CancelFunc
	frames       chan usr.Frame
	done         chan struct{}
	channel      int
	filter       cckFilter8821C
	signal       cck8821C
	coex         coex8821C
	gain         gain8821C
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
func (d *driver8821C) MAC() net.HardwareAddr         { return bytes.Clone(d.board.MAC) }
func (d *driver8821C) Channels() []int               { return slices.Clone(channels8822B[:]) }
func (d *driver8821C) Frames() <-chan usr.Frame      { return d.frames }
func (d *driver8821C) Disconnected() <-chan struct{} { return d.done }
func (d *driver8821C) InjectFrame([]byte) error      { return errors.ErrUnsupported }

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
	d.signal = cck8821C{newAGC: r.read(0xa9c, 4)&(1<<17) != 0, btg: d.board.frontEnd().btg}
	d.gain.initialize(&r)
	d.coex.setup(&r, d.board)
	r.monitorFilters()
	// Prime 2.4 GHz after routing the antenna. No bulk IN may overlap RF18.
	d.tune(&r, 36, 0)
	d.tune(&r, 1, 36)
	if r.err != nil {
		return errors.Join(r.err, d.powerDown())
	}
	read, err := d.receiver(d.usb)
	if err != nil {
		return errors.Join(err, d.powerDown())
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames, d.done = make(chan usr.Frame, 64), make(chan struct{})
	d.channel = 1
	// openRX has already submitted one transfer. Finish opening the gate
	// before the reader begins its first timed wait, then let it own ioMu
	// before releasing the control lock to the first channel change.
	r.update(reg_cr, 1, macGates, macRX)
	started := make(chan struct{})
	go d.receive(read, started)
	<-started
	if r.err != nil {
		d.cancel()
		<-d.done
		d.cancel = nil
		return errors.Join(r.err, d.powerDown())
	}
	return nil
}

func (d *driver8821C) tune(r *registers, ch, previous int) {
	if previous == 0 || (ch > 14) != (previous > 14) {
		d.coex.route(r, d.board, ch > 14)
	}
	r.tune8821C(d.board, d.filter, ch, previous)
}

func (d *driver8821C) receive(read readUSB, started chan struct{}) {
	defer close(d.done)
	defer close(d.frames)
	buf := make([]byte, 32768)
	nextGain := time.Now().Add(2 * time.Second)
	for {
		d.ioMu.Lock()
		if started != nil {
			close(started)
			started = nil
		}
		if time.Now().After(nextGain) && d.channel != 0 {
			r := registers{ctx: d.ctx, usb: d.usb}
			d.gain.sample(&r)
			nextGain = time.Now().Add(2 * time.Second)
			if r.err != nil {
				d.ioMu.Unlock()
				return
			}
		}
		// Bound the time a hop waits for an idle USB pipe to drain.
		window, cancel := context.WithTimeout(d.ctx, 100*time.Millisecond)
		n, err := read(window, buf)
		timedOut := errors.Is(window.Err(), context.DeadlineExceeded)
		cancel()
		if err == nil && n > 0 && d.channel != 0 && d.ctx.Err() == nil {
			for f := range decodeAggregate(buf[:n], usr.ChannelFreq(d.channel), d.signal.signal) {
				select {
				case d.frames <- f:
				default:
				}
			}
		}
		d.ioMu.Unlock()
		if d.ctx.Err() != nil {
			return
		}
		if err != nil {
			if timedOut && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, gousb.TransferCancelled)) {
				continue
			}
			if !errors.Is(err, gousb.TransferTimedOut) && !errors.Is(err, gousb.ErrorTimeout) {
				return
			}
		}
	}
}

func (d *driver8821C) SetChannel(ch int, _ bool) error {
	if !slices.Contains(channels8822B[:], ch) {
		return fmt.Errorf("RTL8821CU unsupported channel %d", ch)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return errors.New("RTL8821CU monitor closed")
	}
	d.ioMu.Lock()
	defer d.ioMu.Unlock()
	select {
	case <-d.done:
		return errors.New("RTL8821CU disconnected")
	default:
	}
	if err := d.ctx.Err(); err != nil {
		return err
	}
	if ch == d.channel {
		return nil
	}
	previous := d.channel
	d.channel = 0
	r := registers{ctx: d.ctx, usb: d.usb}
	r.update(reg_cr, 1, macGates, 0)
	d.tune(&r, ch, previous)
	r.update(reg_cr, 1, macGates, macRX)
	if r.err != nil {
		// The last USB request may have reached the radio before it failed.
		quiet := registers{ctx: context.Background(), usb: d.usb}
		quiet.update(reg_cr, 1, macGates, 0)
		return errors.Join(r.err, quiet.err)
	}
	d.channel = ch
	return nil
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

func (d *driver8821C) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.cancel != nil {
		d.cancel()
		<-d.done
		err = d.powerDown()
		d.cancel = nil
	}
	d.usb = nil
	return err
}
