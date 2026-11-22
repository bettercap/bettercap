package mt76

import (
	"encoding/binary"
	"fmt"
	"time"
)

// bus is the register window a driver needs. The real implementation is the
// USB one; tests use a fake register map, which is why all the register
// protocol below (kick/poll sequences, eFUSE address math, BBP/RF banking) is
// testable without hardware.
type bus interface {
	read(reg uint16) (uint32, error)
	write(reg uint16, val uint32) error
	write2(reg, val uint16) error
	readRegion(reg uint16, buf []byte) error
	writeRegion(reg uint16, buf []byte) error
	writeFW(payload []byte) error
}

func (d *Driver) read(reg uint16) (uint32, error)       { return d.bus.read(reg) }
func (d *Driver) write(reg uint16, val uint32) error    { return d.bus.write(reg, val) }
func (d *Driver) write2(reg, val uint16) error          { return d.bus.write2(reg, val) }
func (d *Driver) readRegion(reg uint16, b []byte) error { return d.bus.readRegion(reg, b) }

// efuseRead2 ports mtw_efuse_read_2(): the address is in 16-bit words, the
// controller works on 16-byte blocks, and the result is picked out of one of
// the four 32-bit DATA registers.
func (d *Driver) efuseRead2(addr uint16) (uint16, error) {
	tmp, err := d.read(MTW_EFUSE_CTRL)
	if err != nil {
		return 0, err
	}

	addr *= 2

	tmp &^= MTW_EFSROM_MODE_MASK | MTW_EFSROM_AIN_MASK
	tmp |= (uint32(addr) &^ 0xf) << MTW_EFSROM_AIN_SHIFT
	tmp |= MTW_EFSROM_KICK

	if err := d.write(MTW_EFUSE_CTRL, tmp); err != nil {
		return 0, err
	}

	ready := false
	for i := 0; i < 100; i++ {
		if tmp, err = d.read(MTW_EFUSE_CTRL); err != nil {
			return 0, err
		}
		if tmp&MTW_EFSROM_KICK == 0 {
			ready = true
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if !ready {
		return 0, fmt.Errorf("mt76: timeout reading eFUSE")
	}

	if tmp&MTW_EFUSE_AOUT_MASK == MTW_EFUSE_AOUT_MASK {
		return 0xffff, nil // address not present
	}

	// DATA0 holds words 0-1, DATA1 2-3, DATA2 4-5, DATA3 6-7.
	reg := uint16(MTW_EFUSE_DATA0) + (addr & 0xc)
	if tmp, err = d.read(reg); err != nil {
		return 0, err
	}

	if addr&2 != 0 {
		return uint16(tmp >> 16), nil
	}
	return uint16(tmp & 0xffff), nil
}

// bbpRead ports mtw_bbp_read().
func (d *Driver) bbpRead(reg uint8) (uint8, error) {
	ready := false
	for i := 0; i < 10; i++ {
		tmp, err := d.read(MTW_BBP_CSR)
		if err != nil {
			return 0, err
		}
		if tmp&MTW_BBP_CSR_KICK == 0 {
			ready = true
			break
		}
	}
	if !ready {
		return 0, fmt.Errorf("mt76: timeout waiting for BBP")
	}

	if err := d.write(MTW_BBP_CSR, MTW_BBP_CSR_READ|MTW_BBP_CSR_KICK|uint32(reg)<<8); err != nil {
		return 0, err
	}

	for i := 0; i < 10; i++ {
		tmp, err := d.read(MTW_BBP_CSR)
		if err != nil {
			return 0, err
		}
		if tmp&MTW_BBP_CSR_KICK == 0 {
			return uint8(tmp & 0xff), nil
		}
	}

	return 0, fmt.Errorf("mt76: timeout reading BBP %d", reg)
}

// bbpWrite ports mtw_bbp_write().
func (d *Driver) bbpWrite(reg, val uint8) error {
	ready := false
	for i := 0; i < 10; i++ {
		tmp, err := d.read(MTW_BBP_CSR)
		if err != nil {
			return err
		}
		if tmp&MTW_BBP_CSR_KICK == 0 {
			ready = true
			break
		}
	}
	if !ready {
		return fmt.Errorf("mt76: timeout waiting for BBP")
	}

	return d.write(MTW_BBP_CSR, MTW_BBP_CSR_KICK|uint32(reg)<<8|uint32(val))
}

// bankShift is where the RF bank selector lives: MT7601 uses a different field
// than the newer parts.
func (d *Driver) bankShift() uint {
	if d.asicVer == 0x7601 {
		return MT7601_BANK_SHIFT
	}
	return MT7610_BANK_SHIFT
}

// rfRead ports mtw_rf_read().
func (d *Driver) rfRead(bank, reg uint8) (uint8, error) {
	ready := false
	for i := 0; i < 100; i++ {
		tmp, err := d.read(MTW_RF_CSR)
		if err != nil {
			return 0, err
		}
		if tmp&MTW_RF_CSR_KICK == 0 {
			ready = true
			break
		}
	}
	if !ready {
		return 0, fmt.Errorf("mt76: timeout waiting for RF")
	}

	cmd := MTW_RF_CSR_KICK | uint32(bank&0xf)<<d.bankShift() | uint32(reg)<<8
	if err := d.write(MTW_RF_CSR, cmd); err != nil {
		return 0, err
	}

	for i := 0; i < 100; i++ {
		tmp, err := d.read(MTW_RF_CSR)
		if err != nil {
			return 0, err
		}
		if tmp&MTW_RF_CSR_KICK == 0 {
			return uint8(tmp & 0xff), nil
		}
	}

	return 0, fmt.Errorf("mt76: timeout reading RF %d/%d", bank, reg)
}

// rfWrite ports mtw_rf_write().
func (d *Driver) rfWrite(bank, reg, val uint8) error {
	ready := false
	for i := 0; i < 10; i++ {
		tmp, err := d.read(MTW_RF_CSR)
		if err != nil {
			return err
		}
		if tmp&MTW_RF_CSR_KICK == 0 {
			ready = true
			break
		}
	}
	if !ready {
		return fmt.Errorf("mt76: timeout waiting for RF")
	}

	cmd := MTW_RF_CSR_WRITE | MTW_RF_CSR_KICK |
		uint32(bank&0xf)<<d.bankShift() | uint32(reg)<<8 | uint32(val)
	return d.write(MTW_RF_CSR, cmd)
}

// mcuCmd ports mtw_mcu_cmd(): the command travels as a firmware DMA frame on
// the MCU bulk endpoint, with the 4-byte descriptor prepended.
func (d *Driver) mcuCmd(cmd uint8, payload []byte) error {
	if d.monitorMCU != nil {
		_, err := d.monitorMCU.mcu(d.ctx, cmd, payload, cmd == 31)
		return err
	}
	frame := make([]byte, 4+len(payload))
	binary.LittleEndian.PutUint16(frame[0:2], uint16(len(payload)+8))
	flags := uint16(MTW_TXD_CMD | MTW_TXD_MCU | (uint16(cmd)&0x1f)<<MTW_TXD_CMD_SHIFT)
	binary.LittleEndian.PutUint16(frame[2:4], flags)
	copy(frame[4:], payload)

	return d.bus.writeFW(frame)
}
