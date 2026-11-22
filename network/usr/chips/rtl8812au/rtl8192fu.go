package rtl8812au

import (
	_ "embed"
	"time"
)

//go:embed firmware/rtl8192fufw.bin
var nicImage92F []byte

type board92F struct {
	trim   [3]byte // physical eFuse gain trim for channels 1–3, 4–9 and 10–14
	newAGC bool
}

func (r *registerIO) powerOn92F() {
	r.write8(0xfe4c, 0x80)
	r.update8(R92C_APS_FSMCO+1, 0x98, 0)
	r.update32(0x48, 1<<16, 0)
	r.update8(0x20, 0, 1)
	r.update32(0x64, 1<<28, 0)
	r.delay(time.Millisecond)
	r.update8(R92C_SYS_ISO_CTRL, 0x20, 0)
	r.update8(R92C_APS_FSMCO+1, 0x1c, 0)
	r.poll(R92C_APS_FSMCO, 4, 1<<17, 1<<17, time.Second)
	r.update32(R92C_APS_FSMCO, 1<<16, 1<<16)
	r.poll(R92C_APS_FSMCO, 4, 3<<8, 0, time.Second)
	r.update32(R92C_AFE_MISC, 1<<18, 1<<18)
	r.update8(R92C_APS_FSMCO+1, 0x98, 0)
	r.update32(R92C_LDO_SWR_CTRL, 1<<31, 1<<31)
	r.update8(R92C_APS_FSMCO+1, 0, 1)
	r.poll(R92C_APS_FSMCO, 4, 1<<8, 0, time.Second)
	r.update8(R92C_AFE_MISC, 0, 0x40)
	r.update8(0x49, 0, 2)
	r.update8(0x62, 2, 0)
	r.update8(0x63, 2, 0)
	r.update8(0x58, 0, 1)
	r.update8(R92C_MULTI_FUNC_CTRL, 8, 0)
	r.update8(R92C_RSV_CTRL, 0, 0x80)
	r.update8(R92C_MULTI_FUNC_CTRL+1, 0, 0x40)
	for _, v := range []byte{0, 7} {
		r.write8(R92C_RF_CTRL, v)
		r.write8(0x7b, v)
	}
	r.update8(0x97, 0, 0x20)
	r.write8(0xdc, 0xcc)
	r.update8(R92C_AFE_XTAL_CTRL, 0x18, 0)
	r.write32(0x1050, 0xffffffff)
	r.write8(0x105b, 0xff)
	r.update8(R92C_RSV_CTRL, 0x80, 0)
}

func (r *registerIO) powerOff92F() {
	r.cleanup(func(c *registerIO) { c.write8(R92C_CR, 0) })
	r.cleanup(func(c *registerIO) {
		c.write8(R92C_TXPAUSE, 0xff)
		c.update8(0x4ec, 2, 0)
		c.poll(0x5f8, 4, 0xffffffff, 0, 100*time.Millisecond)
	})
	r.cleanup(func(c *registerIO) {
		c.write8(R92C_RF_CTRL, 0)
		c.write8(0x7b, 0)
		c.update8(R92C_SYS_FUNC_EN, 1, 0)
		c.delay(2 * time.Microsecond)
		c.update8(R92C_SYS_FUNC_EN, 2, 0)
		c.update8(0x553, 0, 0x20)
	})
	r.stopMCU()
	r.cleanup(func(c *registerIO) {
		c.update8(0x49, 2, 0)
		c.update32(R92C_APS_FSMCO, 1<<16, 1<<16)
		c.update8(R92C_APS_FSMCO+1, 0, 2)
		c.poll(R92C_APS_FSMCO+1, 1, 2, 0, 100*time.Millisecond)
	})
	r.cleanup(func(c *registerIO) {
		c.update8(R92C_SYS_ISO_CTRL, 0, 0x20)
		c.update8(0x20, 1, 0)
		c.write8(R92C_APS_FSMCO+3, 0x20)
		c.update8(R92C_APS_FSMCO+1, 0x18, 8)
		c.update32(0x48, 1<<16, 1<<16)
	})
}

