// SPDX-License-Identifier: ISC
// Portions derived from Linux mt7615/usb.c, usb_mcu.c and usb_sdio.c.
package mt7663u

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
	"github.com/google/gousb"
)

const (
	mt7663VendorIn     = 0xc0
	mt7663VendorOut    = 0x40
	mt7663ReadExt      = 0x63
	mt7663WriteExt     = 0x66
	mt7663PowerOn      = 0x04
	mt7663HWRev        = 0x80000000
	mt7663HWChipID     = 0x80000008
	mt7663ConnOnMisc   = 0x81021140
	mt7663TopMisc2     = 0x80020134
	mt7663FWPwrOn      = 1 << 1
	mt7663FWN9Ready    = 1 << 2
	mt7663EfuseBase    = 0x78011000
	mt7663EfuseCtrl    = 0x008
	mt7663EfuseRData0  = 0x030
	mt7663EfuseKick    = 1 << 30
	mt7663EfuseValid   = 1 << 29
	mt7663EfuseAin     = 0x03ff0000
	mt7663EfuseAout    = 0x3f
	mt7663UdmaTXQsel   = 0x7c000008
	mt7663FwDLEna      = 1 << 3
	mt7663UdmaWLCfg0   = 0x7c000018
	mt7663WLRxEn       = 1 << 22
	mt7663WLTxEn       = 1 << 23
	mt7663WLRxMPszPad0 = 1 << 18
	mt7663Tick1usEn    = 1 << 20
	mt7663EPInBulk     = 0x84
	mt7663EPOutMCU     = 8
	mt7663EPOutData    = 4
)

type registers struct {
	ctx context.Context
	usb *usr.USB
}

func (r registers) read(addr uint32) (uint32, error) {
	var b [4]byte
	if err := r.usb.ControlIn(mt7663ReadExt, uint16(addr>>16), uint16(addr), b[:]); err != nil {
		return 0, fmt.Errorf("mt7663u: read %#08x: %w", addr, err)
	}
	return binary.LittleEndian.Uint32(b[:]), nil
}
func (r registers) write(addr, value uint32) error {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], value)
	if err := r.usb.ControlOut(mt7663WriteExt, uint16(addr>>16), uint16(addr), b[:]); err != nil {
		return fmt.Errorf("mt7663u: write %#08x: %w", addr, err)
	}
	return nil
}
func (r registers) update(addr, clear, set uint32) error {
	v, err := r.read(addr)
	if err != nil {
		return err
	}
	return r.write(addr, v&^clear|set)
}

func (r registers) efuse16(addr uint16) ([]byte, error) {
	ctrl, err := r.read(mt7663EfuseBase + mt7663EfuseCtrl)
	if err != nil {
		return nil, err
	}
	ctrl &^= mt7663EfuseAin | 0xc0
	ctrl |= (uint32(addr&^0xf) << 16) & mt7663EfuseAin
	ctrl |= mt7663EfuseKick
	if err := r.write(mt7663EfuseBase+mt7663EfuseCtrl, ctrl); err != nil {
		return nil, err
	}
	for i := 0; i < 1000; i++ {
		v, err := r.read(mt7663EfuseBase + mt7663EfuseCtrl)
		if err != nil {
			return nil, err
		}
		if v&mt7663EfuseKick == 0 {
			if v&mt7663EfuseAout == mt7663EfuseAout || v&mt7663EfuseValid == 0 {
				return make([]byte, 16), nil
			}
			out := make([]byte, 16)
			for j := range 4 {
				w, err := r.read(mt7663EfuseBase + mt7663EfuseRData0 + uint32(j)*4)
				if err != nil {
					return nil, err
				}
				binary.LittleEndian.PutUint32(out[4*j:], w)
			}
			return out, nil
		}
		if r.ctx != nil {
			select {
			case <-r.ctx.Done():
				return nil, r.ctx.Err()
			case <-time.After(time.Microsecond):
			}
		}
	}
	return nil, errors.New("mt7663u: eFuse read timed out")
}

func (r registers) powerOn() error {
	if err := r.usb.ControlOut(mt7663PowerOn, 0x0, 0x1, nil); err != nil {
		return fmt.Errorf("mt7663u: power-on request: %w", err)
	}
	for i := 0; i < 500; i++ {
		v, err := r.read(mt7663ConnOnMisc)
		if err != nil {
			return err
		}
		if v&mt7663FWPwrOn != 0 {
			return nil
		}
		time.Sleep(time.Millisecond)
	}
	return errors.New("mt7663u: firmware power-on timed out")
}

type bulkRead func(context.Context, []byte) (int, error)
type bulkWrite func(context.Context, []byte) (int, error)

