package rtw88

import (
	"context"
	"errors"
	"slices"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

// Matches8822CU uses endpoint descriptors to resolve the TP-Link ID shared
// with MT7612U before either chip receives a vendor-specific control request.
func Matches8822CU(desc *gousb.DeviceDesc) bool {
	id := [2]uint16{uint16(desc.Vendor), uint16(desc.Product)}
	if !slices.Contains(ids8822CU[:], id) {
		return false
	}
	if id != [2]uint16{0x2357, 0x0137} {
		return true
	}
	cfg, ok := desc.Configs[1]
	return ok && config8822CU(cfg)
}

func config8822CU(cfg gousb.ConfigDesc) bool {
	if usr.HasBulkEndpoint(cfg, 0x85) {
		return false
	}
	for _, intf := range cfg.Interfaces {
		for _, alt := range intf.AltSettings {
			if alt.Class != gousb.ClassVendorSpec {
				continue
			}
			for addr, ep := range alt.Endpoints {
				if addr&0x80 != 0 && ep.TransferType == gousb.TransferTypeBulk {
					return true
				}
			}
		}
	}
	return false
}

// Board8822CU records the factory path selection before firmware reports
// package and antenna limits. A zero PathBitmap means no factory override.
type Board8822CU struct {
	Board
	Autoload, Bluetooth, TwoChains             bool
	PathBitmap                                 byte
	PackageType, HardwareSubtype, AntennaCount byte
	useTSSI                                    bool
	thermalTrim                                [2]byte
}

func Inspect8822CU(ctx context.Context, u *usr.USB) (Board8822CU, error) {
	if u != nil && u.Intf != nil && u.Intf.Setting.Class != gousb.ClassVendorSpec {
		return Board8822CU{}, errors.New("RTL8822CU requires its WLAN interface")
	}
	f, err := readFactory(ctx, u, factoryLayout{name: "RTL8822CU", chipID: 0x13, testModeMask: 1 << 20, maxCut: 15, physical: 512, logical: 768, protected: 124, macOffset: 0x157, voltageReg: 0x29, voltageMask: 1})
	if err != nil {
		return Board8822CU{}, err
	}
	if f.logical[0xca] == 0xff {
		return Board8822CU{}, errors.New("RTL8822CU factory RFE type is unprogrammed")
	}
	b := Board8822CU{Board: f.Board, Autoload: f.boot&0x20 != 0, Bluetooth: f.logical[0xc1]>>5 == 1, TwoChains: f.sysConfig&(1<<27) != 0}
	b.thermalTrim = [2]byte{f.physical[0x1ef], f.physical[0x1b0]}
	mode := f.logical[0xc8] >> 4
	b.useTSSI = mode >= 4 && mode <= 7
	if paths := f.logical[0xc9]; slices.Contains([]byte{0x33, 0x13, 0x23, 0x11, 0x22}, paths) {
		b.PathBitmap = paths
	}
	b.CrystalCap = f.logical[0xb9]
	if b.Bluetooth {
		b.CrystalCap &= 0x7f
		if b.CrystalCap == 0x7f {
			lo, hi := f.logical[0x110]&0x7f, f.logical[0x111]&0x7f
			b.CrystalCap = 0x40
			if lo != 0x40 && lo != 0x7f && hi != 0x40 && hi != 0x7f {
				b.CrystalCap = lo
			}
		}
	} else if b.CrystalCap == 0xff {
		b.CrystalCap = 0x3f
	}
	return b, nil
}
