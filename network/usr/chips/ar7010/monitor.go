package ar7010

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type writePipe interface {
	WriteContext(context.Context, []byte) (int, error)
}

type readPipe interface {
	ReadContext(context.Context, []byte) (int, error)
}

type link struct {
	mu          sync.Mutex
	active      bool
	c           *control
	adapter     *Board
	initialized bool
	band        int
	tx          writePipe
	startTx     func() (writePipe, error)
}

func monitorVIF(mac []byte) []byte {
	b := make([]byte, 12)
	b[1] = 8 // HTC_M_MONITOR
	if len(mac) >= 6 {
		copy(b[2:8], mac[:6])
	}
	return b
}

func monitorSTA(mac []byte) []byte {
	b := make([]byte, 22)
	copy(b[0:6], mac)
	b[14] = 1
	be.PutUint16(b[18:], 0xffff)
	return b
}

func (l *link) configureMonitor(ctx context.Context, b *Board, channel int) error {
	p := &monitorPHY{c: l.c, ctx: ctx}
	p.command(wmiDisableInt, nil)
	p.command(wmiStopRecv, nil)
	p.command(wmiFlushRecv, nil)
	if p.err == nil {
		p.writes(setting{arStaID0, uint32(be.Uint32(b.MAC))}, setting{arStaID1, uint32(be.Uint16(b.MAC[4:])) | arStaID1KS},
			setting{arRxFilter, 0xffffffff}, setting{arDiagSW, arDiagRxDis | arDiagRxAbort},
			setting{arCR, arCRRXE}, setting{arCfg, arCfgSWRB | arCfgSWTB})
	}
	p.command(wmiSetMode, []byte{0, 1}) // HTC_MODE_11NG
	p.command(wmiAthInit, nil)
	if p.err == nil {
		_, p.err = l.c.command(ctx, wmiVAPCreate, monitorVIF(b.MAC))
	}
	if p.err == nil {
		_, p.err = l.c.command(ctx, wmiNodeCreate, monitorSTA(b.MAC))
	}
	p.command(wmiStartRecv, nil)
	if p.err == nil {
		if err := l.tune(ctx, channel); err != nil {
			return err
		}
		// Re-enable the receive pipeline after PHY init and WMI start.
		p.err = l.c.rmw(ctx, arDiagSW, arDiagRxDis|arDiagRxAbort, 0)
	}
	p.command(wmiEnableInt, nil)
	return p.err
}

func (l *link) tune(ctx context.Context, channel int) error {
	if l.adapter == nil {
		return fmt.Errorf("AR7010: no adapter")
	}
	if !supportedChannel(l.adapter.family, channel) {
		return fmt.Errorf("AR7010: unsupported channel %d", channel)
	}
	p := &phy{c: l.c, ctx: ctx, board: l.adapter}
	band := 2
	if channel > 14 {
		band = 5
	}
	if !l.initialized || l.band != band {
		if err := p.initializePHY(channel); err != nil {
			return err
		}
		l.initialized = true
		l.band = band
		return nil
	}
	return p.retune(channel)
}

type monitorPHY struct {
	c   *control
	ctx context.Context
	err error
}

func (p *monitorPHY) command(id uint16, b []byte) {
	if p.err == nil {
		_, p.err = p.c.command(p.ctx, id, b)
	}
}
func (p *monitorPHY) writes(regs ...setting) {
	if p.err == nil {
		p.err = p.c.set(p.ctx, regs...)
	}
}

func openTxPipe(u *usr.USB) (writePipe, error) {
	if u == nil || u.Intf == nil || u.Out == nil {
		return nil, errors.New("AR7010: no claimed interface")
	}
	out, err := u.Out(usbWlanTxPipe)
	if err != nil || out == nil {
		return nil, fmt.Errorf("AR7010: open bulk OUT: %w", err)
	}
	return out, nil
}

func openRxPipe(u *usr.USB) (readPipe, error) {
	if u == nil || u.Intf == nil || u.In == nil {
		return nil, errors.New("AR7010: no claimed interface")
	}
	in, err := u.In(usbWlanRxPipe)
	if err != nil || in == nil {
		return nil, fmt.Errorf("AR7010: open bulk IN: %w", err)
	}
	return in, nil
}
