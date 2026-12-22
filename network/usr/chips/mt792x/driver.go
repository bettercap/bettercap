package mt792x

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

var usbFamilies = []struct {
	vid, pid uint16
	f        Family
}{
	{0x0e8d, 0x7961, MT7921AU}, {0x3574, 0x6211, MT7921AU}, {0x0846, 0x9060, MT7921AU}, {0x0846, 0x9065, MT7921AU}, {0x35bc, 0x0107, MT7921AU},
	{0x0e8d, 0x7925, MT7925AU}, {0x0846, 0x9072, MT7925AU},
}

func init() {
	for _, id := range usbFamilies {
		module, fw := "mt7921u", "WIFI_RAM_CODE_MT7961_1.bin"
		if id.f == MT7925AU {
			module, fw = "mt7925u", "WIFI_RAM_CODE_MT7925_1_1.bin"
		}
		usr.Register(usr.Device{VID: id.vid, PID: id.pid, InterfaceClass: gousb.ClassVendorSpec,
			Info: usr.Info{Name: "MediaTek " + id.f.String(), Bands: []int{2, 5}, NeedsFirmware: true, FirmwareName: fw,
				ReceiveOnly: true, ActiveMonitor: usr.ActiveMonitorNone, ConflictingModules: []string{module}},
			New: func() usr.Driver { return &driver{f: id.f, connect: openBus} },
		})
	}
}

type chipBus struct {
	ctrl                     controlTransfer
	read, commands, firmware bulkTransfer
	maxPacket                int
}

func openBus(u *usr.USB) (chipBus, error) {
	if u == nil || u.Dev == nil || u.In == nil || u.Out == nil {
		return chipBus{}, errors.New("MT792x: claim the WLAN interface first")
	}
	read, write, err := receiverEndpoints(u)
	if err != nil {
		return chipBus{}, err
	}
	fw, err := u.Out(EP_OUT_FW)
	if err != nil {
		return chipBus{}, err
	}
	return chipBus{u.Dev.Control, read, write, fw.WriteContext, fw.Desc.MaxPacketSize}, nil
}

func (bus *chipBus) reset(f Family) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	r := registers{ctx: ctx, ctrl: bus.ctrl}
	return r.resetWLAN(f)
}

// The factory MAC is available only after the firmware is running. Prepare
// boots a cold chip and leaves it ready for Open, without enabling monitor RX.
func (bus *chipBus) prepare(ctx context.Context, b Board) (caps Capabilities, seq byte, err error) {
	r := registers{ctx: ctx, ctrl: bus.ctrl}
	if b.PowerState == MT_TOP_MISC2_FW_N9_RDY {
		if r.read(MT_WFDMA_DUMMY_CR)&MT_WFDMA_NEED_REINIT == 0 {
			r.dma(b.Family, true)
		}
		if r.err != nil {
			return Capabilities{}, 0, r.err
		}
		if err = drain(ctx, bus.read); err != nil {
			return
		}
		caps, err = queryCapabilities(ctx, b.Family, bus.read, bus.commands)
		return caps, 1, err
	}
	if b.PowerState != 0 {
		return Capabilities{}, 0, fmt.Errorf("%s MCU partly powered (state %d)", b.Family, b.PowerState)
	}
	i, err := loadImages(b.Family)
	if err != nil {
		return
	}
	if ctx.Err() != nil {
		return Capabilities{}, 0, ctx.Err()
	}
	m := startMCU(ctx, b.Family, bus.read, bus.commands, nil)
	caps, err = coldFirmware(ctx, &r, download{m, bus.firmware, bus.maxPacket}, i)
	m.close()
	if err != nil {
		return Capabilities{}, 0, errors.Join(err, bus.reset(b.Family))
	}
	return caps, m.seq, nil
}

