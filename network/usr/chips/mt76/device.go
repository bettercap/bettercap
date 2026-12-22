package mt76

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func init() {
	// The shared 148f:760a ID is registered in shared760a.go.
	for _, id := range [][2]uint16{
		{0x148f, 0x7601}, {0x148f, 0x760b}, {0x0b05, 0x17d3}, {0x0e8d, 0x760a}, {0x0e8d, 0x760b},
		{0x13d3, 0x3431}, {0x13d3, 0x3434}, {0x148f, 0x760c}, {0x148f, 0x760d}, {0x2001, 0x3d04},
		{0x2717, 0x4106}, {0x2955, 0x0001}, {0x2955, 0x1001}, {0x2955, 0x1003}, {0x2a5f, 0x1000}, {0x7392, 0x7710},
	} {
		passive := id != [2]uint16{0x148f, 0x7601} && id != [2]uint16{0x148f, 0x760b}
		usr.Register(usr.Device{
			VID: id[0],
			PID: id[1],
			Info: usr.Info{
				Name:               "MediaTek MT7601U",
				Bands:              []int{2},
				ConflictingModules: []string{"mt7601u"},
				NeedsFirmware:      true,
				FirmwareName:       "mediatek/mt7601u.bin",
				ActiveMonitor:      usr.ActiveMonitorNone,
				ReceiveOnly:        passive,
			},
			New: func() usr.Driver { return &Driver{receiveOnly: passive, chanGroup: -1} },
		})
	}
}

var _ usr.Driver = (*Driver)(nil)

// Prepare claims the bus, identifies the chip, loads firmware and reads the ROM.
func (d *Driver) Prepare(ctx context.Context, usb *usr.USB, progress usr.ProgressFunc) (err error) {
	b, err := newUSBBus(usb, d.receiveOnly)
	if err != nil {
		return err
	}
	d.bus = b
	if d.receiveOnly {
		defer func() {
			if err != nil {
				err = errors.Join(err, d.stopMonitor())
			}
		}()
	}
	if progress == nil {
		progress = func(float64, string) {}
	}
	d.progress = progress

	progress(0.1, "enabling WLAN core")
	if err := d.readChipID(); err != nil {
		return err
	}

	progress(0.3, "uploading firmware")
	if err := b.startFirmware(ctx, b.fw); err != nil {
		return err
	}
	d.monitorMCU = &mt76x02USB{USB: usb, response: b.response, command: b.fw}
	if _, err := d.monitorMCU.mcu(ctx, 1, mcuPair(1, 1), false); err != nil {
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
	d.ctx, d.cancel = context.WithCancel(ctx)
	if err := d.initChip(); err != nil {
		d.cancel()
		return err
	}
	d.frames = make(chan usr.Frame, 64)
	d.done = make(chan struct{})
	go d.rxLoop(d.bus.(*usbBus).rx)

	return nil
}

// Frames implements usr.Driver.
func (d *Driver) Frames() <-chan usr.Frame { return d.frames }

func (d *Driver) Disconnected() <-chan struct{} { return d.done }

// SetChannel implements usr.Driver.
func (d *Driver) SetChannel(channel int, scan bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.setChannel(channel)
}

// InjectFrame implements usr.Driver.
func (d *Driver) InjectFrame(mpdu []byte) error {
	if d.receiveOnly {
		return errors.ErrUnsupported
	}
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
	if d.receiveOnly {
		return d.stopMonitor()
	}
	return nil
}

func (d *Driver) stopMonitor() error {
	if d.bus == nil {
		return nil
	}
	err := errors.Join(d.write(MTW_MAC_SYS_CTRL, 0), d.write(MTW_USB_DMA_CFG, 0), d.wlanEnable(false))
	d.monitorMCU, d.bus = nil, nil
	return err
}

// rxLoop reads bulk transfers and decodes them into frames.
func (d *Driver) rxLoop(rx bulkReader) {
	defer close(d.done)
	defer close(d.frames)

	buf := make([]byte, 8192)

	for {
		tune := d.channel.Load()
		n, err := rx.ReadContext(d.ctx, buf)
		if err != nil {
			return
		}
		if tune == nil || tune != d.channel.Load() || n < 4+rxwiSize+rxdSize {
			continue
		}

		for _, f := range parseRX(buf[:n]) {
			if f.BadCRC || f.BadICV || f.BadMIC {
				continue
			}

			frame := usr.Frame{
				MPDU:  bytes.Clone(f.MPDU),
				Freq:  usr.ChannelFreq(*tune),
				RSSI:  d.signal7601(f),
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

// TX_STA_CNT1 holds successful transmissions in its low half and clears on read.
func (d *Driver) TXCount() (uint64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	val, err := d.read(MTW_TX_STA_CNT1)
	if err != nil {
		return 0, err
	}
	d.txSuccess += uint64(uint16(val))
	return d.txSuccess, nil
}

func putLE32(b []byte, v uint32) {
	binary.LittleEndian.PutUint32(b, v)
}

// ChannelFreq re-exports the shared mapping for tests.
func ChannelFreq(channel int) int { return usr.ChannelFreq(channel) }
