package ar9271

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

// Adapter owns the HTC control session established on a claimed USB interface.
// Stop its receiver before releasing that interface or starting another capture.
type Adapter struct {
	mu        sync.Mutex
	active    bool
	Board     *Board
	c         *control
	fresh     bool
	startBulk func() (readPipe, error)
	startTx   func() (writePipe, error)
	tx        writePipe
	usb       *usr.USB
}

type readPipe interface {
	ReadContext(context.Context, []byte) (int, error)
	Close() error
}

// Attach inspects the factory board and keeps the negotiated control endpoint
// and WMI sequence for subsequent monitor setup.
func Attach(ctx context.Context, u *usr.USB, afterDownload bool) (*Adapter, error) {
	c, err := openControl(u)
	if err != nil {
		if afterDownload && disconnectedUSB(err) {
			return nil, errors.Join(usr.ErrUSBRestart, err)
		}
		return nil, err
	}
	b, err := c.inspect(ctx, afterDownload)
	if err != nil {
		return nil, err
	}
	return makeAdapter(c, b, u, afterDownload), nil
}

func makeAdapter(c *control, b *Board, u *usr.USB, fresh bool) *Adapter {
	return &Adapter{Board: b, c: c, fresh: fresh, usb: u, startBulk: func() (readPipe, error) {
		in, err := u.In(usb_wlan_rx_pipe)
		if err != nil {
			return nil, err
		}
		return in.NewStream(transferSize, 2)
	}, startTx: func() (writePipe, error) {
		out, err := u.Out(usb_wlan_tx_pipe)
		if err != nil {
			return nil, err
		}
		if out == nil {
			return nil, errors.New("AR9271 missing bulk OUT endpoint")
		}
		return out, nil
	}}
}

func (p *phy) command(id uint16, b []byte) {
	if p.err == nil {
		_, p.err = p.c.command(p.ctx, id, b)
	}
}

func (p *phy) configureMAC() {
	mac := p.board.MAC
	p.writes(setting{ar_sta_id0, binary.LittleEndian.Uint32(mac)}, setting{ar_sta_id1, uint32(binary.LittleEndian.Uint16(mac[4:])) | ar_sta_id1_ksrch_mode},
		setting{ar_bssmskl, 0xffffffff}, setting{ar_bssmsku, 0xffff}, setting{ar_bss_id0, 0}, setting{ar_bss_id1, 0},
		setting{ar_def_antenna, 1}, setting{ar_isr, 0xffffffff}, setting{ar_rssi_thr, init_rssi_thr})
	p.change(ar_ahb_mode, 0, ar_ahb_prefetch_rd_en)
	p.change(ar_rxcfg, ar_rxcfg_dmasz_mask|ar_rxcfg_zlfdma, ar_rxcfg_dmasz_128b)
	p.writes(setting{ar_rxfifo_cfg, 0x200}, setting{ar_obs, 8}, setting{ar_rimt, packed(ar_rimt_last, 250) | packed(ar_rimt_first, 700)})
}

func (p *phy) startPCU() {
	const filter = ath9k_rx_filter_ucast | ath9k_rx_filter_mcast | ath9k_rx_filter_bcast |
		ath9k_rx_filter_control | ath9k_rx_filter_beacon | ath9k_rx_filter_prom |
		ath9k_rx_filter_probereq | ath9k_rx_filter_pspoll | ath9k_rx_filter_mcast_bcast_all
	// AR_DIAG_ACK_DIS and AR_DIAG_CTS_DIS in the target's ar5416reg.h.
	const disableAutoResponse = 1<<1 | 1<<2
	p.writes(setting{ar_cr, ar_cr_rxe}, setting{ar_rx_filter, filter}, setting{ar_phy_err, 0}, setting{ar_mcast_fil0, 0xffffffff}, setting{ar_mcast_fil1, 0xffffffff})
	p.change(ar_diag_sw, ar_diag_rx_dis|ar_diag_rx_abort, disableAutoResponse)
}

