// Package ar7010 drives Atheros AR7010 USB adapters paired with AR9280/AR9287 radios.
package ar7010

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func init() {
	for _, id := range usbIDs {
		family := id.family
		bands := []int{2, 5}
		if family == "AR7010+AR9287" {
			bands = []int{2}
		}
		usr.Register(usr.Device{VID: id.vid, PID: id.pid, Info: usr.Info{
			Name: "Atheros " + family, Bands: bands, NeedsFirmware: true, FirmwareName: firmwareName,
			Reenumerates: true, ConflictingModules: []string{"ath9k_htc"}, ActiveMonitor: usr.ActiveMonitorNone,
		}, New: func() usr.Driver {
			return &driver{family: family, openCtrl: openControl, openRX: openRxPipe, openTX: openTxPipe}
		}})
	}
}

type driver struct {
	mu           sync.Mutex
	family       string
	awaitingBoot bool
	adapter      *Board
	control      *control
	link         *link
	usb          *usr.USB
	openCtrl     func(*usr.USB) (*control, error)
	openRX       func(*usr.USB) (readPipe, error)
	openTX       func(*usr.USB) (writePipe, error)
	ctx          context.Context
	cancel       context.CancelFunc
	frames       chan usr.Frame
	done         chan struct{}
	channel      int
	tuned        atomic.Int32
}

func quietPipe(err error) bool {
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, usbTransferTimeout) || errors.Is(err, usbTransferStall)
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.adapter != nil {
		return errors.New("AR7010: already prepared")
	}
	if u == nil || u.ControlOut == nil {
		return errors.New("AR7010: requires a claimed USB interface")
	}
	c, err := d.openCtrl(u)
	if err != nil {
		if d.awaitingBoot && disconnectedUSB(err) {
			return errors.Join(usr.ErrUSBRestart, err)
		}
		return err
	}
	return d.prepare(ctx, u, c, progress)
}

func (d *driver) prepare(ctx context.Context, u *usr.USB, c *control, progress usr.ProgressFunc) error {
	var b *Board
	var err error
	if d.awaitingBoot {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err = c.handshake(ctx); err != nil {
			if disconnectedUSB(err) {
				return errors.Join(usr.ErrUSBRestart, err)
			}
			return err
		}
		b, err = c.identify(ctx, d.family)
		if err != nil {
			return err
		}
		if err = c.powerOn(ctx); err != nil {
			return err
		}
	} else {
		// Probe for a freshly booted target's one-shot HTC READY first.
		listening, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
		ep, msg, err := c.receive(listening)
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil && ep == 0 && len(msg) >= 2 && be.Uint16(msg) == htcMsgReadyID {
			if err = c.connectServices(ctx, msg); err != nil {
				return err
			}
			b, err = c.identify(ctx, d.family)
			if err != nil {
				return err
			}
		} else if err != nil && !quietPipe(err) {
			return err
		} else {
			// Running firmware: try WMI without a handshake.
			c.endpoint = 1
			b, err = c.identify(ctx, d.family)
			if err != nil {
				// The target is in boot ROM; upload htc_7010.fw and reacquire USB.
				if progress != nil {
					progress(0.2, "loading AR7010 firmware")
				}
				if err := Download(ctx, u); err != nil {
					return err
				}
				d.awaitingBoot = true
				return usr.ErrUSBRestart
			}
		}
	}
	d.adapter, d.control, d.usb = b, c, u
	d.awaitingBoot = false
	if progress != nil {
		progress(1, fmt.Sprintf("AR7010 %s firmware %d.%d, MAC %s", b.family, b.FirmwareMajor, b.FirmwareMinor, b.MAC))
	}
	return nil
}

func (d *driver) MAC() net.HardwareAddr {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.adapter == nil {
		return nil
	}
	return bytes.Clone(d.adapter.MAC)
}

func (d *driver) Channels() []int {
	channels := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}
	if d.family == "AR7010+AR9280" {
		channels = append(channels, 36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 149, 153, 157, 161, 165)
	}
	return channels
}

func (d *driver) Frames() <-chan usr.Frame {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.frames
}
func (d *driver) Disconnected() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.done
}

func (d *driver) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	l, ctx := d.link, d.ctx
	d.mu.Unlock()
	if l == nil || ctx == nil {
		return errors.New("AR7010: transmitter is not open")
	}
	return l.inject(ctx, mpdu)
}

func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.adapter == nil || d.link != nil {
		return errors.New("AR7010: prepare before opening")
	}
	read, err := d.openRX(d.usb)
	if err != nil {
		return err
	}
	tx, err := d.openTX(d.usb)
	if err != nil {
		return err
	}
	l := &link{c: d.control, adapter: d.adapter}
	if err := l.configureMonitor(ctx, d.adapter, 1); err != nil {
		return err
	}
	l.tx = tx
	l.active = true
	ctx2, cancel := context.WithCancel(ctx)
	d.ctx, d.cancel = ctx2, cancel
	d.frames = make(chan usr.Frame, 64)
	d.done = make(chan struct{})
	d.link = l
	d.channel = 1
	d.tuned.Store(1)
	go d.receive(read)
	return nil
}

func (d *driver) SetChannel(channel int, _ bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.link == nil || d.ctx == nil {
		return errors.New("AR7010: monitor is closed")
	}
	select {
	case <-d.done:
		return errors.New("AR7010: monitor disconnected")
	default:
	}
	if err := d.link.tune(d.ctx, channel); err != nil {
		return err
	}
	d.channel = channel
	d.tuned.Store(int32(channel))
	return nil
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.link != nil {
		d.link.mu.Lock()
		d.link.active = false
		d.link.tx = nil
		d.link.mu.Unlock()
		if d.cancel != nil {
			d.cancel()
		}
		if d.done != nil {
			<-d.done
		}
		_, err = d.control.command(context.Background(), wmiStopRecv, nil)
		d.link = nil
	}
	d.ctx, d.cancel = nil, nil
	d.adapter = nil
	d.control = nil
	d.usb = nil
	d.frames, d.done = nil, nil
	d.awaitingBoot = false
	return err
}
