// MT7610U USB adapters, including boards with MT7650 silicon. See PROVENANCE.md.
package mt76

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

type mt7610 struct {
	*usb7610
	rom       [512]byte
	combo7630 bool // 2.4 GHz WLAN plus Bluetooth silicon
	no2GHz    bool // USB board restriction in addition to the eFUSE band mask
	channel   atomic.Int32
	mu        sync.Mutex // serializes register sequences, MCU replies and shutdown
	ctx       context.Context
	cancel    context.CancelFunc
	done      chan struct{}
	frames    chan usr.Frame
	txTotal   uint64
	probeSeq  uint16
}

func init() {
	// The shared 148f:760a ID is registered in shared760a.go.
	for _, id := range []struct{ vid, pid uint16 }{
		{0x0e8d, 0x7610}, {0x148f, 0x7610}, // reference designs
		{0x13b1, 0x003e},                   // Linksys AE6000
		{0x7392, 0xa711}, {0x7392, 0xc711}, // Edimax EW-7711MAC, Devolo
		{0x148f, 0x761a},                   // TP-Link TL-WDN5200 / Archer T2U
		{0x0b05, 0x17d1}, {0x0b05, 0x17db}, // ASUS USB-AC51 / AC50
		{0x0df6, 0x0075}, {0x0df6, 0x0079}, // Sitecom
		{0x2019, 0xab31}, {0x2001, 0x3d02}, // Planex GW-450D, D-Link DWA-171 B1
		{0x0586, 0x3425}, {0x07b8, 0x7610}, // Zyxel NWD6505, AboCom AU7212
		{0x04bb, 0x0951}, {0x057c, 0x8502}, // I-O DATA WN-AC433UK, AVM AC 430
		{0x293c, 0x5702}, {0x20f4, 0x806b}, // Comcast KXW02AAA, TRENDnet TEW-806UBH
		{0x2357, 0x0123}, {0x2357, 0x010b}, // TP-Link Archer T2UHP v1
		{0x2357, 0x0105},                   // TP-Link Archer T1U
		{0x0e8d, 0x7630}, {0x0e8d, 0x7650}, // composite WLAN/Bluetooth boards
	} {
		no2GHz := id.vid == 0x2357 && id.pid == 0x0105
		bands := []int{2, 5}
		if no2GHz {
			bands = []int{5}
		}
		composite := id.vid == 0x0e8d && (id.pid == 0x7630 || id.pid == 0x7650)
		combo7630 := composite && id.pid == 0x7630
		if combo7630 {
			bands = []int{2}
		}
		p := usr.Device{VID: id.vid, PID: id.pid, Info: usr.Info{
			Name: "MediaTek MT7610U", Bands: bands, ConflictingModules: []string{"mt76x0u"},
			NeedsFirmware: true, FirmwareName: "mediatek/mt7610e.bin or mediatek/mt7610u.bin",
			ActiveMonitor: usr.ActiveMonitorNone,
		}, New: func() usr.Driver { return &mt7610{no2GHz: no2GHz, combo7630: combo7630} }}
		if composite {
			p.InterfaceClass = gousb.ClassVendorSpec
			p.MatchInterface = func(alt gousb.InterfaceSetting) bool { return alt.SubClass == 2 && alt.Protocol == 0xff }
		}
		usr.Register(p)
	}
}

func (d *mt7610) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) (err error) {
	d.usb7610, err = open7610USB(u)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = d.shutdown()
		}
	}()
	if progress == nil {
		progress = func(float64, string) {}
	}
	progress(0.1, "identifying MT7610U")
	chip, err := d.powerOn(ctx)
	if err != nil {
		return fmt.Errorf("mt7610: power on: %w", err)
	}
	asic, err := d.read(MTW_ASIC_VER)
	if err != nil {
		return fmt.Errorf("mt7610: ASIC strap: %w", err)
	}
	if strap := uint16(asic >> 16); strap != 0 && strap != 0xffff {
		if !isMT76x0(strap) {
			return fmt.Errorf("mt7610: unexpected ASIC %#04x", strap)
		}
		d.combo7630 = strap == 0x7630
	} else if chip == 0x7630 {
		d.combo7630 = true
	}
	progress(0.25, "starting firmware")
	if err := d.startFirmware(ctx); err != nil {
		return fmt.Errorf("mt7610: firmware: %w", err)
	}
	progress(0.75, "initializing MCU command channel")
	if err := d.startMCU(ctx); err != nil {
		return fmt.Errorf("mt7610: command channel: %w", err)
	}
	if err := d.readROM(ctx); err != nil {
		return fmt.Errorf("mt7610: reading eFUSE: %w", err)
	}
	progress(1, fmt.Sprintf("MT%04X, factory MAC %s", chip, d.MAC()))
	return nil
}

