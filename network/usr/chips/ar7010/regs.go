// SPDX-License-Identifier: ISC
// AR7010/AR9280/AR9287 HTC-WMI protocol based on Linux ath9k_htc and
// qca/open-ath9k-htc-firmware. See PROVENANCE.md.
package ar7010

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
	"github.com/google/gousb"
)

var be = binary.BigEndian

const (
	usbWlanTxPipe  = 1
	usbWlanRxPipe  = 2
	usbRegInPipe   = 3
	usbRegOutPipe  = 4
	htcMsgReadyID  = 1
	htcMsgConnect  = 2
	htcMsgConnResp = 3
	htcMsgSetup    = 4
	htcMsgCfgPipe  = 5
	htcMsgCfgResp  = 6
	htcCredits     = 0x21
	endpointMax    = 0x16
	htcPanicEPID   = 0x99

	wmiControlSVC = 0x0100
	wmiMgmtSVC    = 0x0104
	wmiDataBESVC  = 0x0107
	wmiGetVersion = 0x03
	wmiDisableInt = 0x04
	wmiEnableInt  = 0x05
	wmiAthInit    = 0x06
	wmiStartRecv  = 0x0c
	wmiStopRecv   = 0x0d
	wmiFlushRecv  = 0x0e
	wmiSetMode    = 0x0f
	wmiNodeCreate = 0x10
	wmiNodeRemove = 0x11
	wmiVAPRemove  = 0x12
	wmiVAPCreate  = 0x13
	wmiRegRead    = 0x14
	wmiRegWrite   = 0x15
	wmiRegRMW     = 0x20
	maxCmdNumber  = 0x3e

	arSrev             = 0x4020
	arEepromOffset     = 0x2000
	arEepromShift      = 2
	arEepromStatusData = 0x407c
	arEepromMagic      = 0xa55a
	eepromStartLoc     = 0x100 // AR9280 default map and AR9287 HTC map start here
	sizeEepromDef      = 1628  // sizeof(struct ar5416_eeprom_def) / 2
	sizeEeprom9287     = 363   // sizeof(struct ar9287_eeprom) / 2
	arRTCForceWake     = 0x704c
	arRTCForceWakeVal  = 3
	arRTCReset         = 0x7040
	arRTCRc            = 0x7000
	arRTCStatus        = 0x7044
	arRTCStatusMask    = 0xf
	arRTCStatusOn      = 2
	arRCPLLControl     = 0x7014
	arRTCSleepClk      = 0x7048
	arRC               = 0x4000
	arRCAHB            = 1

	arCfg         = 0x14
	arCfgSWRB     = 0x8
	arCfgSWTB     = 0x2
	arCR          = 0x8
	arCRRXE       = 4
	arRxFilter    = 0x803c
	arDiagSW      = 0x8048
	arDiagRxDis   = 0x20
	arDiagRxAbort = 1 << 25
	arPhySynth    = 0x9874 // AR_PHY_SYNTH_CONTROL
	arStaID0      = 0x8000
	arStaID1      = 0x8004
	arStaID1KS    = 1 << 28
	arStaID1PS    = 1 << 18
	arPhyCCKTx    = 0xa204
	arPhyCCK1     = 0x10
	arPhyActive   = 0x981c // AR_PHY_ACTIVE

	firmwareName     = "htc_7010-1.4.0.fw"
	firmwareAlt      = "htc_7010.fw"
	firmwareBase     = 0x501000
	firmwareText7010 = 0x906000
	downloadReq      = 0x30
	downloadComplete = 0x31
	fwChunk          = 0x1000
	htcTXStreamTag   = 0x697e
	htcTXMaxFrame    = 1536
	monitorEPDefault = 5
	dataBeEPDefault  = 6
	flashSize        = 0x50e340
)

var serviceOrder = [...]uint16{wmiControlSVC, 0x0101, 0x0102, 0x0103, wmiMgmtSVC, wmiDataBESVC, 0x0108, 0x0106, 0x0105}

type deviceID struct {
	vid, pid uint16
	family   string
}

var usbIDs = []deviceID{
	{0x0cf3, 0x7010, "AR7010+AR9280"},
	{0x0846, 0x9018, "AR7010+AR9280"},
	{0x083a, 0xa704, "AR7010+AR9280"},
	{0x0411, 0x017f, "AR7010+AR9280"},
	{0x0411, 0x0197, "AR7010+AR9280"},
	{0x04da, 0x3904, "AR7010+AR9280"},
	{0x0930, 0x0a08, "AR7010+AR9280"},
	{0x0cf3, 0x7015, "AR7010+AR9287"},
}

type control struct {
	read, write    func(context.Context, []byte) (int, error)
	endpoint       byte
	mgmtEndpoint   byte
	dataBeEndpoint byte
	seq            uint16
}

