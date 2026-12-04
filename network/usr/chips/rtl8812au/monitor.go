package rtl8812au

import (
	"encoding/binary"
	"time"
)

func (b Board) configureMAC(r *registerIO) {
	cfg := &chips[b.chip]
	b.selector().apply(cfg.mac, func(reg uint16, value uint32) { r.write8(reg, byte(value)) })
	if b.chip == rtl8821 {
		r.write32(R92C_RQPN_NPQ, 4<<16)
		r.write32(R92C_RQPN, 0x80e30808)
	} else {
		r.write8(R92C_RQPN_NPQ, 0)
		r.write32(R92C_RQPN, 0x80d61010)
	}
	for _, reg := range []uint16{R92C_TXPKTBUF_BCNQ_BDNY, R92C_TXPKTBUF_MGQ_BDNY, R92C_TXPKTBUF_WMAC_LBK_BF_HD, R92C_TRXFF_BNDY, R92C_TDECTRL + 1} {
		r.write8(reg, cfg.pageBoundary)
	}
	r.write16(R92C_TRXFF_BNDY+2, 0x3e7f) // RX FIFO boundary, leaves space for firmware reports
	if b.chip == rtl8812 {
		r.write8(R92C_PBP, 0x30)
	}
	r.write8(R92C_RX_DRVINFO_SZ, 4) // four eight-byte PHY status units
	r.write32(0xb0, 0)
	r.write32(0xb8, 0)
	r.write32(R92C_MAR, 0xffffffff)
	r.write32(R92C_MAR+4, 0xffffffff)
	r.write16(R92C_RXDMA_AGG_PG_TH, 0x2005)
	r.update8(R92C_TRXDMA_CTRL, 0, R92C_TRXDMA_CTRL_RXDMA_AGG_EN) // USB RX aggregation
	r.write8(0xf050, 1)
	r.write16(R92C_RXDMA_STATUS, 0x7400)
	r.write8(R92C_RXDMA_STATUS+1, 0xf5)
	var burst byte = 0x0e // SuperSpeed, 1024 bytes
	if b.chip == rtl8821 || r.read8(R92C_TYPE_ID+3)&0x80 != 0 {
		burst = 0x1e // high speed, 512 bytes
		if r.read8(0xfe17)&0x30 != 0 {
			burst = 0x2e
		}
	} else {
		r.update8(0xf008, 0x18, 0)
	}
	r.update8(R12A_RXDMA_PRO, 0x3e, burst)
	r.update8(R12A_HT_SINGLE_AMPDU, 0, 0x80)
	r.write8(R92C_RX_PKT_LIMIT, 0x18)
}

func (b Board) lna(r *registerIO, gain uint32) {
	for path := range chips[b.chip].radios {
		b.updateRF(r, path, 0xef, 1<<19, 1<<19)
		r.writeRF(path, 0x30, 0x18000)
		r.writeRF(path, 0x31, chips[b.chip].lnaMode)
		r.writeRF(path, 0x32, gain)
		b.updateRF(r, path, 0xef, 1<<19, 0)
	}
}

// Search for the energy-detect threshold with both LNAs disabled. The
// spectrum measurement comes from this board's live debug port at each boot.
func (b Board) measureNoise(r *registerIO) int {
	b.lna(r, chips[b.chip].lnaOff)
	threshold := -23
	setThreshold := func() {
		r.update32(0x8a4, 0xffff, uint32(byte(threshold))|uint32(byte(threshold-7))<<8)
	}
	setThreshold()
	if r.err == nil {
		time.Sleep(30 * time.Millisecond)
	}
	for threshold < 10 && r.err == nil {
		r.write32(0x8fc, 0)
		for i := 0; r.read32(0xfa0)&8 != 0 && i < 3; i++ {
			time.Sleep(3 * time.Millisecond)
		}
		r.update32(0x8f8, 0x03c00000, 0)
		busy := 0
		for range 20 {
			r.write32(0x8fc, 0x209)
			if r.read32(0xfa0)&(1<<29) != 0 {
				busy++
			}
			r.update32(0x8f8, 0x03c00000, 0)
		}
		if busy <= 1 {
			break
		}
		threshold++
		setThreshold()
	}
	b.lna(r, chips[b.chip].lnaOn)
	r.update32(0x8a4, 0xffff, 0x7f7f)
	return threshold
}