func (d *mt7610) startMCU(ctx context.Context) error {
	if err := d.update(MTW_USB_DMA_CFG, MTW_USB_RX_AGG_EN, MTW_USB_TX_EN|MTW_USB_RX_EN|1<<18); err != nil {
		return err
	}
	if err := d.update(MTW_USB_DMA_CFG, 1<<18, 0); err != nil {
		return err
	}
	if err := d.write(MTW_MAC_SYS_CTRL, 3); err != nil {
		return err
	}
	time.Sleep(200 * time.Millisecond)
	if err := d.update(MTW_MAC_SYS_CTRL, 3, 0); err != nil {
		return err
	}
	_, err := d.mcu(ctx, 1, mcuPair(1, 1), false) // Route MCU replies to their own bulk IN endpoint.
	return err
}

func (d *mt7610) readROM(ctx context.Context) error {
	for off := 0; off < len(d.rom); off += 16 {
		if err := d.update(MTW_EFUSE_CTRL, MTW_EFSROM_MODE_MASK|MTW_EFSROM_AIN_MASK, uint32(off)<<MTW_EFSROM_AIN_SHIFT|MTW_EFSROM_KICK); err != nil {
			return err
		}
		v, err := d.poll(ctx, MTW_EFUSE_CTRL, func(v uint32) bool { return v&MTW_EFSROM_KICK == 0 }, 100*time.Millisecond)
		if err != nil {
			return err
		}
		if v&MTW_EFUSE_AOUT_MASK == MTW_EFUSE_AOUT_MASK {
			for i := range 16 {
				d.rom[off+i] = 0xff
			}
		} else {
			for i := 0; i < 16; i += 4 {
				v, err := d.read(MTW_EFUSE_DATA0 + uint16(i))
				if err != nil {
					return err
				}
				putLE32(d.rom[off+i:], v)
			}
		}
	}
	id := d.word(0)
	if id == 0 {
		id = d.word(0xa)
	}
	if !isMT76x0(id) {
		return fmt.Errorf("unexpected eFUSE ID %#04x", id)
	}
	mac := d.MAC()
	if mac[0]&1 != 0 || bytes.Equal(mac, make([]byte, 6)) {
		return fmt.Errorf("invalid factory MAC %s", mac)
	}
	return nil
}

func (d *mt7610) word(off int) uint16   { return binary.LittleEndian.Uint16(d.rom[off:]) }
func (d *mt7610) MAC() net.HardwareAddr { return net.HardwareAddr(bytes.Clone(d.rom[4:10])) }
func (d *mt7610) bands() (twoGHz, fiveGHz bool) {
	board := d.word(0x34) >> 12 & 3
	return !d.no2GHz && board != 2, !d.combo7630 && board != 1
}

func (d *mt7610) Channels() []int {
	twoGHz, fiveGHz := d.bands()
	channels := make([]int, 0, len(channels7610))
	for _, c := range channels7610 {
		if (c.channel <= 14 && twoGHz) || (c.channel > 14 && fiveGHz) {
			channels = append(channels, c.channel)
		}
	}
	return channels
}

func (d *mt7610) Open(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.usb7610 == nil || d.cancel != nil {
		return errors.New("mt7610: device must be prepared before opening")
	}
	if err := d.initRadio(ctx); err != nil {
		return fmt.Errorf("mt7610: radio initialization: %w", err)
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames = make(chan usr.Frame, 64)
	d.done = make(chan struct{})
	go d.receive()
	return nil
}

func (d *mt7610) SetChannel(channel int, scan bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return errors.New("mt7610: radio is closed")
	}
	return d.tune(d.ctx, channel)
}

func (d *mt7610) Frames() <-chan usr.Frame      { return d.frames }
func (d *mt7610) Disconnected() <-chan struct{} { return d.done }

func (d *mt7610) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	ch := int(d.channel.Load())
	if d.cancel == nil || ch == 0 {
		return errors.New("mt7610: transmit needs an open, tuned radio")
	}
	packet, err := buildTXFrame02(mpdu, ch)
	if err != nil {
		return fmt.Errorf("mt7610: %w", err)
	}
	if err := writeBulk(d.ctx, d.probe, packet); err != nil {
		return fmt.Errorf("mt7610: transmit: %w", err)
	}
	d.probeSeq++
	return nil
}
func (d *mt7610) shutdown() error {
	if d.usb7610 == nil {
		return nil
	}
	return errors.Join(d.write(MTW_MAC_SYS_CTRL, 0), d.update(MTW_USB_DMA_CFG, MTW_USB_TX_EN|MTW_USB_RX_EN, 0), d.update(MTW_WLAN_CTRL, MTW_WLAN_EN|MTW_WLAN_CLK_EN, 0))
}
func (d *mt7610) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel != nil {
		d.cancel()
		<-d.done
		d.cancel = nil
	}
	err := d.shutdown()
	d.usb7610 = nil
	d.channel.Store(0)
	return err
}
