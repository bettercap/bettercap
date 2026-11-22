// MT7610U and MT7650 USB reference designs. See PROVENANCE.md.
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
)

type mt7610 struct {
	*usb7610
	rom      [512]byte
	channel  atomic.Int32
	mu       sync.Mutex // serializes register sequences, MCU replies and shutdown
	ctx      context.Context
	cancel   context.CancelFunc
	done     chan struct{}
	frames   chan usr.Frame
	txTotal  uint64
	probeSeq uint16
}

func init() {
	for _, vid := range []uint16{0x0e8d, 0x148f} {
		usr.Register(usr.Device{VID: vid, PID: 0x7610, Info: usr.Info{
			Name: "MediaTek MT7610U", Bands: []int{2, 5}, ConflictingModules: []string{"mt76x0u"},
			NeedsFirmware: true, FirmwareName: "mediatek/mt7610e.bin or mediatek/mt7610u.bin",
			ActiveMonitor: usr.ActiveMonitorNone, ProbeRequestsOnly: true,
		}, New: func() usr.Driver { return &mt7610{} }})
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
	progress(0.1, "identifying MT7610U")
	chip, err := d.powerOn(ctx)
	if err != nil {
		return fmt.Errorf("mt7610: power on: %w", err)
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
	if id != 0x7610 && id != 0x7650 {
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
func (d *mt7610) Channels() []int {
	board := d.word(0x34) >> 12 & 3
	channels := make([]int, 0, len(channels7610))
	for _, c := range channels7610 {
		if (c.channel <= 14 && board != 2) || (c.channel > 14 && board != 1) {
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

func (d *mt7610) InjectFrame([]byte) error {
	return errors.New("mt7610: general frame injection is unavailable")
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
