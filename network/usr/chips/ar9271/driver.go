package ar9271

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	for _, id := range usbIDs {
		usr.Register(usr.Device{VID: uint16(id >> 16), PID: uint16(id), Info: usr.Info{
			Name: "Atheros AR9271", Bands: []int{2}, ConflictingModules: []string{"ath9k_htc"}, NeedsFirmware: true, FirmwareName: firmware_name,
			Reenumerates: true, ActiveMonitor: usr.ActiveMonitorNone,
		}, New: func() usr.Driver { return &driver{} }})
	}
}

type driver struct {
	mu           sync.Mutex
	awaitingBoot bool
	adapter      *Adapter
	receiver     *Receiver
	channel      int
	ctx          context.Context
	cancel       context.CancelFunc
	workerDone   chan struct{}
	frames       chan usr.Frame
	disconnected chan struct{}
	finishOnce   sync.Once
}

func disconnectedUSB(err error) bool {
	return errors.Is(err, gousb.ErrorNoDevice) || errors.Is(err, gousb.TransferNoDevice)
}

func quietPipe(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, gousb.TransferTimedOut) || errors.Is(err, gousb.ErrorTimeout) ||
		errors.Is(err, gousb.TransferStall) || errors.Is(err, gousb.ErrorPipe)
}

// A freshly rebooted target announces READY once. An established target
// answers WMI on its first allocated service. Probe both before entering the ROM path.
func (c *control) discover(ctx context.Context) (board *Board, fresh bool, err error) {
	listening, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	ep, msg, err := c.receive(listening)
	cancel()
	if ctx.Err() != nil {
		return nil, false, ctx.Err()
	}
	if err != nil && !quietPipe(err) {
		return nil, false, err
	}
	heardTarget := err == nil
	if heardTarget && ep == 0 && len(msg) >= 2 && be.Uint16(msg) == htc_msg_ready_id {
		if err := c.connectServices(ctx, msg); err != nil {
			return nil, false, err
		}
		b, err := c.identify(ctx, true)
		return b, true, err
	}
	c.endpoint = 1
	for range 3 {
		probe, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
		v, err := c.reg(probe, ar_srev)
		cancel()
		if ctx.Err() != nil {
			return nil, false, ctx.Err()
		}
		if err == nil {
			if v&ar_srev_id != ar_srev_id || (v&ar_srev_version2)>>ar_srev_type2_s != ar_srev_version_9271 {
				return nil, false, fmt.Errorf("unexpected AR9271 silicon revision %#08x", v)
			}
			b, err := c.identify(ctx, false)
			return b, false, err
		}
		if !quietPipe(err) {
			return nil, false, err
		}
	}
	if heardTarget {
		return nil, false, errors.New("AR9271 firmware is running but its control service did not respond")
	}
	return nil, false, nil
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.adapter != nil {
		return errors.New("AR9271 is already prepared")
	}
	if u == nil || u.In == nil || u.Out == nil || u.ControlOut == nil {
		return errors.New("AR9271 requires a claimed USB interface")
	}
	c, err := openControl(u)
	if err != nil {
		if d.awaitingBoot && disconnectedUSB(err) {
			return errors.Join(usr.ErrUSBRestart, err)
		}
		return err
	}
	return d.prepare(ctx, u, c, progress)
}

func (d *driver) prepare(ctx context.Context, u *usr.USB, c *control, progress usr.ProgressFunc) error {
	var err error
	fresh := d.awaitingBoot
	var board *Board
	if fresh {
		board, err = c.inspect(ctx, true)
	} else {
		board, fresh, err = c.discover(ctx)
	}
	if err != nil {
		return fmt.Errorf("AR9271 prepare: %w", err)
	}
	if board == nil {
		if progress != nil {
			progress(0.2, "loading AR9271 firmware")
		}
		if err := Download(ctx, u); err != nil {
			return err
		}
		d.awaitingBoot = true
		return usr.ErrUSBRestart
	}
	d.adapter = makeAdapter(c, board, u, fresh)
	d.awaitingBoot = false
	if progress != nil {
		progress(1, fmt.Sprintf("AR9271 firmware %d.%d, factory MAC %s", board.FirmwareMajor, board.FirmwareMinor, board.MAC))
	}
	return nil
}

func (d *driver) MAC() net.HardwareAddr {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.adapter == nil {
		return nil
	}
	return bytes.Clone(d.adapter.Board.MAC)
}
func (d *driver) Channels() []int          { return []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14} }
func (d *driver) Frames() <-chan usr.Frame { d.mu.Lock(); defer d.mu.Unlock(); return d.frames }
func (d *driver) Disconnected() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.disconnected
}
func (d *driver) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	a, ctx := d.adapter, d.ctx
	open := d.receiver != nil
	d.mu.Unlock()
	if !open || a == nil || ctx == nil {
		return errors.New("AR9271 transmitter is not open")
	}
	return a.inject(ctx, mpdu)
}

func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.adapter == nil || d.receiver != nil {
		return errors.New("AR9271 receiver must be prepared before opening")
	}
	r, err := d.adapter.StartMonitor(ctx, 1)
	if err != nil {
		return err
	}
	d.ctx = ctx
	d.frames = make(chan usr.Frame, 64)
	d.disconnected = make(chan struct{})
	d.finishOnce = sync.Once{}
	d.launch(r, 1)
	return nil
}

func (d *driver) launch(r *Receiver, channel int) {
	ctx, cancel := context.WithCancel(d.ctx)
	done := make(chan struct{})
	d.cancel, d.receiver, d.workerDone, d.channel = cancel, r, done, channel
	go func() {
		defer close(done)
		_ = r.Run(ctx, func(f usr.Frame) {
			select {
			case d.frames <- f:
			default:
			}
		})
		if ctx.Err() == nil || d.ctx.Err() != nil {
			d.finish()
		}
	}()
}

func (d *driver) finish() {
	d.finishOnce.Do(func() { close(d.frames); close(d.disconnected) })
}

func (d *driver) stopCapture() error {
	d.cancel()
	<-d.workerDone
	err := d.receiver.Close()
	d.receiver = nil
	d.channel = 0
	return err
}

func (d *driver) SetChannel(channel int, _ bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.receiver == nil {
		return errors.New("AR9271 receiver is closed")
	}
	if channel < 1 || channel > 14 {
		return fmt.Errorf("unsupported AR9271 channel %d", channel)
	}
	select {
	case <-d.disconnected:
		return errors.New("AR9271 capture ended")
	default:
	}
	if channel == d.channel {
		return nil
	}
	if err := d.stopCapture(); err != nil {
		d.finish()
		return err
	}
	select {
	case <-d.disconnected:
		return errors.New("AR9271 capture ended during tune")
	default:
	}
	// A separate stream per tune prevents a split USB record crossing channel boundaries.
	r, err := d.adapter.StartMonitor(d.ctx, channel)
	if err != nil {
		d.finish()
		return err
	}
	d.launch(r, channel)
	return nil
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.receiver != nil {
		err = d.stopCapture()
	}
	if d.frames != nil {
		d.finish()
	}
	d.adapter = nil
	d.awaitingBoot = false
	return err
}