func (b Board) initializeGain(r *registerIO) {
	r.update8(R92C_GPIO_MUXCFG, 0x20, 0)
	if b.chip == rtl8812 {
		r.update32(0xa00, 1<<15, 0)
		r.update32(0xa70, 1<<7, 0)
		r.update32(0xa74, 1<<8, 0)
		r.update32(0xa14, 1<<7, 0)
		r.update32(0xa20, 0x30, 0x10)
	}
	r.write8(0xa0a, 0x83)
	// Seed the noise histogram from the AGC program's initial gain.
	r.update32(0x994, 7, 0)
	r.update32(0x994, 1<<8, 0)
	r.update32(0x994, 1<<8, 1<<8)
	base := (int(r.read32(0xc50)&0x7f) - 14) * 2
	var nhm [11]byte
	for i := range nhm {
		nhm[i] = byte(base + 4*i)
	}
	r.write32(0x998, binary.LittleEndian.Uint32(nhm[:]))
	r.write32(0x99c, binary.LittleEndian.Uint32(nhm[4:]))
	r.update32(0x9a0, 0xff, uint32(nhm[8]))
	r.update32(0x994, 0xffff0000, uint32(binary.LittleEndian.Uint16(nhm[9:]))<<16)
	r.update32(0x990, 0xffff, 0xffff)
	// Repeat a noisy search if initial gain fell from 56 to 38 or lower.
	if b.measureNoise(r) >= -5 && r.err == nil {
		b.measureNoise(r)
	}
	r.update32(0x520, 1<<15, 0)
	r.update32(0x524, 1<<11, 1<<11)
	for _, v := range []uint32{0xfc00, 0xec00, 0x2c00, 0x2c00, 0x2c00} {
		r.update32(0x910, 0xfc00, v)
	}
}

func (b *Board) initializeMonitor(r *registerIO) {
	if b.chip == rtl8192fu {
		b.initialize92F(r)
		return
	}
	if b.chip == rtl8192eu {
		b.initialize92E(r)
		return
	}
	if b.chip == rtl8188ftv {
		b.initialize88F(r)
		return
	}
	if b.chip == rtl8192cu {
		b.initialize92C(r)
		return
	}
	if b.chip == rtl8188 {
		b.initialize8188(r)
		return
	}
	b.configureMAC(r)
	b.configurePHY(r)
	b.tune(r, 1, true)
	r.write32(R92C_CAMCMD, 0xc0000000) // invalidate stale encryption keys after warm takeover
	b.initializeGain(r)
	r.write8(0x70, 0)
	r.write8(0x3e, 0)
	r.write8(0xfe58, 0) // awake
	if b.chip == rtl8812 {
		r.update32(R92C_FWHW_TXQ_CTRL, 1<<12, 1<<12)
		r.write16(R92C_RXFLTMAP1, r.read16(R92C_RXFLTMAP1)|1<<8)
	}
	for i, v := range b.MAC {
		r.write8(R92C_MACID0+uint16(i), v)
	}
	if b.chip == rtl8812 {
		// Restore the RF/BB demodulator after the LNA and energy-detect search.
		b.tune(r, 1, false)
		r.update8(R92C_FWHW_TXQ_CTRL+2, 0x40, 0)
		r.write8(R92C_TBTT_PROHIBIT+1, 0x64)
		r.update8(R92C_TBTT_PROHIBIT+2, 0x0f, 0)
		r.write8(0x550, 0x19)
	}
	r.update8(R92C_MSR, 3, 0)
	r.write32(R92C_RCR, 0x9000382f) // PHY status, FCS, all good frame classes
	for _, reg := range []uint16{R92C_RXFLTMAP0, R92C_RXFLTMAP1, R92C_RXFLTMAP2} {
		r.write16(reg, 0xffff)
	}
}