func (r *registerIO) setupQueues92F() {
	if r.err != nil {
		return
	}
	count, _ := r.bulkLayout(6)
	if r.err != nil {
		return
	}
	// On 92F each traffic class uses a three-bit field in a 32-bit
	// register. High, normal and low queues each reserve eight pages.
	low, normal := uint32(0), uint32(0)
	background, video := uint32(3), uint32(3)
	if count >= 2 {
		normal, background = 8, 2
	}
	if count >= 3 {
		low, background, video = 8, 1, 2
	}
	r.write32(R92C_RQPN_NPQ, normal)
	r.write32(R92C_RQPN, 1<<31|(0xf6-8-normal-low)<<16|low<<8|8)
	priority := uint32(3<<19|3<<16|3<<4) | background<<13 | background<<10 | video<<7
	r.write32(R92C_TRXDMA_CTRL, r.read32(R92C_TRXDMA_CTRL)&7|priority)
	r.write16(R92C_TRXFF_BNDY+2, 0x3f3f)
}

func (b Board) updateRF92F(r *registerIO, path int, addr byte, mask, value uint32) {
	v := r.readRFSerial(path, addr)
	b.writeRFSerial(r, path, addr, v&^mask|value&mask)
}

func (b Board) trim92F(r *registerIO, ch int) {
	if r.err != nil || b.fu.trim[1] == 0xff {
		return
	}
	group := 1
	if ch < 4 {
		group = 0
	} else if ch > 9 {
		group = 2
	}
	trim := b.fu.trim[group]
	if trim == 0xff {
		trim = b.fu.trim[1]
	}
	for path := range 2 {
		if r.err != nil {
			return
		}
		b.updateRF92F(r, path, 0x55, 1<<5, 1<<5)
		b.updateRF92F(r, path, 0xf5, 1<<18, 1<<18)
		b.updateRF92F(r, path, 0xdf, 1<<7, 1<<7)
		b.updateRF92F(r, path, 0xef, 1<<7, 1<<7)
		v := uint32(trim>>(path*4)) & 15
		for i := range 2 {
			b.updateRF92F(r, path, 0x33, 0x70000, uint32(2*group+i)<<16)
			b.updateRF92F(r, path, 0x33, 0x3f, v)
		}
		r.cleanup(func(c *registerIO) { b.updateRF92F(c, path, 0xdf, 1<<7, 0) })
		r.cleanup(func(c *registerIO) { b.updateRF92F(c, path, 0xef, 1<<7, 0) })
	}
}

func (b Board) tune92F(r *registerIO, ch int) {
	mode := r.readRFSerial(0, 0x18)&^0x600ff | uint32(ch)
	for path := range 2 {
		b.writeRFSerial(r, path, 0x18, mode)
	}
	b.trim92F(r, ch)
	r.write8(0x483, 0)
	r.update32(0xce4, 3<<30, 0)
	r.update32(0x800, 0x3701, 0x2400)
	r.update32(0x900, 1, 0)
	r.update32(0xca4, 3<<26, 2<<26)
	r.update32(0x800, 1<<24, 1<<24)
	for path := range 2 {
		b.writeRFSerial(r, path, 0x18, mode|0xc00)
	}
	r.update32(0xe24, 3<<20, 2<<20)
	r.update32(0xc10, 3<<28, 2<<28)
	r.update32(0x948, 0x1ff, 0x1a3)
}