type driver struct {
	mu      sync.Mutex
	f       Family
	connect func(*usr.USB) (chipBus, error)
	bus     *chipBus
	board   Board
	caps    Capabilities
	seq     byte
	m       *mcu
	ctx     context.Context
	ch      atomic.Int32
	frames  chan usr.Frame
	done    chan struct{}
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.bus != nil {
		return fmt.Errorf("%s already prepared", d.f)
	}
	bus, err := d.connect(u)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	b, err := identify(d.f, bus.ctrl)
	if err != nil {
		return err
	}
	if progress != nil {
		progress(.1, "Reading "+d.f.String()+" firmware capabilities")
	}
	caps, seq, err := bus.prepare(ctx, b)
	if err != nil {
		return err
	}
	if !caps.Band2GHz && !caps.Band5GHz {
		err = fmt.Errorf("%s has no supported monitor band", d.f)
		if b.PowerState == 0 {
			err = errors.Join(err, bus.reset(d.f))
		}
		return err
	}
	d.bus, d.board, d.caps, d.seq = &bus, b, caps, seq
	if progress != nil {
		progress(1, fmt.Sprintf("%s rev %02x, MAC %s", d.f, b.Revision, caps.MAC))
	}
	return nil
}

func (d *driver) Channels() []int { d.mu.Lock(); defer d.mu.Unlock(); return d.caps.channels() }
func (d *driver) MAC() net.HardwareAddr {
	d.mu.Lock()
	defer d.mu.Unlock()
	return bytes.Clone(d.caps.MAC)
}
func (d *driver) InjectFrame([]byte) error      { return errors.ErrUnsupported }
func (d *driver) Frames() <-chan usr.Frame      { d.mu.Lock(); defer d.mu.Unlock(); return d.frames }
func (d *driver) Disconnected() <-chan struct{} { d.mu.Lock(); defer d.mu.Unlock(); return d.done }

func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.bus == nil || d.m != nil {
		return fmt.Errorf("prepare %s before opening capture", d.f)
	}
	frames, done := make(chan usr.Frame, 64), make(chan struct{})
	mask := d.caps.AntennaMask
	d.ch.Store(0)
	m := startMCU(ctx, d.f, d.bus.read, d.bus.commands, func(data []byte) {
		ch := int(d.ch.Load())
		if ch == 0 {
			return
		}
		if frame, ok := decode(d.f, data, mask); ok {
			frame.Freq = usr.ChannelFreq(ch)
			select {
			case frames <- frame:
			default:
			}
		}
	})
	m.seq = d.seq
	ch := d.caps.channels()[0]
	r := registers{ctx: ctx, ctrl: d.bus.ctrl}
	if err := m.configure(&r, d.caps, ch); err != nil {
		m.close()
		// A failed configuration may have altered the sniffer, even on a warm board.
		resetErr := d.bus.reset(d.f)
		d.bus = nil
		return errors.Join(err, resetErr)
	}
	d.m, d.ctx, d.frames, d.done = m, ctx, frames, done
	d.ch.Store(int32(ch))
	go func() { <-m.done; close(frames); close(done) }()
	return nil
}

func (d *driver) SetChannel(ch int, _ bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.m == nil {
		return fmt.Errorf("%s monitor closed", d.f)
	}
	if !slices.Contains(d.caps.channels(), ch) {
		return fmt.Errorf("%s unsupported channel %d", d.f, ch)
	}
	select {
	case <-d.m.done:
		return d.m.readErr
	default:
	}
	if d.ch.Load() == int32(ch) {
		return nil
	}
	d.ch.Store(0)
	if err := d.m.tune(d.ctx, ch); err != nil {
		return err
	}
	d.ch.Store(int32(ch))
	return nil
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ch.Store(0)
	if d.bus == nil {
		return nil
	}
	var err error
	if d.m != nil {
		if d.board.PowerState != 0 {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			_, err = d.m.send(ctx, d.f.profile().disable, true, 0)
			cancel()
		}
		d.m.close()
		<-d.done
		d.m = nil
	}
	if d.board.PowerState == 0 {
		err = errors.Join(err, d.bus.reset(d.f))
	}
	d.bus = nil
	return err
}
