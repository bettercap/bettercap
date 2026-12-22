// Package mt76 implements a userland driver for MediaTek's MT76 USB family.
//
// First target: MT7601U (2.4GHz, 1T1R), ported from FreeBSD's
// sys/dev/usb/wlan/if_mtw.{c,reg.h} which are ISC licensed (see
// PROVENANCE.md). The MT7610U/MT7612U paths share most of this code and are
// next.
//
// This file holds the device state and the ROM read. The USB transport,
// firmware upload and the init/RX/TX loops are layered on top; the register
// protocol below runs against the `bus` interface so it can be unit tested
// without hardware.
package mt76

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"sync/atomic"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// Driver is one MT76 USB device.
type Driver struct {
	bus         bus
	monitorMCU  *mt76x02USB
	receiveOnly bool

	asicVer uint16
	asicRev uint16
	macRev  uint16
	rfRev   uint16
	mac     net.HardwareAddr

	ntxchains uint8
	nrxchains uint8

	lna          [4]uint8
	rssi2ghz     [3]int8
	txmixgain    uint8
	txpow1       [14]int8
	txpow2       [14]int8
	txpow20      [5]uint32
	freqOffset   uint8
	calib2ghz    bool
	ext2ghzLNA   bool
	rfswitch     bool
	chanGroup    int
	bwCalibrated bool

	ctx       context.Context
	cancel    context.CancelFunc
	frames    chan usr.Frame
	done      chan struct{}
	mu        sync.Mutex
	channel   atomic.Pointer[int] // a distinct token for each completed tune
	txSuccess uint64
	progress  usr.ProgressFunc
}

func newDriver(b bus) *Driver {
	return &Driver{bus: b, chanGroup: -1}
}

// readChipID ports the identification half of mtw_attach(): enable the WLAN
// core, wait for the ASIC revision to read back and reject anything that is
// not an MT7601.
func (d *Driver) readChipID() error {
	if err := d.wlanEnable(true); err != nil {
		return err
	}

	var ver uint32
	var err error
	for i := 0; i < 100; i++ {
		if ver, err = d.read(MTW_ASIC_VER); err == nil && ver != 0 && ver != 0xffffffff {
			break
		}
	}
	if ver == 0 || ver == 0xffffffff {
		return fmt.Errorf("mt76: timeout waiting for NIC to initialize (last error: %v)", err)
	}

	d.asicVer = uint16(ver >> 16)
	d.asicRev = uint16(ver & 0xffff)

	if d.asicVer != 0x7601 {
		return fmt.Errorf("mt76: ASIC revision 0x%04x is not supported yet (MT7601U only)", d.asicVer)
	}

	tmp, err := d.read(MTW_MAC_VER_ID)
	if err != nil {
		return err
	}
	d.macRev = uint16(tmp & 0xffff)

	return nil
}

// wlanEnable ports mtw_wlan_enable().
func (d *Driver) wlanEnable(enable bool) error {
	tmp, err := d.read(MTW_WLAN_CTRL)
	if err != nil {
		return err
	}

	if !enable {
		tmp &^= MTW_WLAN_CLK_EN | MTW_WLAN_EN
		if err := d.write(MTW_WLAN_CTRL, tmp); err != nil {
			return err
		}
		osc, err := d.read(MTW_OSC_CTRL)
		if err != nil {
			return err
		}
		return d.write(MTW_OSC_CTRL, osc&^MTW_OSC_EN)
	}

	tmp &^= MTW_WLAN_CLK_EN
	tmp |= MTW_WLAN_EN
	if err := d.write(MTW_WLAN_CTRL, tmp); err != nil {
		return err
	}

	tmp |= MTW_WLAN_CLK_EN
	if err := d.write(MTW_WLAN_CTRL, tmp); err != nil {
		return err
	}

	osc, err := d.read(MTW_OSC_CTRL)
	if err != nil {
		return err
	}
	osc |= MTW_OSC_EN
	if err := d.write(MTW_OSC_CTRL, osc); err != nil {
		return err
	}
	return d.write(MTW_OSC_CTRL, osc|MTW_OSC_CAL_REQ)
}

// MAC returns the address read from the ROM.
func (d *Driver) MAC() net.HardwareAddr { return d.mac }

// Channels returns the tunable channel numbers (2.4GHz only for MT7601U).
func (d *Driver) Channels() []int {
	channels := make([]int, 0, len(rfChannels))
	for _, c := range rfChannels {
		if c.channel >= 1 && c.channel <= 14 {
			channels = append(channels, int(c.channel))
		}
	}
	return channels
}

// read word by word from the eFUSE, as mtw_read_eeprom() does.
func (d *Driver) srom(addr uint16) (uint16, error) {
	return d.efuseRead2(addr)
}

// Function-like macros from if_mtwreg.h.
const (
	MTW_TX_PWR_CFG_base = 0x1314
)

func usbRxAggTo(n uint32) uint32  { return n & 0xff }
func usbRxAggLmt(n uint32) uint32 { return (n & 0xff) << 8 }

func le16Pair(lo, hi byte) uint16 { return binary.LittleEndian.Uint16([]byte{lo, hi}) }
