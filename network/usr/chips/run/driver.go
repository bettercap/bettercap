// Package run implements a userland driver for the Ralink/MediaTek RT2xxx and
// RT3xxx USB family (rt2800usb / run(4)).
//
// Ported from FreeBSD's sys/dev/usb/wlan/if_run.{c,h} and if_runvar.h, which
// are distributed under the ISC license (see PROVENANCE.md). Only the
// monitor mode paths are ported: no STA/AP state machine, no rate control, no
// crypto offload, 20MHz channels only. That is all bettercap needs and it is
// what makes the port tractable.
package run

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/gousb"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	vendorRalink = 0x148f
)

var deviceInfo = usr.Info{
	Name:               "Ralink RT3070/RT3572",
	Bands:              []int{2},
	ConflictingModules: []string{"rt2800usb", "rt2870sta", "rt3070sta"},
	NeedsFirmware:      true,
	FirmwareName:       firmwareFile,
	ActiveMonitor:      usr.ActiveMonitorNone,
}

func init() {
	// Only the MAC revisions this port actually implements. A device that
	// reports a different revision fails in Prepare with a clear message
	// instead of half-working.
	info := deviceInfo
	info.ReceiveOnly = true
	for _, pid := range []uint16{0x3c16, 0x3c0a} { // D-Link DWA-125 A2 and DWA-140 B2
		usr.Register(usr.Device{VID: 0x07d1, PID: pid, Info: info, New: func() usr.Driver { return &Driver{receiveOnly: true} }})
	}
	for _, pid := range []uint16{0x3070, 0x3071, 0x3072, 0x3572} {
		usr.Register(usr.Device{
			VID:  vendorRalink,
			PID:  pid,
			Info: deviceInfo,
			New:  func() usr.Driver { return &Driver{} },
		})
	}
}

// Driver is one Ralink chip instance.
type Driver struct {
	usb *usr.USB

	receiveOnly bool   // passive RT30xx profiles
	monitorMAC  uint16 // expected MAC silicon for receive-only profiles
	macVer      uint16
	macRev      uint16
	rfRev       uint16
	mac         net.HardwareAddr

	iqControl uint16 // EEPROM bytes for RF I/Q compensation
	freq      uint8
	ntxchains uint8
	nrxchains uint8
	rf24      uint8 // calibrated 20MHz RF filter value (reg 24/31)

	ext2ghzLNA bool
	ext5ghzLNA bool
	patchDAC   bool
	txmixgain  uint8
	txmixgain5 uint8

	lna      [4]uint8
	txpow1   [54]int8
	txpow2   [54]int8
	txpow20  [5]uint32
	rssi2ghz [3]int8
	rssi5ghz [3]int8

	bbp [10]bbpEntry
	rf  [10]rfEntry

	// RT3572 saves BBP 25/26 during RF init and restores them when tuning
	// a 2.4GHz channel.
	bbp25 uint8
	bbp26 uint8

	srom sromReader

	channels       []int
	channel        atomic.Int32
	tuneGeneration atomic.Uint64

	out    *gousb.OutEndpoint
	frames chan usr.Frame
	done   chan struct{}

	ctx    context.Context
	cancel context.CancelFunc

	open      atomic.Bool
	closed    atomic.Bool
	mu        sync.Mutex
	rxMu      sync.Mutex
	txSuccess uint64
	txSeq     uint16
	txMu      sync.Mutex
	progress  usr.ProgressFunc
}

// Prepare identifies the chip and reads the ROM. It mirrors run_attach() and
// run_read_eeprom(), minus everything net80211 related.
func (d *Driver) Prepare(ctx context.Context, usb *usr.USB, progress usr.ProgressFunc) error {
	d.usb = usb
	d.progress = progress
	if d.progress == nil {
		d.progress = func(float64, string) {}
	}

	var ver uint32
	var err error

	// "wait for the chip to settle": the 8051 boot ROM answers register
	// reads before any firmware is loaded, but not immediately.
	for i := 0; i < 100; i++ {
		if ver, err = d.read(rt2860ASICVerID); err == nil && ver != 0 && ver != 0xffffffff {
			break
		}
		d.delay(10)
	}
	if ver == 0 || ver == 0xffffffff {
		return fmt.Errorf("run: timeout waiting for NIC to initialize (last error: %v)", err)
	}

	d.macVer = uint16(ver >> 16)
	d.macRev = uint16(ver & 0xffff)

	if d.monitorMAC != 0 {
		if d.macVer != d.monitorMAC {
			return fmt.Errorf("run: expected RT%04X silicon, found RT%04X", d.monitorMAC, d.macVer)
		}
	} else {
		switch d.macVer {
		case 0x3070, 0x3071, 0x3072, 0x3572:
		default:
			return fmt.Errorf("run: MAC/BBP RT%04X rev 0x%04X is not supported by this port yet (RT3070/3071/3072/3572 only)",
				d.macVer, d.macRev)
		}
	}

	if err := d.readEEPROM(); err != nil {
		return fmt.Errorf("run: could not read ROM: %w", err)
	}

	d.channels = d.supportedChannels()

	d.progress(1, fmt.Sprintf("RT%04X rev 0x%04X, %s, %dT%dR, %s",
		d.macVer, d.macRev, rfName(d.rfRev), d.ntxchains, d.nrxchains, d.mac))

	return nil
}