func openControl(u *usr.USB) (*control, error) {
	in, err := u.In(usbRegInPipe)
	if err != nil {
		return nil, err
	}
	out, err := u.Out(usbRegOutPipe)
	if err != nil {
		return nil, err
	}
	return &control{read: in.ReadContext, write: out.WriteContext}, nil
}

func (c *control) endpoints() (byte, byte) {
	m, b := c.mgmtEndpoint, c.dataBeEndpoint
	if m == 0 {
		m = monitorEPDefault
	}
	if b == 0 {
		b = dataBeEPDefault
	}
	return m, b
}

func (c *control) send(ctx context.Context, ep byte, body []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	wire := make([]byte, 8+len(body))
	wire[0] = ep
	be.PutUint16(wire[2:], uint16(len(body)))
	copy(wire[8:], body)
	n, err := c.write(ctx, wire)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err == nil && n != len(wire) {
		err = io.ErrShortWrite
	}
	return err
}

func htcPayload(wire []byte) (byte, []byte, error) {
	if len(wire) > 0 && wire[0] == htcPanicEPID {
		return 0, nil, fmt.Errorf("AR7010 firmware panic: %x", wire[:min(16, len(wire))])
	}
	if len(wire) < 8 {
		return 0, nil, io.ErrUnexpectedEOF
	}
	n := int(be.Uint16(wire[2:]))
	if n > len(wire)-8 {
		return 0, nil, io.ErrUnexpectedEOF
	}
	if wire[1]&2 != 0 {
		trailer := int(wire[4])
		if trailer > n {
			return 0, nil, errors.New("AR7010: invalid HTC trailer")
		}
		n -= trailer
	}
	return wire[0], wire[8 : 8+n], nil
}

func (c *control) receive(ctx context.Context) (byte, []byte, error) {
	var buf [64]byte
	n, err := c.read(ctx, buf[:])
	if ctx.Err() != nil {
		return 0, nil, ctx.Err()
	}
	if err != nil {
		return 0, nil, err
	}
	wire := buf[:n]
	if len(wire) >= 4 && wire[0] == 0 && wire[1] == 0xc6 && wire[2] == 0 && wire[3] == 0 {
		wire = wire[4:]
	}
	return htcPayload(wire)
}

func (c *control) message(ctx context.Context, id uint16, size int) ([]byte, error) {
	ep, b, err := c.receive(ctx)
	if err != nil {
		return nil, err
	}
	if ep != 0 || len(b) < size || be.Uint16(b) != id {
		return nil, fmt.Errorf("AR7010: expected HTC message %d on endpoint 0, got endpoint %d payload %x", id, ep, b)
	}
	return b, nil
}

func (c *control) connectServices(ctx context.Context, ready []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if len(ready) < 8 || be.Uint16(ready) != htcMsgReadyID {
		return fmt.Errorf("AR7010: invalid HTC ready %x", ready)
	}
	maxEP := min(int(ready[6]), endpointMax)
	if be.Uint16(ready[2:]) < htcCredits || be.Uint16(ready[4:]) == 0 || maxEP <= len(serviceOrder) {
		return fmt.Errorf("AR7010: invalid HTC capabilities %x", ready)
	}
	var used [endpointMax]bool
	for _, svc := range serviceOrder {
		var connect [10]byte
		be.PutUint16(connect[:], htcMsgConnect)
		be.PutUint16(connect[2:], svc)
		connect[6], connect[7] = usbWlanRxPipe, usbWlanTxPipe
		if svc == wmiControlSVC {
			connect[6], connect[7] = usbRegInPipe, usbRegOutPipe
		}
		if err := c.send(ctx, 0, connect[:]); err != nil {
			return err
		}
		resp, err := c.message(ctx, htcMsgConnResp, 10)
		if err != nil {
			return err
		}
		ep := resp[5]
		if be.Uint16(resp[2:]) != svc || resp[4] != 0 || ep == 0 || int(ep) >= maxEP || used[ep] || be.Uint16(resp[6:]) == 0 {
			return fmt.Errorf("AR7010: invalid HTC service %#04x response %x", svc, resp)
		}
		used[ep] = true
		switch svc {
		case wmiControlSVC:
			c.endpoint = ep
		case wmiMgmtSVC:
			c.mgmtEndpoint = ep
		case wmiDataBESVC:
			c.dataBeEndpoint = ep
		}
	}
	if err := c.send(ctx, 0, []byte{0, htcMsgCfgPipe, usbWlanTxPipe, htcCredits}); err != nil {
		return err
	}
	cfg, err := c.message(ctx, htcMsgCfgResp, 4)
	if err != nil {
		return err
	}
	if cfg[2] != usbWlanTxPipe || cfg[3] != 0 {
		return fmt.Errorf("AR7010: credit configuration rejected %x", cfg)
	}
	return c.send(ctx, 0, []byte{0, htcMsgSetup})
}