func (b *Board) initialize92F(r *registerIO) {
	for _, row := range mac92F {
		r.write8(uint16(row.reg), byte(row.value))
	}
	r.update8(R92C_SYS_FUNC_EN, 0, 3)
	r.write8(R92C_RF_CTRL, 7)
	r.write8(0x22, 15)
	r.write8(0x15, 0xe9)
	for _, row := range bb92F {
		r.write32(uint16(row.reg), row.value)
		r.delay(time.Microsecond)
	}
	for _, v := range agc92F {
		r.write32(0xc78, v)
		r.delay(time.Microsecond)
	}
	r.write32(0xc50, 0xe48024)
	r.write32(0xc50, 0xe48020)
	r.update32(R92C_AFE_PLL_CTRL, 63<<1, uint32(b.CrystalCap)<<1)
	r.update32(R92C_AFE_XTAL_CTRL, 63<<25, uint32(b.CrystalCap)<<25)
	b.configureRFSerial(r, 0, rfA92F[:])
	b.configureRFSerial(r, 1, rfB92F[:])
	r.write16(0x78, r.read16(0x78)|0x8010)
	r.write32(0x870, 0x07000760)
	for _, reg := range []uint16{R92C_TXPKTBUF_BCNQ_BDNY, R92C_TXPKTBUF_MGQ_BDNY, R92C_TXPKTBUF_WMAC_LBK_BF_HD, R92C_TRXFF_BNDY, R92C_TDECTRL + 1} {
		r.write8(reg, chips[rtl8192fu].pageBoundary)
	}
	r.write8(R92C_PBP, 0x22)
	r.update32(0x224, 1<<16, 1<<16)
	r.poll(0x224, 4, 1<<16, 0, time.Second)
	r.update32(R92C_TXDMA_OFFSET_CHK, 1<<9, 1<<9)
	r.write8(R92C_RX_DRVINFO_SZ, 4)
	_, size := r.bulkLayout(6)
	burst := byte(0x1e)
	if size == 64 {
		burst = 0x2e
	}
	r.update8(0x290, 0x3e, burst)
	r.write8(0x60c, 0x18)
	r.update8(R92C_TRXDMA_CTRL, R92C_TRXDMA_CTRL_RXDMA_AGG_EN, 0)
	r.update32(R92C_RXDMA_AGG_PG_TH, 0x8000ff0f, 0)
	r.update32(0x800, 3<<24, 3<<24)
	r.write32(R92C_CAMCMD, 0xc0000000)
	r.update8(R92C_LEDCFG0+2, 0, 0x80)
	r.update8(R92C_GPIO_MUXCFG, 0x20, 0)
	b.tune92F(r, 1)
	b.calibrate92F(r)
	b.writeRFSerial(r, 0, 0x42, 0x37cf8)
	b.fu.newAGC = r.read32(0xa9c)&(1<<17) != 0
	r.update32(0xd2c, 1<<11, 1<<11)
	r.write8(R92C_RF_CTRL, 7)
	r.update32(0xc04, 0xf, 3)
	for i, v := range b.MAC {
		r.write8(R92C_MACID0+uint16(i), v)
	}
	r.update8(R92C_MSR, 3, 0)
	r.write32(R92C_MAR, 0xffffffff)
	r.write32(R92C_MAR+4, 0xffffffff)
	r.write32(R92C_RCR, 0x9000382f)
	for _, reg := range []uint16{R92C_RXFLTMAP0, R92C_RXFLTMAP1, R92C_RXFLTMAP2} {
		r.write16(reg, 0xffff)
	}
}

func (b Board) signal92F(phy []byte) int8 {
	// Jaguar2 page zero is CCK. Pages one and two report both RF paths.
	if len(phy) < 3 {
		return 0
	}
	switch phy[0] {
	case 0:
		if b.fu.newAGC {
			return int8(int(phy[1]) - 110)
		}
		if len(phy) < 15 {
			return 0
		}
		lna := phy[13]>>5 | (phy[14]>>7)<<3
		base := 0
		switch lna {
		case 0:
			base = 14
		case 3:
			base = -10
		case 5:
			base = -28
		case 7:
			base = -44
		default:
			return 0
		}
		return int8(base - 2*int(phy[13]&31))
	case 1, 2:
		return int8(int(max(phy[1], phy[2])) - 110)
	default:
		return 0
	}
}
