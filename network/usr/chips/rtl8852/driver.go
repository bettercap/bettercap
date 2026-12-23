// Package rtl8852 implements USB bring-up, RX, channel control and TX for
// Realtek RTL8852AU/BU AX adapters.
package rtl8852

import (
	"bytes"
	"context"
	"crypto/rand"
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
	for _, entry := range []struct {
		ids [][2]uint16
		f   family
	}{{ids8852AU[:], family8852A}, {ids8852BU[:], family8852B}} {
		for _, id := range entry.ids {
			f := entry.f
			name := f.String()
			modules := []string{"rtw89_8852au"}
			if f == family8852B {
				modules = []string{"rtw89_8852bu"}
			}
			usr.Register(usr.Device{VID: id[0], PID: id[1], InterfaceClass: gousb.ClassVendorSpec, Info: usr.Info{
				Name: "Realtek " + name, Bands: []int{2, 5}, NeedsFirmware: true, FirmwareName: f.firmware(),
				ConflictingModules: modules, ActiveMonitor: usr.ActiveMonitorNone,
			}, New: func() usr.Driver { return &driver{f: f, open: openPipes} }})
		}
	}
}

type driver struct {
	mu      sync.Mutex
	txMu    sync.Mutex
	f       family
	usb     *usr.USB
	open    func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error)
	read    bulkRead
	tx, fw  bulkWrite
	ctx     context.Context
	cancel  context.CancelFunc
	frames  chan usr.Frame
	done    chan struct{}
	channel int
	cut     uint8
	rfe     byte
	trim    powerTrimInfo
	address net.HardwareAddr
	ch      atomic.Int32
}

func (d *driver) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb != nil {
		return errors.New("RTL8852: already prepared")
	}
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return errors.New("RTL8852: missing WLAN control endpoint")
	}
	r := registers{ctx: ctx, u: u}
	cut, err := r.inspect()
	if err != nil {
		return err
	}
	if progress != nil {
		progress(0.1, "Powering up "+d.f.String())
	}
	if err := r.powerOn(d.f, cut); err != nil {
		return errors.Join(err, r.shutdown())
	}
	mac, rfe, _, _, efErr := r.readEFuse(d.f)
	var trim powerTrimInfo
	phycapErr := error(nil)
	if efErr == nil {
		var phycap []byte
		phycap, phycapErr = r.dumpPhycap(d.f)
		if phycapErr == nil {
			trim = parsePhycap(phycap, d.f)
		}
	}
	shutErr := r.shutdown()
	if efErr != nil && !errors.Is(efErr, errInvalidEFuse) {
		return errors.Join(efErr, shutErr)
	}
	if phycapErr != nil {
		return errors.Join(phycapErr, shutErr)
	}
	if shutErr != nil {
		return shutErr
	}
	if efErr != nil || len(mac) != 6 || mac[0]&1 != 0 || bytes.Equal(mac, make([]byte, 6)) {
		mac = make(net.HardwareAddr, 6)
		if _, err := rand.Read(mac); err != nil {
			return err
		}
		mac[0] = mac[0]&0xfc | 2
	}
	d.usb, d.cut, d.rfe, d.trim, d.address = u, cut, rfe, trim, bytes.Clone(mac)
	if progress != nil {
		progress(1, fmt.Sprintf("%s cut %d, RFE %d, MAC %s", d.f, cut, rfe, d.address))
	}
	return nil
}

func (d *driver) MAC() net.HardwareAddr { return bytes.Clone(d.address) }
func (d *driver) Channels() []int {
	return []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, 149, 153, 157, 161, 165}
}
func (d *driver) Frames() <-chan usr.Frame      { d.mu.Lock(); defer d.mu.Unlock(); return d.frames }
func (d *driver) Disconnected() <-chan struct{} { d.mu.Lock(); defer d.mu.Unlock(); return d.done }