// StartMonitor tunes a 20 MHz primary channel and starts a passive receiver.
func (a *Adapter) StartMonitor(ctx context.Context, channel int) (receiver *Receiver, err error) {
	if channel < 1 || channel > 14 {
		return nil, fmt.Errorf("unsupported AR9271 channel %d", channel)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.active {
		return nil, errors.New("AR9271 capture is already active")
	}
	var pipe readPipe
	p := phy{ctx: ctx, c: a.c, board: a.Board}
	defer func() {
		if err != nil {
			err = errors.Join(err, a.stop())
			if pipe != nil {
				err = errors.Join(err, closePipe(pipe))
			}
		}
	}()
	if !a.fresh {
		p.command(wmi_disable_intr_cmdid, nil)
		p.command(wmi_stop_recv_cmdid, nil)
	}
	p.command(wmi_flush_recv_cmdid, nil)
	first := a.fresh || p.read(ar9271_reset_power_down_control)&ar9271_gate_mac_ctl == 0
	if p.err != nil {
		return nil, p.err
	}
	if err := p.initializePHY(channel, first); err != nil {
		return nil, err
	}
	a.fresh = false
	p.configureMAC()
	if p.err != nil {
		return nil, p.err
	}
	if err := p.calibrate(); err != nil {
		return nil, err
	}
	p.write(ar_cfg, ar_cfg_swrb|ar_cfg_swtb)
	if p.err != nil {
		return nil, p.err
	}
	// NewStream queues bulk IN transfers before the firmware is allowed to enable DMA.
	pipe, err = a.startBulk()
	if err != nil {
		return nil, err
	}
	p.command(wmi_set_mode_cmdid, []byte{0, 1}) // HTC_MODE_11NG
	p.command(wmi_ath_init_cmdid, nil)
	if p.err == nil {
		p.err = a.c.monitorInterfaceMAC(ctx, a.Board.MAC)
	}
	var tx writePipe
	if p.err == nil && a.startTx != nil {
		tx, err = a.startTx()
		if err != nil {
			return nil, err
		}
	}
	p.command(wmi_start_recv_cmdid, nil)
	p.startPCU()
	p.command(wmi_enable_intr_cmdid, nil)
	if p.err != nil {
		return nil, p.err
	}
	if _, err := a.c.waitReg(ctx, ar_rx_filter, ath9k_rx_filter_prom, ath9k_rx_filter_prom); err != nil {
		return nil, err
	}
	a.active = true
	a.tx = tx
	return &Receiver{frequency: usr.ChannelFreq(channel), read: func(ctx context.Context, b []byte) (int, error) {
		n, err := pipe.ReadContext(ctx, b)
		// A gousb stream may report a partial transfer on cancellation without copying it into b.
		if err != nil {
			return 0, err
		}
		return n, nil
	}, stop: func() error {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.active = false
		return errors.Join(a.stop(), closePipe(pipe))
	}}, nil
}

func (a *Adapter) stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, intrErr := a.c.command(ctx, wmi_disable_intr_cmdid, nil)
	_, rxErr := a.c.command(ctx, wmi_stop_recv_cmdid, nil)
	removeErr := a.c.removeMonitorInterface(ctx)
	return errors.Join(intrErr, rxErr, removeErr)
}

// gousb Close stops resubmissions. A cancelled read reaps the outstanding USB
// transfers before the interface can be released. Call after Run returns.
func closePipe(pipe readPipe) error {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := pipe.Close()
	buf := make([]byte, transferSize)
	for {
		_, readErr := pipe.ReadContext(ctx, buf)
		if readErr != nil {
			if errors.Is(readErr, io.EOF) || errors.Is(readErr, io.ErrClosedPipe) || errors.Is(readErr, context.Canceled) || errors.Is(readErr, gousb.TransferCancelled) {
				return err
			}
			return errors.Join(err, readErr)
		}
	}
}
