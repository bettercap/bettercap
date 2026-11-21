package mt76

import (
	"context"
	"encoding/binary"
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func init() {
	// MT7601U. 148f:7601 is the reference design, 760b a common variant.
	for _, pid := range []uint16{0x7601, 0x760b} {
		usr.Register(usr.Device{
			VID: 0x148f,
			PID: pid,
			Info: usr.Info{
				Name:               "MediaTek MT7601U",
				Bands:              []int{2},
				ConflictingModules: []string{"mt7601u"},
				NeedsFirmware:      true,
				FirmwareName:       "mediatek/mt7601u.bin",
				ActiveMonitor:      usr.ActiveMonitorNone,
			},
			New: func() usr.Driver { return &Driver{} },
		})
	}
}

var _ usr.Driver = (*Driver)(nil)

// Prepare claims the bus, identifies the chip, loads firmware and reads the ROM.
func (d *Driver) Prepare(ctx context.Context, usb *usr.USB, progress usr.ProgressFunc) error {
	b, err := newUSBBus(usb)
	if err != nil {
		return err
	}
	d.bus = b
	d.progress = progress

	progress(0.1, "enabling WLAN core")
	if err := d.readChipID(); err != nil {
		return err
	}

	progress(0.3, "uploading firmware")
	if err := d.loadFirmware(); err != nil {
		return err
	}

	progress(0.6, "reading ROM")
	if err := d.readEEPROM(); err != nil {
		return err
	}

	progress(1, fmt.Sprintf("MT%04X rev 0x%04X, %dT%dR, %s",
		d.asicVer, d.macRev, d.ntxchains, d.nrxchains, d.mac))

	return nil
}

// Open runs the init sequence and starts the RX loop.
func (d *Driver) Open(ctx context.Context) error {
	if err := d.initChip(); err != nil {
		return err
	}

	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames = make(chan usr.Frame, 64)
	d.done = make(chan struct{})
	go d.rxLoop()

	return nil
}

// Frames implements usr.Driver.
func (d *Driver) Frames() <-chan usr.Frame { return d.frames }

// SetChannel implements usr.Driver.
func (d *Driver) SetChannel(channel int, scan bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.setChannel(channel)
}

// InjectFrame implements usr.Driver.
func (d *Driver) InjectFrame(mpdu []byte) error {
	if err := checkTXFrame(mpdu); err != nil {
		return err
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	mgmt := (mpdu[0]>>2)&0x3 == 0
	_, err := d.bus.(*usbBus).tx.Write(buildTXFrame(mpdu, mgmt))
	return err
}

// Close implements usr.Driver.
func (d *Driver) Close() error {
	if d.cancel != nil {
		d.cancel()
	}
	if d.done != nil {
		<-d.done
	}
	return nil
}

// rxLoop reads bulk transfers and decodes them into frames.
func (d *Driver) rxLoop() {
	defer close(d.done)
	defer close(d.frames)

	b := d.bus.(*usbBus)
	buf := make([]byte, 8192)

	for {
		n, err := b.rx.ReadContext(d.ctx, buf)
		if err != nil {
			return
		}
		if n < 4+rxwiSize+rxdSize {
			continue
		}

		for _, f := range parseRX(buf[:n]) {
			if f.BadCRC || f.BadICV || f.BadMIC {
				continue
			}

			chain := d.maxRSSIChain(f.RSSI)
			frame := usr.Frame{
				MPDU:  f.MPDU,
				Freq:  usr.ChannelFreq(int(d.channel.Load())),
				RSSI:  d.RSSIToDBM(f.RSSI[chain], chain),
				Rate:  phyRate(f.Phy),
				L2Pad: f.L2Pad,
			}

			select {
			case d.frames <- frame:
			case <-d.ctx.Done():
				return
			}
		}
	}
}

// TXCount reads the MAC TX counter, used by wifiprobe.
func (d *Driver) TXCount() (uint64, error) {
	val, err := d.read(MTW_TX_STA_CNT0)
	if err != nil {
		return 0, err
	}
	return uint64(val), nil
}

func putLE32(b []byte, v uint32) {
	binary.LittleEndian.PutUint32(b, v)
}

// ChannelFreq re-exports the shared mapping for tests.
func ChannelFreq(channel int) int { return usr.ChannelFreq(channel) }
