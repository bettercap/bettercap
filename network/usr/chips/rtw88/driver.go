package rtw88

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	for _, id := range ids8822B {
		usr.Register(usr.Device{VID: id[0], PID: id[1], Info: usr.Info{
			Name: "Realtek RTL8822BU", Bands: []int{2, 5}, NeedsFirmware: true, FirmwareName: "rtl8822bu_fw.bin",
			ActiveMonitor: usr.ActiveMonitorNone, ConflictingModules: []string{"rtw88_8822bu", "88x2bu"},
		}, New: func() usr.Driver {
			return &driver{firmwarePipe: firmwarePipe, receiver: openRX, sender: openTX, checksumWords: 16}
		}})
	}
}

type readUSB func(context.Context, []byte) (int, error)

func openRX(u *usr.USB) (readUSB, error) {
	ep, ok := u.Intf.Setting.Endpoints[0x84]
	if !ok || ep.TransferType != gousb.TransferTypeBulk || u.In == nil {
		return nil, errors.New("rtw88 requires WLAN bulk IN endpoint 4")
	}
	in, err := u.In(4)
	if err != nil {
		return nil, err
	}
	// Queue one transfer before enabling RX. Synchronous reads thereafter bound
	// in-flight data to one dwell, including through channel hopping.
	first, err := in.NewStream(32768, 1)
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

type driver struct {
	mu            sync.Mutex
	txMu          sync.Mutex
	usb           *usr.USB
	board         Board
	tables        radioTables
	firmwarePipe  func(*usr.USB) (sendFirmware, error)
	receiver      func(*usr.USB) (readUSB, error)
	sender        func(*usr.USB) (bulkWrite, error)
	checksumWords int
	tx            bulkWrite
	ctx           context.Context
	cancel        context.CancelFunc
	frames        chan usr.Frame
	done          chan struct{}
	tuned         atomic.Pointer[int]
	grant         uint32
	restoreGrant  bool
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return errors.New("RTL8822BU already prepared")
	}
	if err := checkLayout(u); err != nil {
		return err
	}
	b, err := Inspect8822BU(ctx, u)
	if err != nil {
		return err
	}
	tables, err := b.radioTables()
	if err != nil {
		return err
	}
	d.usb, d.board, d.tables = u, b, tables
	if progress != nil {
		progress(1, fmt.Sprintf("RTL8822BU cut %d, RFE %d, MAC %s", b.Cut, b.RFE, b.MAC))
	}
	return nil
}
func (d *driver) MAC() net.HardwareAddr         { return bytes.Clone(d.board.MAC) }
func (d *driver) Channels() []int               { return slices.Clone(channels8822B[:]) }
func (d *driver) Frames() <-chan usr.Frame      { return d.frames }
func (d *driver) Disconnected() <-chan struct{} { return d.done }
func (d *driver) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	ctx, tx, ch := d.ctx, d.tx, 0
	if p := d.tuned.Load(); p != nil {
		ch = *p
	}
	d.mu.Unlock()
	if ch == 0 {
		return errors.New("RTL8822BU monitor is closed")
	}
	return injectTX(ctx, &d.txMu, tx, mpdu, ch, d.checksumWords)
}

func (d *driver) antennaGrant(r *registers) {
	r.poll(0x1703, 1, 0x20, 0x20, 100*time.Millisecond)
	r.write(0x1700, 4, 0x800f0038)
	d.grant = r.read(reg_ltecoex_read_data, 4)
	if r.err != nil {
		return
	}
	d.restoreGrant = true
	r.poll(0x1703, 1, 0x20, 0x20, 100*time.Millisecond)
	r.write(reg_ltecoex_write_data, 4, 0x7700)
	r.write(0x1700, 4, 0xc00f0038)
}

func (r *registers) monitorFilters() {
	r.update(reg_cr+2, 1, 3, 0) // no associated interface on port 0
	r.write(reg_rcr, 4, 0x90000001)
	r.write(0x60f, 1, 5)
	r.update(0x115, 1, 15, 15)
	r.update(reg_wmac_option_function+4, 4, 3<<8, 1<<9)
	r.update(0x60f, 1, 0x80, 0x80)
	for _, addr := range [...]uint16{0x6a0, 0x6a2, 0x6a4} {
		r.write(addr, 2, 0xffff)
	}
}

