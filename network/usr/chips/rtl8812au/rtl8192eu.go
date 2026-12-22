package rtl8812au

import (
	_ "embed"
	"errors"
	"time"

	"github.com/google/gousb"
)

//go:embed firmware/rtl8192eu_nic.bin
var nicImage92E []byte

type board92E struct {
	bonded1T bool // RTL8191EU still has two receive chains
	cckHigh  bool
}

func (r *registerIO) powerOn92E() {
	if r.read32(R92C_SYS_CFG)&(1<<24) != 0 {
		r.write8(R92C_LDO_SWR_CTRL, 0xc3)
	} else {
		r.update32(0x14, 0xf00000, 0x500000)
		r.write8(R92C_LDO_SWR_CTRL, 0x83)
	}
	r.update8(R92C_AFE_PLL_CTRL, 4, 0)
	r.update32(0x78, 0x380, 0)
	r.update8(R92C_AFE_PLL_CTRL, 0x40, 0)
	r.update32(0x78, 1<<21, 0)
	r.update8(R92C_APS_FSMCO+1, 0x9c, 0)
	r.poll(R92C_APS_FSMCO, 4, 1<<17, 1<<17, time.Second)
	r.update8(R92C_APS_FSMCO+2, 0, 1)
	r.update32(R92C_APS_FSMCO, 1<<8, 1<<8)
	r.poll(R92C_APS_FSMCO, 4, 1<<8, 0, time.Second)
}

func (r *registerIO) powerOff92E() {
	r.cleanup(func(c *registerIO) { c.write8(R92C_CR, 0) })
	r.cleanup(func(c *registerIO) {
		c.update32(0xe70, 3<<22, 0)
		c.write8(R92C_TXPAUSE, 0xff)
		c.poll(0x5f8, 4, 0xffffffff, 0, 100*time.Millisecond)
	})
	r.cleanup(func(c *registerIO) {
		c.update8(0x4ec, 2, 0)
		c.write8(R92C_RF_CTRL, 0)
		c.update8(R92C_SYS_FUNC_EN, 1, 0)
		c.delay(2 * time.Microsecond)
		c.update8(R92C_SYS_FUNC_EN, 2, 0)
		c.update8(0x553, 0, 0x20)
	})
	r.stopMCU()
	r.cleanup(func(c *registerIO) {
		c.update8(R92C_LEDCFG0+2, 0x80, 0)
		c.update8(R92C_APS_FSMCO+1, 0, 2)
		c.poll(R92C_APS_FSMCO+1, 1, 2, 0, 100*time.Millisecond)
	})
	r.cleanup(func(c *registerIO) { c.update8(R92C_APS_FSMCO+1, 0x18, 8) })
}

func (r *registerIO) resetMCU92EF() {
	if r.chip == rtl8192fu {
		r.update8(R92C_RSV_CTRL, 2, 0)
	}
	r.update8(R92C_RSV_CTRL+1, 1, 0)
	sys := r.read16(R92C_SYS_FUNC_EN)
	r.write16(R92C_SYS_FUNC_EN, sys&^R92C_SYS_FUNC_EN_CPUEN)
	if r.chip == rtl8192fu {
		r.update8(R92C_RSV_CTRL, 2, 0)
	}
	r.update8(R92C_RSV_CTRL+1, 0, 1)
	r.write16(R92C_SYS_FUNC_EN, sys|R92C_SYS_FUNC_EN_CPUEN)
}

// Each page ends with one partial USB write when needed. Close the window
// before polling the checksum. A failed transfer restarts at page zero.
func (r *registerIO) download92EF(fw microcode) {
	r.update8(R92C_SYS_FUNC_EN+1, 0, 4)
	if r.read8(R92C_MCUFWDL)&R92C_MCUFWDL_RAM_DL_SEL != 0 {
		r.write8(R92C_MCUFWDL, 0)
		r.resetMCU92EF()
	}
	if r.err != nil {
		return
	}
	block := 128
	if r.chip == rtl8192fu {
		block = 254
	}
	for attempt := 0; attempt < 6; attempt++ {
		trial := registerIO{ctx: r.ctx, usb: r.usb, chip: r.chip}
		trial.update8(R92C_MCUFWDL, 0, R92C_MCUFWDL_EN)
		trial.update8(R92C_MCUFWDL+2, 8, 0)
		trial.update8(R92C_MCUFWDL, 0, R92C_MCUFWDL_CHKSUM_RPT)
		trial.writeFirmwarePages(fw.body, block)
		trial.cleanup(func(c *registerIO) {
			c.write16(R92C_MCUFWDL, c.read16(R92C_MCUFWDL)&^(R92C_MCUFWDL_EN|R92C_MCUFWDL_CHKSUM_RPT))
		})
		r.err = trial.err
		if r.err == nil || r.ctx.Err() != nil {
			break
		}
	}
	r.poll(R92C_MCUFWDL, 4, R92C_MCUFWDL_CHKSUM_RPT, R92C_MCUFWDL_CHKSUM_RPT, 100*time.Millisecond)
	r.update32(R92C_MCUFWDL, R92C_MCUFWDL_WINTINI_RDY|R92C_MCUFWDL_RDY|R92C_MCUFWDL_CHKSUM_RPT, R92C_MCUFWDL_RDY)
	r.resetMCU92EF()
	r.poll(R92C_MCUFWDL, 4, R92C_MCUFWDL_WINTINI_RDY, R92C_MCUFWDL_WINTINI_RDY, 500*time.Millisecond)
	if r.chip == rtl8192fu {
		r.write8(R92C_HMETFR, 0x0f)
	}
}

