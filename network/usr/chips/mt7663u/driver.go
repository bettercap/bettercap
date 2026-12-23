// Package mt7663u implements the MediaTek MT7663U USB WLAN transport.
package mt7663u

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func init() {
	for _, id := range [][2]uint16{{0x0e8d, 0x7663}, {0x043e, 0x310c}} {
		usr.Register(usr.Device{VID: id[0], PID: id[1], InterfaceClass: gousb.ClassVendorSpec, Info: usr.Info{
			Name: "MediaTek MT7663U", Bands: []int{2, 5}, NeedsFirmware: true, FirmwareName: "mediatek/mt7663pr2h_rebb.bin",
			ConflictingModules: []string{"mt7663u", "mt7615e"}, ActiveMonitor: usr.ActiveMonitorNone,
		}, New: func() usr.Driver { return &driver{open: openPipes, openCmd: openCmdPipe} }})
	}
}

type driver struct {
	mu       sync.Mutex
	txMu     sync.Mutex
	mcuMu    sync.Mutex
	usb      *usr.USB
	open     func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error)
	openCmd  func(*usr.USB) (bulkRead, error)
	read     bulkRead
	cmdRead  bulkRead
	cmd, tx  bulkWrite
	ctx      context.Context
	cancel   context.CancelFunc
	frames   chan usr.Frame
	done     chan struct{}
	channel  int
	mac      net.HardwareAddr
	eeprom   []byte
	revision byte
	mcuSeq   byte
	tuned    atomic.Int32
}

func (r registers) identify() (net.HardwareAddr, byte, []byte, error) {
	rev, err := r.read(mt7663HWRev)
	if err != nil {
		return nil, 0, nil, err
	}
	id, err := r.read(mt7663HWChipID)
	if err != nil {
		return nil, 0, nil, err
	}
	if uint16(id&0xffff) != 0x7663 {
		return nil, 0, nil, fmt.Errorf("mt7663u: unexpected chip ID %#08x", id)
	}
	eeprom, err := r.eeprom()
	if err != nil {
		return nil, 0, nil, err
	}
	if binary.LittleEndian.Uint16(eeprom) != 0x7663 {
		return nil, 0, nil, fmt.Errorf("mt7663u: invalid eFuse signature %#04x", binary.LittleEndian.Uint16(eeprom))
	}
	mac := bytes.Clone(eeprom[4:10])
	if mac[0]&1 != 0 || bytes.Equal(mac, make([]byte, 6)) {
		return nil, 0, nil, fmt.Errorf("mt7663u: invalid factory MAC %s", mac)
	}
	return mac, byte(rev), eeprom, nil
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return errors.New("mt7663u: already prepared")
	}
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return errors.New("mt7663u: missing USB device")
	}
	mac, rev, eeprom, err := (registers{ctx: ctx, usb: u}).identify()
	if err != nil {
		return err
	}
	d.usb, d.mac, d.revision, d.eeprom = u, mac, rev, eeprom
	if progress != nil {
		progress(1, fmt.Sprintf("MT7663U rev %02x, MAC %s", rev, mac))
	}
	return nil
}

func (d *driver) MAC() net.HardwareAddr { return bytes.Clone(d.mac) }
func (d *driver) Channels() []int {
	return []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, 149, 153, 157, 161, 165}
}
func (d *driver) Frames() <-chan usr.Frame      { d.mu.Lock(); defer d.mu.Unlock(); return d.frames }
func (d *driver) Disconnected() <-chan struct{} { d.mu.Lock(); defer d.mu.Unlock(); return d.done }

func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb == nil || d.cancel != nil {
		return errors.New("mt7663u: prepare before opening")
	}
	if d.openCmd == nil {
		return errors.New("mt7663u: missing command endpoint opener")
	}
	read, cmd, tx, err := d.open(d.usb)
	if err != nil {
		return err
	}
	cmdRead, err := d.openCmd(d.usb)
	if err != nil {
		return err
	}
	patch, n9, err := loadFirmware()
	if err != nil {
		return err
	}
	r := registers{ctx: ctx, usb: d.usb}
	if err := r.write(mt7663UdmaTXQsel, mt7663FwDLEna); err != nil {
		return err
	}
	if err := r.powerOn(); err != nil {
		return err
	}
	if err := r.dmaSchedInit(); err != nil {
		return err
	}
	d.read, d.cmd, d.tx, d.cmdRead = read, cmd, tx, cmdRead
	d.mcuSeq = 0
	fail := func(err error) error {
		d.read, d.cmd, d.tx, d.cmdRead = nil, nil, nil, nil
		cleanup := registers{ctx: context.Background(), usb: d.usb}
		_ = cleanup.update(mt7663UdmaWLCfg0, mt7663WLRxEn|mt7663WLTxEn, 0)
		_ = cleanup.update(mt7663UdmaTXQsel, mt7663FwDLEna, 0)
		return err
	}
	if err := d.downloadFirmware(ctx, patch, n9); err != nil {
		return fail(err)
	}
	if err := r.update(mt7663UdmaTXQsel, mt7663FwDLEna, 0); err != nil {
		return fail(err)
	}
	if err := d.configureMonitor(ctx, d.eeprom, 1); err != nil {
		return fail(err)
	}
	if err := r.update(mt7663UdmaWLCfg0, 0, mt7663WLRxEn|mt7663WLTxEn|mt7663WLRxMPszPad0|mt7663Tick1usEn); err != nil {
		return fail(err)
	}
	if err := r.update(mt7663UdmaWLCfg0, 0, 1<<21); err != nil { // RX aggregation
		return fail(err)
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.channel = 1
	d.tuned.Store(1)
	d.frames, d.done = make(chan usr.Frame, 64), make(chan struct{})
	go d.receive()
	return nil
}

func (d *driver) SetChannel(ch int, _ bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return errors.New("mt7663u: monitor is closed")
	}
	select {
	case <-d.done:
		return errors.New("mt7663u: monitor disconnected")
	default:
	}
	if ch < 1 || ch > 165 || (ch > 14 && ch < 36) {
		return fmt.Errorf("mt7663u: unsupported channel %d", ch)
	}
	if ch == d.channel {
		return nil
	}
	old := d.channel
	d.tuned.Store(0)
	if err := d.tuneMCU(d.ctx, ch); err != nil {
		d.tuned.Store(int32(old))
		return err
	}
	d.channel = ch
	d.tuned.Store(int32(ch))
	return nil
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.cancel != nil {
		d.cancel()
		<-d.done
		d.tuned.Store(0)
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		err = d.stopMonitor(ctx)
		cancel()
		d.cancel = nil
	}
	if d.usb != nil {
		_ = (registers{ctx: context.Background(), usb: d.usb}).update(mt7663UdmaWLCfg0, mt7663WLRxEn|mt7663WLTxEn, 0)
	}
	d.read, d.cmd, d.tx, d.cmdRead = nil, nil, nil, nil
	d.channel = 0
	d.tuned.Store(0)
	d.usb = nil
	d.eeprom = nil
	return err
}