func (c *control) handshake(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ready, err := c.message(ctx, htcMsgReadyID, 8)
	if err != nil {
		return fmt.Errorf("AR7010: HTC ready: %w", err)
	}
	return c.connectServices(ctx, ready)
}

func (c *control) command(ctx context.Context, id uint16, data []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	c.seq++
	hdr := make([]byte, 4, len(data)+4)
	be.PutUint16(hdr, id)
	be.PutUint16(hdr[2:], c.seq)
	if err := c.send(ctx, c.endpoint, append(hdr, data...)); err != nil {
		return nil, err
	}
	for ctx.Err() == nil {
		ep, body, err := c.receive(ctx)
		if err != nil {
			return nil, fmt.Errorf("AR7010 WMI %#04x seq %d: %w", id, c.seq, err)
		}
		if ep == c.endpoint && len(body) >= 4 && be.Uint16(body) == id && be.Uint16(body[2:]) == c.seq {
			return body[4:], nil
		}
	}
	return nil, ctx.Err()
}

func (c *control) reg(ctx context.Context, addr uint32) (uint32, error) {
	v, err := c.readRegs(ctx, []uint32{addr})
	if err != nil {
		return 0, err
	}
	return v[0], nil
}

func (c *control) readRegs(ctx context.Context, addrs []uint32) ([]uint32, error) {
	if len(addrs) == 0 || len(addrs) > 8 {
		return nil, errors.New("AR7010: register reads take 1 to 8 addresses")
	}
	req := make([]byte, 0, len(addrs)*4)
	for _, a := range addrs {
		req = be.AppendUint32(req, a)
	}
	rsp, err := c.command(ctx, wmiRegRead, req)
	if err != nil {
		return nil, err
	}
	if len(rsp) != len(req) {
		return nil, fmt.Errorf("AR7010: register %#x expected %d bytes got %d", addrs[0], len(req), len(rsp))
	}
	vals := make([]uint32, len(addrs))
	for i := range vals {
		vals[i] = be.Uint32(rsp[4*i:])
	}
	return vals, nil
}

type setting struct{ addr, value uint32 }

func (c *control) set(ctx context.Context, regs ...setting) error {
	for len(regs) > 0 {
		n := min(len(regs), maxCmdNumber)
		data := make([]byte, 0, n*8)
		for _, r := range regs[:n] {
			data = be.AppendUint32(data, r.addr)
			data = be.AppendUint32(data, r.value)
		}
		if _, err := c.command(ctx, wmiRegWrite, data); err != nil {
			return fmt.Errorf("AR7010: register write %#x: %w", regs[0].addr, err)
		}
		regs = regs[n:]
	}
	return nil
}

func (c *control) rmw(ctx context.Context, addr, clear, set uint32) error {
	var b [12]byte
	be.PutUint32(b[:], addr)
	be.PutUint32(b[4:], set)
	be.PutUint32(b[8:], clear)
	_, err := c.command(ctx, wmiRegRMW, b[:])
	return err
}

func (c *control) waitReg(ctx context.Context, addr, mask, want uint32) (uint32, error) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	for {
		v, err := c.reg(ctx, addr)
		if err != nil {
			return 0, err
		}
		if v&mask == want {
			return v, nil
		}
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("AR7010: register %#x still %#x: %w", addr, v, ctx.Err())
		case <-time.After(100 * time.Microsecond):
		}
	}
}

func Download(ctx context.Context, u *usr.USB) error {
	img, err := firmware.LoadExternal("ath9k_htc", firmwareName, firmwareAlt)
	if err != nil {
		return err
	}
	data := img.Data
	if len(data) <= 0x2004 || len(data) > flashSize-firmwareBase+4 || len(data)%4 != 0 {
		return fmt.Errorf("AR7010: invalid firmware size %d", len(data))
	}
	var checksum, nonzero uint32
	for pos := 0; pos < len(data); pos += 4 {
		w := be.Uint32(data[pos:])
		checksum ^= w
		nonzero |= w
	}
	if checksum != 0 || nonzero == 0 {
		return errors.New("AR7010: invalid firmware checksum or empty image")
	}
	for pos := 0; pos < len(data); pos += fwChunk {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := min(pos+fwChunk, len(data))
		if err := u.ControlOut(downloadReq, uint16((firmwareBase+pos)>>8), 0, data[pos:end]); err != nil {
			return fmt.Errorf("AR7010: firmware offset %#x: %w", pos, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err = u.ControlOut(downloadComplete, uint16(firmwareText7010>>8), 0, nil)
	if disconnectedUSB(err) {
		return nil
	}
	return err
}

var (
	usbTransferStall   = gousb.TransferStall
	usbTransferTimeout = gousb.TransferTimedOut
)

func disconnectedUSB(err error) bool {
	return errors.Is(err, gousb.ErrorNoDevice) || errors.Is(err, gousb.TransferNoDevice)
}