func (r *registerIO) setupQueues92E() {
	queues := r.dmaQueues()
	if r.err != nil {
		return
	}
	if len(queues) == 0 && r.usb.Intf != nil {
		count := 0
		for addr, ep := range r.usb.Intf.Setting.Endpoints {
			if addr&0x80 == 0 && ep.TransferType == gousb.TransferTypeBulk {
				count++
			}
		}
		for i := range min(count, 3) {
			queues = append(queues, uint16(3-i))
		}
	}
	if len(queues) == 0 {
		r.err = errors.New("RTL8192EU: missing USB DMA endpoints")
		return
	}
	var low, high uint32
	for _, q := range queues {
		switch q {
		case 1:
			low = 12
		case 3:
			high = 8
		}
	}
	r.write32(R92C_RQPN_NPQ, 0)
	r.write32(R92C_RQPN, 1<<31|(0xf2-low-high)<<16|low<<8|high)
	r.write16(R92C_TRXDMA_CTRL, r.read16(R92C_TRXDMA_CTRL)&7|queuePriority(queues))
	r.write16(R92C_TRXFF_BNDY+2, 0x3cff)
}

func (b Board) writeRFSerial(r *registerIO, path int, reg byte, v uint32) {
	if r.err != nil {
		return
	}
	if b.chip == rtl8192eu && !b.eu.bonded1T {
		r.update32(0x818, 1<<17, 0)
		if r.err != nil {
			return
		}
	}
	r.write32(0x840+uint16(4*path), uint32(reg)<<20|v&0xfffff)
	if b.chip == rtl8192eu && !b.eu.bonded1T {
		r.cleanup(func(c *registerIO) { c.update32(0x818, 1<<17, 1<<17) })
	}
}

func (b Board) configureRFSerial(r *registerIO, path int, program []tableRow) {
	mask := uint32(0x10) << (16 * path)
	env := r.read32(0x870)
	if r.err != nil {
		return
	}
	defer r.cleanup(func(c *registerIO) { c.update32(0x870, mask, env) })
	pins := uint16(0x860 + 4*path)
	r.update32(pins, 1<<20, 1<<20)
	r.delay(time.Microsecond)
	r.update32(pins, 0x10, 0x10)
	hssi := uint16(0x824 + 8*path)
	for _, field := range []uint32{1 << 10, 1 << 11} {
		r.delay(time.Microsecond)
		r.update32(hssi, field, 0)
	}
	r.delay(time.Microsecond)
	for _, row := range program {
		if r.err != nil {
			return
		}
		if row.reg == 0xfe {
			r.delay(50 * time.Millisecond)
			continue
		}
		b.writeRFSerial(r, path, byte(row.reg), row.value)
		r.delay(time.Microsecond)
	}
}

func (b Board) tune92E(r *registerIO, ch int) {
	r.update32(0x800, 1, 0)
	r.update32(0x900, 1, 0)
	r.update32(0xce4, 3<<30, 0)
	for path := range 2 {
		mode := r.readRFSerial(path, 0x18)
		b.writeRFSerial(r, path, 0x18, mode&^0x3ff|uint32(ch))
	}
	r.write16(R92C_WMAC_TRXPTCL_CTL, r.read16(R92C_WMAC_TRXPTCL_CTL)&^0x180)
	r.write8(0x483, 0)
	r.write8(0x515, 0x0a)
	r.write8(0x517, 0x0a)
	r.write16(0x63c, 0x0808)
	r.write16(0x63e, 0x0a0a)
	for path := range 2 {
		b.writeRFSerial(r, path, 0x18, r.readRFSerial(path, 0x18)|0xc00)
	}
}