// downloadFirmware performs the AX CPU stop, WCPU boot, H2C firmware header,
// FWDL section transfer and ready-status polling from rtw89/fw.c and mac.c.
func (r *registers) downloadFirmware(ctx context.Context, f family, cut uint8, write bulkWrite, img *fwImage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.update(rAxPlatformEnable, 1, bAxWcpuEn, 0)
	r.update(rAxWcpuFwCtrl, 4, bAxWcpuFwdlEn|bAxH2cPathRdy|bAxFwdlPathRdy, 0)
	r.update(rAxSysClkCtrl, 4, bAxCpuClkEn, 0)
	r.update(rAxPlatformEnable, 1, bAxPlatformEn, 0)
	r.update(rAxPlatformEnable, 1, 0, bAxPlatformEn)
	if r.err != nil {
		return r.err
	}
	if r.read(rAxPlatformEnable, 1)&bAxWcpuEn != 0 {
		return errors.New("RTL8852: WCPU is already enabled")
	}
	r.write(rAxUdm1, 4, 0)
	r.write(rAxUdm2, 4, 0)
	r.write(rAxHaltH2cCtrl, 4, 0)
	r.write(rAxHaltC2hCtrl, 4, 0)
	r.write(rAxHaltH2c, 4, 0)
	r.write(rAxHaltC2h, 4, 0)
	r.update(rAxSysClkCtrl, 4, 0, bAxCpuClkEn)
	val := r.read(rAxWcpuFwCtrl, 4)
	val &^= bAxWcpuFwdlEn | bAxH2cPathRdy | bAxFwdlPathRdy | bAxWcpuFwdlStsMask
	val |= bAxWcpuFwdlEn
	r.write(rAxWcpuFwCtrl, 4, val)
	if f == family8852B {
		r.field(rAxSecCtrl, 4, bAxSecIdmemSizeMask, 2<<16)
	}
	r.field(rAxBootReason, 2, bAxBootReasonMask, 0)
	r.update(rAxPlatformEnable, 1, 0, bAxWcpuEn)
	if !r.wait(rAxWcpuFwCtrl, 1, bAxH2cPathRdy, bAxH2cPathRdy, 100*time.Millisecond) {
		return r.err
	}
	if err := writePacket(ctx, write, buildFirmwareHeaderPacket(img)); err != nil {
		return err
	}
	if !r.wait(rAxWcpuFwCtrl, 1, bAxFwdlPathRdy, bAxFwdlPathRdy, 100*time.Millisecond) {
		return r.err
	}
	r.write(rAxHaltH2cCtrl, 4, 0)
	r.write(rAxHaltC2hCtrl, 4, 0)
	for _, sec := range img.sections {
		for off := 0; off < len(sec.data); off += fwdlChunkSize {
			end := min(off+fwdlChunkSize, len(sec.data))
			if err := writePacket(ctx, write, buildFirmwareChunkPacket(sec.data[off:end])); err != nil {
				return err
			}
		}
	}
	if r.err != nil {
		return r.err
	}
	time.Sleep(5 * time.Millisecond)
	status := (r.read(rAxWcpuFwCtrl, 1) >> 5) & 7
	switch status {
	case 7: // RTW89_FWDL_WCPU_FW_INIT_RDY
	case 2:
		return errors.New("RTL8852: firmware checksum failure")
	case 3:
		return errors.New("RTL8852: firmware security failure")
	case 4:
		return errors.New("RTL8852: firmware cut version mismatch")
	default:
		return fmt.Errorf("RTL8852: firmware did not become ready (status %d)", status)
	}
	if r.err != nil {
		return r.err
	}
	_ = cut
	// Enable MAC/CMAC blocks and clocks, baseband/RF, then mark operational.
	r.update(0x8400, 4, 0, bAxDmacFuncEnAll)
	r.update(0xc000, 4, 0, bAxCmacFuncEnAll)
	r.update(0x8404, 4, 0, 1<<26|1<<23|1<<18)                // DLE WDE/PLE + dispatcher clocks
	r.update(0xc004, 4, 0, 1<<30|1<<5|1<<4|1<<3|1<<2|1<<1|1) // CMAC clocks
	r.update(rAxSysFuncEn, 1, 0, bAxFenBbrstb|bAxFenBbGlbRstn)
	r.update(rAxWlrfCtrl, 4, 0, bAxWlrf1Ctrl7|bAxWlrf1Ctrl1|bAxWlrfCtrl7|bAxWlrfCtrl1)
	r.field(rAxPhyregSet, 1, 0xff, phyregSetAllCycle)
	r.write(rAxScoreboard+3, 1, 0x81)
	return r.err
}

func (d *driver) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb == nil || d.cancel != nil {
		return errors.New("RTL8852: prepare before opening")
	}
	fwData, err := loadFirmware(d.f)
	if err != nil {
		return err
	}
	img, err := parseFirmware(fwData, d.cut)
	if err != nil {
		return err
	}
	read, tx, fw, err := d.open(d.usb)
	if err != nil {
		return err
	}
	r := registers{ctx: ctx, u: d.usb}
	if err := r.powerOn(d.f, d.cut); err != nil {
		return err
	}
	cleanup := func(err error) error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		shut := registers{ctx: ctx, u: d.usb}
		return errors.Join(err, shut.shutdown())
	}
	if err := r.downloadFirmware(ctx, d.f, d.cut, fw, img); err != nil {
		return cleanup(err)
	}
	if err := r.applyPowerTrim(d.f, d.trim); err != nil {
		return cleanup(err)
	}
	if err := r.calibrateInit(d.f); err != nil {
		return cleanup(err)
	}
	if err := r.tune(d.f, 1); err != nil {
		return cleanup(err)
	}
	if err := r.calibrateChannel(d.f); err != nil {
		return cleanup(err)
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.read, d.tx, d.fw = read, tx, fw
	d.channel = 1
	d.ch.Store(1)
	d.frames, d.done = make(chan usr.Frame, 64), make(chan struct{})
	go d.receive()
	return nil
}

func (d *driver) SetChannel(ch int, _ bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return errors.New("RTL8852: monitor is closed")
	}
	select {
	case <-d.done:
		return errors.New("RTL8852: monitor disconnected")
	default:
	}
	if ch < 1 || ch > 165 || (ch > 14 && ch < 36) {
		return fmt.Errorf("RTL8852: unsupported channel %d", ch)
	}
	r := registers{ctx: d.ctx, u: d.usb}
	old := d.channel
	d.ch.Store(0)
	if err := r.tune(d.f, ch); err != nil {
		d.ch.Store(int32(old))
		return err
	}
	if err := r.calibrateChannel(d.f); err != nil {
		d.ch.Store(int32(old))
		return err
	}
	d.channel = ch
	d.ch.Store(int32(ch))
	return nil
}

func (d *driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	var err error
	if d.cancel != nil {
		d.cancel()
		<-d.done
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		shut := registers{ctx: ctx, u: d.usb}
		err = shut.shutdown()
		cancel()
		d.cancel = nil
	}
	d.read, d.tx, d.fw = nil, nil, nil
	d.channel = 0
	d.ch.Store(0)
	d.usb = nil
	return err
}
