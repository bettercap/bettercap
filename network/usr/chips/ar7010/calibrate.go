// SPDX-License-Identifier: ISC
package ar7010

import "fmt"

func noiseFloorValue(db int) uint32 { return uint32((db << 1) & 0x1ff) }

func (p *phy) calibrationRegs() {
	if !p.is9287() {
		p.change(arPhyADCCtl, arPhyADCOffPWDADC, 0)
	}
	p.change(arPhyAGCControl, 0, arPhyAGCControlFltrCal)
	p.change(arPhyAGCControl, 0, arPhyAGCControlCal)
	p.wait(arPhyAGCControl, arPhyAGCControlCal, 0)
	if !p.is9287() {
		p.change(arPhyADCCtl, 0, arPhyADCOffPWDADC)
	}
	p.change(arPhyAGCControl, arPhyAGCControlFltrCal, 0)
}

func (p *phy) noiseFloor() {
	nfs := []uint32{arPhyCCA, arPhyCh1CCA, arPhyCh2CCA, arPhyExtCCA, arPhyCh1ExtCCA, arPhyCh2ExtCCA}
	chainmask := (uint32(p.board.RXMask) << 3) | uint32(p.board.RXMask)
	for i, reg := range nfs {
		if chainmask&(1<<i) == 0 || (i >= 3) {
			continue
		}
		p.change(reg, 0x1ff, noiseFloorValue(-112))
	}
	p.change(arPhyAGCControl, arPhyAGCControlEnableNF|arPhyAGCControlNoUpdate, arPhyAGCControlNF)
	p.wait(arPhyAGCControl, arPhyAGCControlNF, 0)
	for i, reg := range nfs {
		if chainmask&(1<<i) == 0 || (i >= 3) {
			continue
		}
		p.change(reg, 0x1ff, noiseFloorValue(-50))
	}
	if p.err == nil {
		p.change(arPhyAGCControl, arPhyAGCControlNoUpdate, arPhyAGCControlEnableNF|arPhyAGCControlNF)
	}
}

func (p *phy) iqCalibration() {
	p.field(arPhyTimingCtrl4, arPhyTimingCtrl4IQCalLog, 10)
	p.write(arPhyCalMode, 0)
	p.change(arPhyTimingCtrl4, 0, arPhyTimingCtrl4DoCal)
	p.wait(arPhyTimingCtrl4, arPhyTimingCtrl4DoCal, 0)
	if p.err != nil {
		return
	}
	for chain := 0; chain < 2; chain++ {
		if p.board.RXMask&(1<<chain) == 0 {
			continue
		}
		base := uint32(arPhyCalMeas0 + chain*0x1000)
		powerI := p.read(base)
		powerQ := p.read(base + 4)
		iqCorr := p.read(base + 8)
		if p.err != nil {
			return
		}
		neg := false
		if iqCorr > 0x80000000 {
			iqCorr = ^iqCorr + 1
			neg = true
		}
		iDenom := (powerI/2 + powerQ/2) / 128
		qDenom := powerQ / 64
		if powerQ == 0 || iDenom == 0 || qDenom == 0 {
			continue
		}
		iCoff := (iqCorr / iDenom) & 0x3f
		if !neg {
			iCoff = 0x40 - iCoff
		}
		qCoff := int32(powerI/qDenom) - 64
		if qCoff > 15 {
			qCoff = 15
		} else if qCoff <= -16 {
			qCoff = -16
		}
		reg := uint32(arPhyTimingCtrl4 + chain*0x1000)
		p.field(reg, arPhyTimingCtrl4IQCorrI, iCoff)
		p.field(reg, arPhyTimingCtrl4IQCorrQ, uint32(qCoff))
	}
	p.change(arPhyTimingCtrl4, 0, arPhyTimingCtrl4IQCorrEn)
}

func (p *phy) calibrate(channel int) error {
	_ = channel
	p.calibrationRegs()
	if p.err != nil {
		return fmt.Errorf("AR7010 AGC calibration: %w", p.err)
	}
	p.noiseFloor()
	if p.err != nil {
		return fmt.Errorf("AR7010 noise floor: %w", p.err)
	}
	p.iqCalibration()
	if p.err != nil {
		return fmt.Errorf("AR7010 IQ calibration: %w", p.err)
	}
	p.olcTemperatureCompensation()
	if p.err != nil {
		return fmt.Errorf("AR7010 TX power compensation: %w", p.err)
	}
	return nil
}