// openPipes resolves the bulk pipes used by the MT7663U backend. The software
// ABI assigns commands to OUT endpoint 8 and data/firmware to OUT endpoint 4.
func openPipes(u *usr.USB) (read bulkRead, mcu, data bulkWrite, err error) {
	if u == nil || u.Intf == nil || u.In == nil || u.Out == nil {
		return nil, nil, nil, errors.New("mt7663u: claim WLAN interface first")
	}
	findOut := func(want int) (int, error) {
		found := false
		fallback := 0
		for addr, ep := range u.Intf.Setting.Endpoints {
			if ep.TransferType != gousb.TransferTypeBulk || addr&0x80 != 0 {
				continue
			}
			n := int(addr & 0x0f)
			if n == want {
				return n, nil
			}
			if fallback == 0 || n < fallback {
				fallback = n
			}
			found = true
		}
		if fallback == 0 && !found {
			return 0, errors.New("mt7663u: missing bulk OUT endpoint")
		}
		return fallback, nil
	}
	findIn := func(want int) (int, error) {
		for addr, ep := range u.Intf.Setting.Endpoints {
			if ep.TransferType == gousb.TransferTypeBulk && addr&0x80 != 0 && int(addr&0x0f) == want {
				return want, nil
			}
		}
		for addr, ep := range u.Intf.Setting.Endpoints {
			if ep.TransferType == gousb.TransferTypeBulk && addr&0x80 != 0 {
				return int(addr & 0x0f), nil
			}
		}
		return 0, errors.New("mt7663u: missing bulk IN endpoint")
	}
	in, err := findIn(4)
	if err != nil {
		return nil, nil, nil, err
	}
	iep, err := u.In(in)
	if err != nil || iep == nil {
		return nil, nil, nil, fmt.Errorf("mt7663u: open bulk IN %#x: %w", in, err)
	}
	m, err := findOut(mt7663EPOutMCU)
	if err != nil {
		return nil, nil, nil, err
	}
	d, err := findOut(mt7663EPOutData)
	if err != nil {
		return nil, nil, nil, err
	}
	mep, err := u.Out(m)
	if err != nil || mep == nil {
		return nil, nil, nil, fmt.Errorf("mt7663u: open MCU OUT %#x: %w", m, err)
	}
	dep, err := u.Out(d)
	if err != nil || dep == nil {
		return nil, nil, nil, fmt.Errorf("mt7663u: open data OUT %#x: %w", d, err)
	}
	return iep.ReadContext, mep.WriteContext, dep.WriteContext, nil
}

const (
	mt7663EepromSize   = 1536
	mt7663DmaShdlBase  = 0x5000a000
	mt7663UdmaWLCfg1   = 0x7c00000c
	mt7663HifRst       = 0x50000100
	mt7663HifRstLogicN = 1 << 4
)

// eeprom reads the complete 1.5 KiB MT7663 eFuse map used by firmware.
func (r registers) eeprom() ([]byte, error) {
	empty, err := r.read(mt7663EfuseBase + 0)
	if err != nil {
		return nil, err
	}
	if empty&(1<<30) != 0 {
		return nil, errors.New("mt7663u: eFuse is empty")
	}
	out := make([]byte, mt7663EepromSize)
	for off := 0; off < len(out); off += 16 {
		chunk, err := r.efuse16(uint16(off))
		if err != nil {
			return nil, err
		}
		copy(out[off:], chunk)
	}
	return out, nil
}

func (r registers) dmaSchedInit() error {
	base := uint32(mt7663DmaShdlBase)
	if err := r.update(base+0x01c, 0x00000fff|0x0fff0000, 1|8<<16); err != nil {
		return err
	}
	if err := r.write(base+0x010, 0xffe00006); err != nil {
		return err
	}
	if err := r.update(base+0x00c, 1<<16, 0); err != nil {
		return err
	}
	for i := uint32(0); i < 5; i++ {
		if err := r.write(base+0x020+i*4, 0x3|0x1ff<<16); err != nil {
			return err
		}
	}
	for _, q := range []struct {
		off uint32
		val uint32
	}{{0x0d0, 0x42104210}, {0x0d4, 0x42104210}, {0x0d8, 0x4444}} {
		if err := r.write(base+q.off, q.val); err != nil {
			return err
		}
	}
	for _, kv := range []struct {
		off, val uint32
	}{{0x0b0, 0x6501234f}, {0x0b4, 0xedcba987}, {0x008, 0x7004801c}} {
		if err := r.write(base+kv.off, kv.val); err != nil {
			return err
		}
	}
	if err := r.write(mt7663UdmaWLCfg1, 80000<<8|1); err != nil {
		return err
	}
	if err := r.update(mt7663UdmaWLCfg0, 1<<19, 0); err != nil {
		return err
	}
	if err := r.update(mt7663HifRst, 0, mt7663HifRstLogicN); err != nil {
		return err
	}
	if err := r.update(mt7663UdmaWLCfg0, 0, 1<<21|1<<22|1<<23|1<<18|1<<20|1<<16); err != nil {
		return err
	}
	return r.update(mt7663UdmaWLCfg0, 0xff<<8|0xff, 32<<8|100)
}

// openCmdPipe opens the second bulk IN endpoint used for MCU command replies.
func openCmdPipe(u *usr.USB) (bulkRead, error) {
	if u == nil || u.Dev == nil || u.Intf == nil || u.In == nil {
		return nil, errors.New("mt7663u: claim WLAN interface first")
	}
	in, _, err := u.BulkEndpoints()
	if err != nil {
		return nil, err
	}
	if len(in) < 2 {
		return nil, fmt.Errorf("mt7663u: found %d IN endpoints, need command response endpoint", len(in))
	}
	ep, err := u.In(in[1])
	if err != nil || ep == nil {
		return nil, fmt.Errorf("mt7663u: open command response IN %#x: %w", in[1], err)
	}
	return ep.ReadContext, nil
}

func loadFirmware() (patch, n9 []byte, err error) {
	p, err := firmware.Load("mt7663pr2h_rebb.bin", nil, "mediatek")
	if err != nil {
		return nil, nil, err
	}
	n, err := firmware.Load("mt7663_n9_rebb.bin", nil, "mediatek")
	if err != nil {
		return nil, nil, err
	}
	return p.Data, n.Data, nil
}
