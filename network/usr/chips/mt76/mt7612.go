// MT7612U USB monitor receiver. See PROVENANCE.md for the reference boards.
package mt76

import (
	"bytes"
	"context"
	"encoding/binary"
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

type mt7612 struct {
	*mt76x02USB
	board MT7612Board
	rom   [512]byte
	rx    bulkReader

	mu         sync.Mutex
	ctx        context.Context
	cancel     context.CancelFunc
	done       chan struct{}
	frames     chan usr.Frame
	tuned      atomic.Pointer[int] // new identity on every successful tune, even to the same channel
	calibrated bool
}

func init() {
	// WLAN adapters shared by the wifit3 and Linux USB tables.
	for _, id := range [][2]uint16{
		{0x0e8d, 0x7632}, {0x0471, 0x2126}, {0x0471, 0x7600},
		{0x0846, 0x9014}, {0x045e, 0x02e6}, {0x045e, 0x02fe},
		{0x0e8d, 0x7612},                                     // reference design, Alfa AWUS036ACM
		{0x0b05, 0x1833}, {0x0b05, 0x17eb}, {0x0b05, 0x180b}, // ASUS AC54, AC55, N53 B1
		{0x057c, 0x8503}, {0x7392, 0xb711}, // AVM AC860, Edimax EW-7722UAC
		{0x2c4e, 0x0103}, {0x0846, 0x9053}, {0x2357, 0x0137}, // Mercury UD13, Netgear A6210, TP-Link WDN6200
	} {
		profile := usr.Device{VID: id[0], PID: id[1],
			Info: usr.Info{Name: "MediaTek MT7612U", Bands: []int{2, 5}, NeedsFirmware: true,
				FirmwareName:       "mediatek/mt7662_rom_patch.bin and mediatek/mt7662.bin",
				ConflictingModules: []string{"mt76x2u"}, ActiveMonitor: usr.ActiveMonitorNone},
			New: func() usr.Driver { return &mt7612{} },
		}
		if id == [2]uint16{0x2357, 0x0137} {
			profile.MatchConfig = func(cfg gousb.ConfigDesc) bool { return usr.HasBulkEndpoint(cfg, 0x85) }
		}
		usr.Register(profile)
	}
}

func (d *mt7612) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.mt76x02USB != nil {
		return errors.New("mt7612: already prepared")
	}
	board, err := ReadMT7612Board(u)
	if err != nil {
		return err
	}
	if board.RXPaths < 1 || board.RXPaths > 2 || board.TXPaths < 1 || board.TXPaths > 2 {
		return fmt.Errorf("MT%04X: invalid EEPROM path counts RX %d TX %d", board.ASIC, board.RXPaths, board.TXPaths)
	}
	for _, a := range []gousb.EndpointAddress{0x84, 0x85, 0x08} {
		ep, ok := u.Intf.Setting.Endpoints[a]
		if !ok || ep.TransferType != gousb.TransferTypeBulk {
			return fmt.Errorf("mt7612: missing bulk endpoint %#02x", a)
		}
	}
	rx, err := u.In(4)
	if err != nil {
		return err
	}
	response, err := u.In(5)
	if err != nil {
		return err
	}
	command, err := u.Out(8)
	if err != nil {
		return err
	}
	for off := 0; off < len(d.rom); off += 4 {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := u.ControlIn(MTW_EEPROM_READ, 0, uint16(off), d.rom[off:off+4]); err != nil {
			return fmt.Errorf("mt7612: EEPROM %#x: %w", off, err)
		}
	}
	d.mt76x02USB = &mt76x02USB{USB: u, response: response, command: command}
	d.rx, d.board = rx, board
	if progress != nil {
		progress(1, fmt.Sprintf("MT%04X, factory MAC %s", board.ASIC, board.MAC))
	}
	return nil
}

func (d *mt7612) MAC() net.HardwareAddr { return bytes.Clone(d.board.MAC) }
func (d *mt7612) Channels() []int {
	var channels []int
	if d.board.Band2GHz {
		for ch := 1; ch <= 13; ch++ {
			channels = append(channels, ch)
		}
	}
	if d.board.Band5GHz {
		channels = append(channels, 36, 40, 44, 48, 149, 153, 157, 161, 165)
	}
	return channels
}

func (d *mt7612) Open(ctx context.Context) (err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.mt76x02USB == nil || d.cancel != nil {
		return errors.New("mt7612: prepare before opening")
	}
	warm, err := d.start7612(ctx, d.board)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, d.stopRX())
		}
	}()
	if err := d.initReceiver(ctx, warm); err != nil {
		return err
	}
	if err := d.tune(ctx, d.Channels()[0], false); err != nil {
		return err
	}
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.frames = make(chan usr.Frame, 64)
	d.done = make(chan struct{})
	go d.receive()
	return nil
}

