package rtw88

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type monitorC struct {
	mu            sync.Mutex
	txMu          sync.Mutex
	ioMu          sync.Mutex // serializes bulk IN with tuning and register access
	firmwarePipe  func(*usr.USB) (sendFirmware, error)
	receiver      func(*usr.USB) (readUSB, error)
	sender        func(*usr.USB) (bulkWrite, error)
	usb           *usr.USB
	ctx           context.Context
	cancel        context.CancelFunc
	frames        chan usr.Frame
	done          chan struct{}
	channel       int
	chip          string
	checksumWords int
	tx            bulkWrite
	tune          func(*registers, int, int)
	rssi          func([]byte) int8
	adapt         func(*registers)
}

func newMonitorC(name string) monitorC {
	return newMonitorCWithChecksum(name, 16)
}

func newMonitorCWithChecksum(name string, checksumWords int) monitorC {
	return monitorC{chip: name, firmwarePipe: firmwarePipe, receiver: openRX, sender: openTX, checksumWords: checksumWords}
}

func (d *monitorC) Channels() []int               { return slices.Clone(channels8822B[:]) }
func (d *monitorC) Frames() <-chan usr.Frame      { return d.frames }
func (d *monitorC) Disconnected() <-chan struct{} { return d.done }
func (d *monitorC) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	ctx, tx, ch := d.ctx, d.tx, d.channel
	d.mu.Unlock()
	if ch == 0 {
		return errors.New("rtw88 monitor is closed")
	}
	return injectTX(ctx, &d.txMu, tx, mpdu, ch, d.checksumWords)
}

func (d *monitorC) start(ctx context.Context, r *registers) error {
	read, err := d.receiver(d.usb)
	if err != nil {
		return err
	}
	var tx bulkWrite
	if d.sender != nil {
		tx, err = d.sender(d.usb)
		if err != nil {
			return err
		}
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames, d.done = make(chan usr.Frame, 64), make(chan struct{})
	d.channel = 1
	d.tx = tx
	// openRX has already submitted one transfer. Finish opening the gate
	// before the reader begins its first timed wait, then let it own ioMu
	// before releasing the control lock to the first channel change.
	gate := uint32(macRX)
	if tx != nil {
		gate |= macTX
	}
	r.update(reg_cr, 1, macGates, gate)
	started := make(chan struct{})
	go d.receive(read, started)
	<-started
	if r.err != nil {
		d.cancel()
		<-d.done
		d.cancel = nil
		d.tx = nil
		return r.err
	}
	return nil
}

func (d *monitorC) receive(read readUSB, started chan struct{}) {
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
		if d.adapt != nil && time.Now().After(nextGain) && d.channel != 0 {
			r := registers{ctx: d.ctx, usb: d.usb}
			d.adapt(&r)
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
			for f := range decodeAggregate(buf[:n], usr.ChannelFreq(d.channel), d.rssi) {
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

func (d *monitorC) SetChannel(ch int, _ bool) error {
	if !slices.Contains(channels8822B[:], ch) {
		return fmt.Errorf("%s unsupported channel %d", d.chip, ch)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return fmt.Errorf("%s monitor closed", d.chip)
	}
	d.ioMu.Lock()
	defer d.ioMu.Unlock()
	select {
	case <-d.done:
		return fmt.Errorf("%s disconnected", d.chip)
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
	gate := uint32(macRX)
	if d.tx != nil {
		gate |= macTX
	}
	r.update(reg_cr, 1, macGates, gate)
	if r.err != nil {
		// The last USB request may have reached the radio before it failed.
		quiet := registers{ctx: context.Background(), usb: d.usb}
		quiet.update(reg_cr, 1, macGates, 0)
		return errors.Join(r.err, quiet.err)
	}
	d.channel = ch
	return nil
}

func (d *monitorC) closeWith(powerDown func() error) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.cancel != nil {
		d.cancel()
		<-d.done
		err = powerDown()
		d.cancel = nil
	}
	d.tx = nil
	d.usb = nil
	return err
}
