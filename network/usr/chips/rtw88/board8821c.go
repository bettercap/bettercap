package rtw88

import (
	"context"
	"errors"
	"slices"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

func Matches8821CU(vid, pid uint16) bool {
	return slices.Contains(ids8821CU[:], [2]uint16{vid, pid})
}

// Board8821CU includes the shared-antenna configuration and thermal sensor offset.
type Board8821CU struct {
	Board
	Bluetooth         bool
	Antennas          byte
	SingleAntennaPath byte
	ThermalOffset     int
	PackageType       byte // populated by the firmware capability report
	swing             [2]byte
	gainTrim          [6]byte // physical 2.4 GHz byte and five 5 GHz groups
}

// Inspect8821CU reads the Wi-Fi eFuse on a vendor-class interface of a USB combo device.
func Inspect8821CU(ctx context.Context, u *usr.USB) (Board8821CU, error) {
	if u != nil && u.Intf != nil && u.Intf.Setting.Class != gousb.ClassVendorSpec {
		return Board8821CU{}, errors.New("RTL8821CU requires its vendor-class WLAN interface")
	}
	f, err := readFactory(ctx, u, factoryLayout{name: "RTL8821CU", chipID: 9, maxCut: 15, physical: 512, logical: 512, protected: 96, macOffset: 0x107, voltageReg: 0x37, voltageMask: 0x80})
	if err != nil {
		return Board8821CU{}, err
	}
	b := Board8821CU{Board: f.Board, Antennas: 1}
	for i, offset := range [...]int{0xc6, 0xc7} {
		if v := f.logical[offset]; v != 0xff {
			b.swing[i] = v & 3
		}
	}
	for i, offset := range [...]int{0x1ee, 0x1ec, 0x1e8, 0x1e4, 0x1e0, 0x1dc} {
		b.gainTrim[i] = f.physical[offset]
	}
	b.RFE = f.logical[0xca] // 0xff is a distinct, unfused front-end selection here
	b.Bluetooth = f.logical[0xc1]>>5 == 1 && f.btPower&(1<<18) != 0
	if v := f.logical[0xc3]; v != 0xff {
		b.Antennas = 2 - v&1
		b.SingleAntennaPath = v >> 6 & 1
	}
	if v := f.physical[thermalTrim8821C]; v != 0xff {
		b.ThermalOffset = int(v >> 1 & 15)
		if v&1 == 0 {
			b.ThermalOffset = -b.ThermalOffset
		}
	}
	return b, nil
}