func (d *mt7612) SetChannel(channel int, scan bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		return errors.New("mt7612: receiver is closed")
	}
	if !slices.Contains(d.Channels(), channel) {
		return fmt.Errorf("mt7612: channel %d unavailable on this board", channel)
	}
	if p := d.tuned.Load(); p != nil && *p == channel {
		return nil
	}
	return d.tune(d.ctx, channel, scan)
}
func (d *mt7612) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil || d.tuned.Load() == nil {
		return errors.New("mt7612: transmit needs an open, tuned radio")
	}
	packet, err := buildTXFrame02(mpdu, *d.tuned.Load())
	if err != nil {
		return fmt.Errorf("mt7612: %w", err)
	}
	if err := writeBulk(d.ctx, d.command, packet); err != nil {
		return fmt.Errorf("mt7612: transmit: %w", err)
	}
	return nil
}
func (d *mt7612) Frames() <-chan usr.Frame      { return d.frames }
func (d *mt7612) Disconnected() <-chan struct{} { return d.done }
func (d *mt7612) receive() {
	defer close(d.done)
	defer close(d.frames)
	buf := make([]byte, 16384)
	for {
		tune := d.tuned.Load()
		n, err := d.rx.ReadContext(d.ctx, buf)
		if err != nil {
			return
		}
		if tune == nil || tune != d.tuned.Load() {
			continue
		}
		f, ok := d.frame(buf[:n], *tune)
		if !ok {
			continue
		}
		select {
		case d.frames <- f:
		case <-d.ctx.Done():
			return
		}
	}
}

// With USB aggregation disabled, each data endpoint transfer has a four-byte
// DMA prefix. Bound parsing by both the transferred and declared lengths.
func (d *mt7612) frame(data []byte, channel int) (usr.Frame, bool) {
	if len(data) < 4+32+4 {
		return usr.Frame{}, false
	}
	n := int(binary.LittleEndian.Uint16(data))
	if n < 32 || n%4 != 0 || n > len(data)-4 {
		return usr.Frame{}, false
	}
	f, ok := decodeMT76x02RXWI(data[4:4+n], channel)
	if ok {
		f.RSSI = d.signal(f.RSSI, channel)
	}
	return f, ok
}

func (d *mt7612) signal(raw int8, channel int) int8 {
	gains := d.lnaGains()
	offset, ext, group := 0x46, byte(1<<2), 0
	if channel > 14 {
		offset, ext, group = 0x4a, 1<<3, 1
		if channel >= 149 {
			group = 3
		}
	}
	v := d.rom[offset] // RXWI chain zero
	correction := 0
	if v != 0xff && v&0x80 != 0 {
		correction = signedGain(v, 0x40)
	}
	lna := 0
	if d.rom[0x36]&ext == 0 && gains[group] != 0xff {
		lna = signedGain(gains[group], 0x80)
	}
	return int8(max(-128, min(127, int(raw)+correction-lna)))
}

func (d *mt7612) stopRX() error {
	d.tuned.Store(nil)
	d.calibrated = false
	return d.write(MTW_MAC_SYS_CTRL, 0)
}

func (d *mt7612) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cancel == nil {
		d.mt76x02USB = nil
		return nil
	}
	d.cancel()
	<-d.done
	d.cancel = nil
	err := d.stopRX()
	d.mt76x02USB = nil
	return err
}

func (d *mt7612) initReceiver(ctx context.Context, warm bool) error {
	// Keep the MAC idle until the first channel switch has completed.
	if err := d.stopRX(); err != nil {
		return err
	}
	if err := d.updateCFG(MTW_USB_U3DMA_CFG, MTW_USB_RX_AGG_EN, MTW_USB_TX_EN|MTW_USB_RX_EN|1<<18); err != nil {
		return err
	}
	if _, err := d.mcu(ctx, 1, mcuPair(1, 1), false); err != nil {
		return err
	}
	if _, err := d.mcu(ctx, 20, mcuPair(0x31, 0), false); err != nil {
		return err
	}
	if warm {
		// A previous owner may leave completions in the command endpoint.
		// Drain once under a short deadline before reusing sequence numbers.
		drain, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
		var buf [1024]byte
		for drain.Err() == nil {
			if _, err := d.response.ReadContext(drain, buf[:]); err != nil {
				if drain.Err() == nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, gousb.ErrorTimeout) && !errors.Is(err, gousb.TransferTimedOut) {
					cancel()
					return fmt.Errorf("mt7612: draining MCU replies: %w", err)
				}
				break
			}
		}
		cancel()
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if err := d.initMAC(); err != nil {
		return err
	}
	if _, err := d.poll(ctx, MTW_MAC_STATUS_REG, func(v uint32) bool { return v&3 == 0 }, 100*time.Millisecond); err != nil {
		return err
	}
	cfg := uint32(1<<31) | uint32(d.rom[0x35]) | uint32(d.rom[0x36])<<8
	if _, err := d.mcu(ctx, 2, mcuPair(2, cfg), true); err != nil {
		return fmt.Errorf("mt7612: loading RF and BBP tables: %w", err)
	}
	var paths uint32
	if d.board.RXPaths == 2 {
		paths = 1 << 3
	}
	if err := d.update(MT_BBP_AGC_BASE, 3<<3, paths); err != nil {
		return err
	}
	_, err := d.read(MT_BBP_AGC_BASE)
	return err
}