func (b *Board) initialize92E(r *registerIO) {
	for _, row := range mac92E {
		r.write8(uint16(row.reg), byte(row.value))
	}
	r.write16(R92C_SYS_FUNC_EN, r.read16(R92C_SYS_FUNC_EN)|0x2003)
	r.write8(R92C_RF_CTRL, 7)
	r.write16(R92C_SYS_FUNC_EN, r.read16(R92C_SYS_FUNC_EN)|0x2017)
	r.write8(R92C_RF_CTRL, 7)
	for _, row := range bb92E {
		r.write32(uint16(row.reg), row.value)
		r.delay(time.Microsecond)
	}
	for _, v := range agc92E {
		r.write32(0xc78, v)
		r.delay(time.Microsecond)
	}
	r.write32(0xc50, 0x40022)
	r.write32(0xc50, 0x40020)
	if b.eu.bonded1T {
		r.update32(0x804, 3, 2)
		r.update32(0x90c, 0x300033, 0x200022)
		r.update32(0xa04, 0xff000000, 0x44000000)
		r.update32(0xc04, 0xff, 0x23)
		r.update32(0xc70, 0x30, 0x10)
		for _, reg := range []uint16{0xe74, 0xe78, 0xe7c, 0xe80, 0xe88} {
			r.update32(reg, 3<<26, 2<<26)
		}
	}
	cap := uint32(b.CrystalCap)
	r.update32(0x2c, 0xfff000, (cap|cap<<6)<<12)
	if !b.eu.bonded1T {
		r.write32(R92C_AFE_XTAL_CTRL, 0xf81fb)
	}
	b.configureRFSerial(r, 0, rfA92E[:])
	b.configureRFSerial(r, 1, rfB92E[:])
	r.write32(0x870, 0x07000760)
	if b.eu.bonded1T {
		r.write32(0x804, 3)
		r.write32(0x860, 0x66f60210)
		r.write8(R92C_PBP, 0)
	}
	for _, reg := range []uint16{R92C_TXPKTBUF_BCNQ_BDNY, R92C_TXPKTBUF_MGQ_BDNY, R92C_TXPKTBUF_WMAC_LBK_BF_HD, R92C_TRXFF_BNDY, R92C_TDECTRL + 1} {
		r.write8(reg, chips[rtl8192eu].pageBoundary)
	}
	r.update32(0x224, 1<<16, 1<<16)
	r.poll(0x224, 4, 1<<16, 0, time.Second)
	r.update32(R92C_TXDMA_OFFSET_CHK, 1<<9, 1<<9)
	r.write8(R92C_RX_DRVINFO_SZ, 4)
	r.update8(R92C_TRXDMA_CTRL, R92C_TRXDMA_CTRL_RXDMA_AGG_EN, 0)
	if b.eu.bonded1T {
		r.write32(0x124, 0xffffffff)
		r.write32(0x120, 0xffffffff)
	} else {
		r.write32(0xb0, 0)
		r.write32(0xb8, 0)
	}
	r.write32(R92C_MAR, 0xffffffff)
	r.write32(R92C_MAR+4, 0xffffffff)
	r.update32(0x800, 3<<24, 3<<24)
	r.write32(R92C_CAMCMD, 0xc0000000)
	b.tune92E(r, 1)
	b.calibrate92E(r)
	b.writeRFSerial(r, 0, 0x42, 0x37cf8) // enable the RF thermal meter
	if !b.eu.bonded1T {
		r.write8(0xfe58, 0)
		r.write8(0x14, 0x75)
		r.update32(R92C_AFE_MISC, 0xff000, 0x7e000) // LDPC receive hang workaround
		b.eu.cckHigh = r.read32(0x824)&(1<<9) != 0
		mode := uint32(0)
		if b.eu.cckHigh {
			mode = 1
		}
		r.update32(0x82c, 1<<9, mode<<9)
		r.update32(0xa80, 1<<7, mode<<7)
	}
	r.update32(0xe70, 3<<22, 3<<22)
	r.update8(R92C_GPIO_MUXCFG, 0, 0x20)
	r.write8(0x76e, 4)
	r.update32(0x38, 1<<11, 1<<11)
	r.update32(0x944, 3, 3)
	r.write8(0x930, 0x77)
	r.update32(R92C_LEDCFG0, 3<<23, 1<<23)
	r.update8(0x64, 1, 0)
	for i, v := range b.MAC {
		r.write8(R92C_MACID0+uint16(i), v)
	}
	r.update8(R92C_MSR, 3, 0)
	r.write32(R92C_RCR, 0x9000382f)
	for _, reg := range []uint16{R92C_RXFLTMAP0, R92C_RXFLTMAP1, R92C_RXFLTMAP2} {
		r.write16(reg, 0xffff)
	}
}