func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb == nil || d.cancel != nil {
		return errors.New("prepare the RTL8822BU before opening capture")
	}
	fw, err := load8822B()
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
	r.powerOn(d.board.Cut)
	r.download(fw, send)
	r.initMAC()
	r.configureFirmware(d.board, send)
	r.initPHY(d.board, d.tables)
	r.usbRX()
	r.initReceiver(d.board)
	d.antennaGrant(&r)
	r.tune8822B(d.board, 1, 0)
	// Some cold synthesizers stay in the 5 GHz band. Recycle the band
	// switch and check the hardware lock before advertising the channel.
	for retry := 0; retry < 4 && r.err == nil && r.rfRead(0, 0x18)&0x8000 != 0; retry++ {
		r.delay(300 * time.Millisecond)
		r.tune8822B(d.board, 36, 1)
		r.tune8822B(d.board, 1, 36)
	}
	r.poll(0x2860, 4, 0x8000, 0, 100*time.Millisecond)
	if r.err != nil {
		return errors.Join(r.err, d.stop())
	}
	read, err := d.receiver(d.usb)
	if err != nil {
		return errors.Join(err, d.stop())
	}
	var tx bulkWrite
	if d.sender != nil {
		tx, err = d.sender(d.usb)
		if err != nil {
			return errors.Join(err, d.stop())
		}
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames, d.done = make(chan usr.Frame, 64), make(chan struct{})
	d.tx = tx
	ch := 1
	d.tuned.Store(&ch)
	go d.receive(read, &ch)
	r.monitorFilters()
	gate := uint32(macRX)
	if tx != nil {
		gate |= macTX
	}
	r.update(reg_cr, 1, macGates, gate)
	if r.err != nil {
		d.cancel()
		<-d.done
		d.cancel = nil
		d.tx = nil
		return errors.Join(r.err, d.stop())
	}
	return nil
}

func (d *driver) receive(read readUSB, epoch *int) {
	defer close(d.done)
	defer close(d.frames)
	ctx, stop := context.WithCancel(d.ctx)
	detectorDone := make(chan struct{})
	go d.trackDetector(ctx, detectorDone)
	defer func() { stop(); <-detectorDone }()
	buf := make([]byte, 32768)
	for ; ; epoch = d.tuned.Load() {
		n, err := read(d.ctx, buf)
		if err != nil || d.ctx.Err() != nil {
			return
		}
		if epoch == nil || epoch != d.tuned.Load() {
			continue
		}
		for f := range decode8822B(buf[:n], usr.ChannelFreq(*epoch)) {
			if epoch != d.tuned.Load() {
				break
			}
			select {
			case d.frames <- f:
			default:
			}
		}
	}
}

func (d *driver) SetChannel(ch int, _ bool) error {
	if !slices.Contains(channels8822B[:], ch) {
		return fmt.Errorf("RTL8822BU unsupported channel %d", ch)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return errors.New("RTL8822BU monitor closed")
	}
	select {
	case <-d.done:
		return errors.New("RTL8822BU disconnected")
	default:
	}
	previous := 0
	if epoch := d.tuned.Load(); epoch != nil {
		previous = *epoch
		if ch == previous {
			return nil
		}
	}
	d.tuned.Store(nil)
	r := registers{ctx: d.ctx, usb: d.usb}
	r.update(reg_cr, 1, macGates, 0)
	r.tune8822B(d.board, ch, previous)
	gate := uint32(macRX)
	if d.tx != nil {
		gate |= macTX
	}
	r.update(reg_cr, 1, macGates, gate)
	if r.err != nil {
		stop := registers{ctx: context.Background(), usb: d.usb}
		stop.update(reg_cr, 1, macGates, 0)
		return errors.Join(r.err, stop.err)
	}
	d.tuned.Store(&ch)
	return nil
}

func (d *driver) stop() error {
	d.tuned.Store(nil)
	r := registers{ctx: context.Background(), usb: d.usb}
	r.update(reg_cr, 1, macGates, 0)
	if d.restoreGrant {
		r.poll(0x1703, 1, 0x20, 0x20, 100*time.Millisecond)
		r.write(reg_ltecoex_write_data, 4, d.grant)
		r.write(0x1700, 4, 0xc00f0038)
		d.restoreGrant = false
	}
	off := registers{ctx: context.Background(), usb: d.usb}
	off.powerOff(d.board.Cut)
	return errors.Join(r.err, off.err)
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
