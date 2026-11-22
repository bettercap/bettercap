// Package rtw89 implements the Realtek RTL8922AU USB WLAN protocol.
package rtw89

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func Matches8922AU(vid, pid uint16) bool { return slices.Contains(wlanIDs[:], [2]uint16{vid, pid}) }

type Board struct {
	Cut, AnalogCut, HardwareID uint8
	AnalogID                   uint16
	FirmwareStatus             uint8
}

type registers struct {
	ctx context.Context
	u   *usr.USB
	err error
}

func (r *registers) transfer(addr uint32, width int, value uint32, read bool) uint32 {
	if r.err != nil {
		return 0
	}
	if r.err = r.ctx.Err(); r.err != nil {
		return 0
	}
	var raw [4]byte
	if read {
		r.err = r.u.ControlIn(RTW89_USB_VENQT, uint16(addr), uint16(addr>>16), raw[:width])
	} else {
		binary.LittleEndian.PutUint32(raw[:], value)
		r.err = r.u.ControlOut(RTW89_USB_VENQT, uint16(addr), uint16(addr>>16), raw[:width])
	}
	if r.err != nil {
		r.err = fmt.Errorf("RTL8922AU register %#06x: %w", addr, r.err)
		return 0
	}
	return binary.LittleEndian.Uint32(raw[:])
}

func (r *registers) write(addr uint32, width int, value uint32) {
	r.transfer(addr, width, value, false)
}

func (r *registers) read(addr uint32, width int) uint32 {
	if addr < R_AX_CMAC_REG_START || addr > R_AX_CMAC_REG_END {
		return r.transfer(addr, width, 0, true)
	}
	for i := 0; i <= MAC_REG_POOL_COUNT; i++ {
		v := r.transfer(addr&^3, 4, 0, true)
		if r.err != nil {
			return 0
		}
		if v != RTW89_R32_DEAD {
			return v >> (8 * (addr & 3)) & (uint32(0xffffffff) >> (32 - 8*width))
		}
		if i < MAC_REG_POOL_COUNT {
			r.write(R_AX_CK_EN, 4, B_AX_CMAC_ALLCKEN)
		}
	}
	r.err = fmt.Errorf("RTL8922AU CMAC clock unavailable for register %#06x", addr)
	return 0
}

func (r *registers) update(addr uint32, width int, clear, set uint32) {
	r.write(addr, width, r.read(addr, width)&^clear|set)
}

func (r *registers) poll(addr uint32, width int, mask, want uint32, delay, timeout time.Duration) uint32 {
	deadline := time.Now().Add(timeout)
	for r.err == nil {
		v := r.read(addr, width)
		if v&mask == want || r.err != nil {
			return v
		}
		if !time.Now().Before(deadline) {
			r.err = fmt.Errorf("RTL8922AU register %#06x: timed out reading %#x, mask %#x want %#x", addr, v, mask, want)
			break
		}
		if delay > 0 {
			select {
			case <-r.ctx.Done():
				r.err = r.ctx.Err()
			case <-time.After(delay):
			}
		}
	}
	return 0
}

func (r *registers) xtalRead(addr byte) byte {
	r.write(R_AX_WLAN_XTAL_SI_CTRL, 4, B_AX_WL_XTAL_SI_CMD_POLL|XTAL_SI_NORMAL_READ<<24|uint32(addr))
	v := r.poll(R_AX_WLAN_XTAL_SI_CTRL, 4, B_AX_WL_XTAL_SI_CMD_POLL, 0, 50*time.Microsecond, 50*time.Millisecond)
	return byte(v >> 8)
}

// Inspect reads chip identity using the supplied WLAN interface. The crystal
// serial reads submit register addresses without changing oscillator settings.
func Inspect(ctx context.Context, u *usr.USB) (Board, error) {
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return Board{}, errors.New("RTL8922AU needs its WLAN control endpoint")
	}
	r := registers{ctx: ctx, u: u}
	cfg := r.read(R_AX_SYS_CFG1, 4)
	if r.err != nil {
		return Board{}, r.err
	}
	if cfg == 0xffffffff || cfg == RTW89_R32_DEAD {
		return Board{}, errors.New("RTL8922AU has an unreadable system configuration")
	}
	b := Board{Cut: byte((cfg & B_AX_CHIP_VER_MASK) >> bits.TrailingZeros32(B_AX_CHIP_VER_MASK))}
	b.AnalogCut = r.xtalRead(XTAL_SI_CV) & XTAL_SI_ACV_MASK
	b.HardwareID = byte(r.read(R_BE_SYS_CHIPINFO, 4) & B_BE_HW_ID_MASK)
	lo := r.xtalRead(XTAL_SI_CHIP_ID_L)
	hi := r.xtalRead(XTAL_SI_CHIP_ID_H)
	b.AnalogID = uint16(hi)<<8 | uint16(lo)
	v := r.read(R_BE_WCPU_FW_CTRL, 4)
	b.FirmwareStatus = byte((v & B_BE_WCPU_FWDL_STATUS_MASK) >> bits.TrailingZeros32(B_BE_WCPU_FWDL_STATUS_MASK))
	if r.err != nil {
		return Board{}, r.err
	}
	return b, nil
}

func endpoints(u *usr.USB) (in, out []int, err error) {
	if u == nil || u.Intf == nil {
		return nil, nil, errors.New("RTL8922AU needs a claimed WLAN interface")
	}
	for addr, ep := range u.Intf.Setting.Endpoints {
		if ep.TransferType != gousb.TransferTypeBulk {
			continue
		}
		if addr&0x80 != 0 {
			in = append(in, int(addr&15))
		} else {
			out = append(out, int(addr))
		}
	}
	slices.Sort(in)
	slices.Sort(out)
	if len(in) == 0 || len(out) < 3 {
		return nil, nil, fmt.Errorf("RTL8922AU WLAN interface has %d bulk IN and %d bulk OUT endpoints", len(in), len(out))
	}
	return
}