// MAC implements usr.Driver.
func (d *Driver) MAC() net.HardwareAddr { return d.mac }

// Channels implements usr.Driver.
func (d *Driver) Channels() []int { return d.channels }

func (d *Driver) supportedChannels() []int {
	if d.macVer == 0x5592 {
		chans := make([]int, 0, len(pll5592))
		for ch := range pll5592 {
			chans = append(chans, ch)
		}
		slices.Sort(chans)
		return chans
	}
	chans := make([]int, 0, 54)

	dualBand := d.rfRev == rt2860RF2850 || d.rfRev == rt2860RF2750 || d.rfRev == rt3070RF3052

	for i := range d.tuningTableSize() {
		ch := int(rf2850[i].channel)
		if ch <= 14 || dualBand {
			chans = append(chans, ch)
		}
	}

	slices.Sort(chans)
	return chans
}

// Open loads the firmware, runs the init path and starts the RX reader.
func (d *Driver) Open(ctx context.Context) error {
	return d.openReceiver(ctx, d.openRXEndpoint)
}

type readBulk func(context.Context, []byte) (int, error)

func (d *Driver) openRXEndpoint() (readBulk, error) {
	num := 1
	if d.usb.Intf != nil {
		num = 0
		for _, ep := range d.usb.Intf.Setting.Endpoints {
			if ep.Direction == gousb.EndpointDirectionIn && ep.TransferType == gousb.TransferTypeBulk && (num == 0 || ep.Number < num) {
				num = ep.Number
			}
		}
		if num == 0 {
			return nil, errors.New("run: missing bulk IN endpoint")
		}
	}
	if d.usb.In == nil {
		return nil, errors.New("run: USB interface has no bulk IN accessor")
	}
	ep, err := d.usb.In(num)
	if err != nil {
		return nil, fmt.Errorf("run: opening bulk IN endpoint %d: %w", num, err)
	}
	if ep == nil {
		return nil, fmt.Errorf("run: missing bulk IN endpoint %d", num)
	}
	return ep.ReadContext, nil
}

func (d *Driver) openReceiver(ctx context.Context, openRX func() (readBulk, error)) (err error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.open.Load() {
		return errors.New("run: already open")
	}

	if d.monitorMAC != 0 || d.receiveOnly {
		defer func() {
			if err != nil {
				err = errors.Join(err, d.stopMonitor53xx())
			}
		}()
	}
	// Quiesce the MAC before touching firmware: the boot ROM (or a kernel
	// driver that ran before us) may have left DMA running.
	d.progress(0.1, "resetting MAC")
	if err := d.stopMAC(); err != nil {
		return fmt.Errorf("run: reset: %w", err)
	}

	d.progress(0.2, "loading firmware")
	if err := d.loadFirmware(); err != nil {
		return fmt.Errorf("run: firmware: %w", err)
	}

	d.progress(0.5, "initializing chip")
	if err := d.initChip(); err != nil {
		return fmt.Errorf("run: init: %w", err)
	}

	read, err := openRX()
	if err != nil {
		return err
	}

	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames = make(chan usr.Frame, 64)
	d.done = make(chan struct{})
	d.open.Store(true)

	go d.rxLoop(read)

	d.progress(1, "monitor mode ready")
	return nil
}

// Frames implements usr.Driver.
func (d *Driver) Frames() <-chan usr.Frame { return d.frames }

// SetChannel implements usr.Driver.
func (d *Driver) SetChannel(channel int, scan bool) error {
	d.txMu.Lock()
	defer d.txMu.Unlock()
	if d.monitorMAC != 0 {
		if !d.open.Load() || d.closed.Load() {
			return errors.New("run: receiver is closed")
		}
		if !slices.Contains(d.channels, channel) {
			return fmt.Errorf("RT%04X: unsupported channel %d", d.macVer, channel)
		}
		d.tuneGeneration.Add(1)
		d.channel.Store(0)
		if err := d.write(RT2860_MAC_SYS_CTRL, 0); err != nil {
			return err
		}
		if err := d.tuneMonitor(channel); err != nil {
			return err
		}
		if err := d.write(RT2860_MAC_SYS_CTRL, RT2860_MAC_RX_EN); err != nil {
			d.channel.Store(0)
			return err
		}
		return nil
	}
	return d.setChannel(channel)
}

// Close implements usr.Driver.
func (d *Driver) Close() error {
	d.mu.Lock()
	if d.closed.Swap(true) {
		d.mu.Unlock()
		return nil
	}
	d.mu.Unlock()

	if d.cancel != nil {
		d.cancel()
	}
	// The interface owns the endpoints: they are released when the radio
	// closes the USB interface.
	if d.done != nil {
		<-d.done
	}
	if (d.monitorMAC != 0 || d.receiveOnly) && d.open.Load() {
		d.txMu.Lock()
		defer d.txMu.Unlock()
		return d.stopMonitor53xx()
	}

	return nil
}

// TXCount accumulates the clear-on-read success field of TX_STA_CNT1.
func (d *Driver) TXCount() (uint64, error) {
	if d.monitorMAC != 0 {
		return 0, errors.ErrUnsupported
	}
	d.txMu.Lock()
	defer d.txMu.Unlock()
	val, err := d.read(RT2860_TX_STA_CNT1)
	if err != nil {
		return 0, err
	}
	d.txSuccess += uint64(uint16(val))
	return d.txSuccess, nil
}

func (d *Driver) delay(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}
