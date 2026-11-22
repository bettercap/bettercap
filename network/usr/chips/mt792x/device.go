// Package mt792x implements the MT7921AU (Connac2) and MT7925AU (Connac3)
// USB WLAN protocols.
package mt792x

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type Family uint16

const (
	MT7921AU Family = C2_MT_CHIP_ID_EXPECTED // MT7961 USB silicon
	MT7925AU Family = C3_MT_CHIP_ID_EXPECTED
)

// FamilyForUSB identifies the WLAN function's chipset from its USB ID.
func FamilyForUSB(vid, pid uint16) Family {
	switch uint32(vid)<<16 | uint32(pid) {
	case 0x0e8d7961, 0x35746211, 0x08469060, 0x08469065, 0x35bc0107:
		return MT7921AU
	case 0x0e8d7925, 0x08469072:
		return MT7925AU
	}
	return 0
}

func (f Family) String() string {
	switch f {
	case MT7921AU:
		return "MT7921AU"
	case MT7925AU:
		return "MT7925AU"
	}
	return fmt.Sprintf("unknown MT792x (%#04x)", uint16(f))
}

type Board struct {
	Family     Family
	Revision   uint8
	PowerState uint8 // low two bits of MT_CONN_ON_MISC, 3 when firmware is ready
}

type Capabilities struct {
	MAC                          net.HardwareAddr
	AntennaMask                  uint8
	Band2GHz, Band5GHz, Band6GHz bool
}

type controlTransfer func(typ, req uint8, value, index uint16, data []byte) (int, error)
type bulkTransfer func(context.Context, []byte) (int, error)

func readReg(ctrl controlTransfer, recipient byte, reg uint32) (uint32, error) {
	var buf [4]byte
	n, err := ctrl(recipient, MT_VEND_READ_EXT, uint16(reg>>16), uint16(reg), buf[:])
	if err == nil && n != len(buf) {
		err = io.ErrUnexpectedEOF
	}
	if err != nil {
		return 0, fmt.Errorf("MT792x register %#08x: %w", reg, err)
	}
	return binary.LittleEndian.Uint32(buf[:]), nil
}

func identify(f Family, ctrl controlTransfer) (Board, error) {
	if f != MT7921AU && f != MT7925AU {
		return Board{}, fmt.Errorf("unsupported %s", f)
	}
	recipient := byte(MT_REQ_IN_VENDOR)
	if f == MT7921AU {
		recipient = C2_MT_VEND_REQ_IN
	}
	id, err := readReg(ctrl, recipient, MT_HW_CHIPID)
	if err != nil {
		return Board{}, err
	}
	if uint16(id) != uint16(f) {
		return Board{}, fmt.Errorf("%s: unexpected silicon ID %#04x", f, uint16(id))
	}
	rev, err := readReg(ctrl, recipient, MT_HW_REV)
	if err != nil {
		return Board{}, err
	}
	misc, err := readReg(ctrl, MT_REQ_IN_VENDOR, MT_CONN_ON_MISC)
	if err != nil {
		return Board{}, err
	}
	if misc == 0xffffffff || rev == 0xffffffff {
		return Board{}, fmt.Errorf("%s: unreadable revision or power state", f)
	}
	return Board{f, uint8(rev), uint8(misc & MT_TOP_MISC2_FW_N9_RDY)}, nil
}

// Inspect reads the chip identity, silicon revision and firmware power latch.
func Inspect(usb *usr.USB) (Board, error) {
	if usb == nil || usb.Dev == nil || usb.Dev.Desc == nil {
		return Board{}, errors.New("MT792x: missing USB device")
	}
	d := usb.Dev.Desc
	return identify(FamilyForUSB(uint16(d.Vendor), uint16(d.Product)), usb.Dev.Control)
}

func receiverEndpoints(u *usr.USB) (bulkTransfer, bulkTransfer, error) {
	in, err := u.In(EP_IN_BULK & 0x0f)
	if err != nil {
		return nil, nil, fmt.Errorf("MT792x WLAN input: %w", err)
	}
	out, err := u.Out(EP_OUT_MCU)
	if err != nil {
		return nil, nil, fmt.Errorf("MT792x MCU output: %w", err)
	}
	return in.ReadContext, out.WriteContext, nil
}
