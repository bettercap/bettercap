package rtl8812au

import (
	_ "embed"
	"fmt"
	"time"

	"github.com/google/gousb"
)

//go:embed firmware/rtl8188fufw.bin
var nicImage88F []byte

func (r *registerIO) powerOn88F() {
	r.update8(5, 0x18, 0)
	r.update8(0xc4, 0x10, 0)
	r.update8(5, 4, 0)
	r.poll(6, 1, 2, 2, time.Second)
	r.update8(5, 0x88, 0)
	r.update8(5, 0, 1)
	r.poll(5, 1, 1, 0, time.Second)
	r.write8(0x27, 0x35)
}

func (r *registerIO) powerOff88F() {
	r.cleanup(func(c *registerIO) { c.write8(R92C_CR, 0) })
	r.cleanup(func(c *registerIO) {
		c.update8(0x139, 0, 1)
		c.write8(R92C_TXPAUSE, 0xff)
		c.poll(0x5f8, 4, 0xffffff, 0, 100*time.Millisecond)
	})
	r.cleanup(func(c *registerIO) {
		c.update8(R92C_SYS_FUNC_EN, 1, 0)
		c.delay(2 * time.Microsecond)
		c.update8(R92C_SYS_FUNC_EN, 2, 0)
		c.write8(R92C_CR, 0x3f)
		c.update8(R92C_CR+1, 2, 0)
		c.update8(0x553, 0, 0x20)
	})
	r.stopMCU()
	r.cleanup(func(c *registerIO) {
		c.write8(R92C_RF_CTRL, 0)
		c.update8(0x4e, 0x80, 0)
		c.write8(0x27, 0x34)
		c.update8(5, 0, 2)
		c.poll(5, 1, 2, 0, 100*time.Millisecond)
	})
	r.cleanup(func(c *registerIO) {
		c.update8(5, 0x18, 8)
		c.update8(0xc4, 0, 0x10)
	})
}

func (r *registerIO) bulkLayout(maxOut int) (count, packetSize int) {
	if r.usb.Intf == nil {
		r.err = fmt.Errorf("%s: missing USB interface", r.chip)
		return
	}
	for addr, ep := range r.usb.Intf.Setting.Endpoints {
		if ep.TransferType != gousb.TransferTypeBulk {
			continue
		}
		if addr&0x80 != 0 {
			packetSize = ep.MaxPacketSize
		} else {
			count++
		}
	}
	if count < 1 || count > maxOut || (packetSize != 512 && packetSize != 64) {
		r.err = fmt.Errorf("%s: unexpected USB layout (%d bulk OUT, %d-byte bulk IN)", r.chip, count, packetSize)
	}
	return
}

func (r *registerIO) setupQueues88F() {
	count, packetSize := r.bulkLayout(3)
	if r.err != nil {
		return
	}
	normal, low := byte(0), byte(0)
	priority := uint16(0xfff0)
	if count >= 2 {
		normal, priority = 2, 0xfaf0
	}
	if count == 3 {
		low, priority = 2, 0xf5b0
	}
	r.write8(R92C_RQPN_NPQ, normal)
	r.write32(R92C_RQPN, 1<<31|uint32(247-12-normal-low)<<16|uint32(low)<<8|12)
	r.write16(R92C_TRXDMA_CTRL, r.read16(R92C_TRXDMA_CTRL)&7|priority)
	for _, reg := range []uint16{R92C_TXPKTBUF_BCNQ_BDNY, R92C_TXPKTBUF_MGQ_BDNY, R92C_TXPKTBUF_WMAC_LBK_BF_HD, R92C_TRXFF_BNDY, R92C_TDECTRL + 1} {
		r.write8(reg, chips[rtl8188ftv].pageBoundary)
	}
	r.write16(R92C_TRXFF_BNDY+2, 0x3f7f)
	r.write8(R92C_PBP, 0x22)
	r.write8(R92C_RX_DRVINFO_SZ, 4)
	burst := byte(0x1e)
	if packetSize == 64 {
		burst = 0x2e
	}
	r.update8(0x290, 0x3e, burst)
	r.update32(R92C_RXDMA_AGG_PG_TH, 0x8000ff0f, 0x2005)
	r.update8(R92C_TRXDMA_CTRL, 0, R92C_TRXDMA_CTRL_RXDMA_AGG_EN)
}

func (r *registerIO) configureRF88F() {
	saved := r.read32(0x870)
	if r.err != nil {
		return
	}
	defer r.cleanup(func(c *registerIO) { c.update32(0x870, 0x10, saved) })
	r.update32(0x860, 0x100010, 0x100010)
	r.update32(0x824, 0xc00, 0)
	for _, row := range rf88F {
		if r.err != nil {
			return
		}
		if row.reg == 0xffe {
			r.delay(50 * time.Millisecond)
			continue
		}
		reg := byte(row.reg)
		r.rf8188(reg, row.value)
		// These two synthesizer registers sometimes miss a write at startup.
		if reg == 0xb2 || reg == 0xb6 {
			mask := uint32(0xfffff)
			if reg == 0xb6 {
				mask = 0xfff00
			}
			for retry := 0; r.err == nil && r.readRF8188(reg)&mask != row.value&mask; retry++ {
				if retry == 6 {
					r.err = fmt.Errorf("RTL8188FTV: RF register %#x did not latch", reg)
					return
				}
				r.rf8188(reg, row.value)
				if reg == 0xb2 {
					r.rf8188(0x18, 0xfc07)
				}
			}
		}
	}
}

// The USB 88F samples noise on the S1 antenna before arming a channel-specific
// OFDM notch. Disable the old notch when switching away or when the floor is low.
func (r *registerIO) spur88F(ch int) {
	type spur struct {
		bin, mask uint32
		word      int
	}
	freq := [...]spur{
		5: {0xfccd, 0x06000000, 0}, 6: {0xfc4d, 0x600, 0}, 7: {0xffcd, 0x06000000, 3},
		8: {0xff4d, 0x380, 3}, 11: {0xfdcd, 0x04000000, 1}, 13: {0xfccd, 0x06000000, 0}, 14: {0xff9a, 0x180000, 3},
	}
	r.update32(0xc40, 0x1f000200, 0x1f000200)
	r.update32(0xd2c, 1<<28, 0)
	s := freq[ch]
	if s.bin == 0 {
		return
	}
	path := r.read32(0x948)
	if path&0x40 != 0 {
		if r.read32(0x864)&0x38 != 8 {
			return
		}
	} else if path&0x200 != 0 {
		return
	}
	gain := r.read32(0xc50) & 0xff
	cck := r.read32(0x800) & (1 << 24)
	wire := r.read32(0x88c)
	if r.err != nil {
		return
	}
	defer r.cleanup(func(c *registerIO) {
		c.write32(0x808, s.bin)
		c.write32(0x88c, wire)
		c.update32(0x800, 1<<24, cck)
		c.update32(0xc50, 0xff, gain)
	})
	r.update32(0x800, 1<<24, 0)
	r.update32(0xc50, 0xff, 0x30)
	r.write32(0x88c, 0xccf000c0)
	r.write32(0x808, s.bin)
	r.write32(0x808, s.bin|1<<22)
	r.delay(30 * time.Millisecond)
	if r.read32(0x8b4) < 0x16 {
		return
	}
	for i := range 4 {
		var mask uint32
		if i == s.word {
			mask = s.mask
		}
		r.write32(0xd40+uint16(4*i), mask)
	}
	r.update32(0xd2c, 1<<28, 1<<28)
}

func (b Board) tune88F(r *registerIO, ch int) {
	v := r.readRF8188(0x18)&^0x3ff | uint32(ch)
	r.rf8188(0x18, v)
	r.spur88F(ch)
	r.update32(0x800, 0x7701, 0x5700)
	r.update32(0x900, 1, 0)
	r.update32(0xce4, 0xf0000000, 0x10000000)
	r.update32(0xc10, 0x30000000, 0x10000000)
	r.update32(0x954, 0xf80000, 0x300000)
	r.rf8188(0x18, v|0xc00)
	r.rf8188(0x87, 0x65)
	r.rf8188(0x1c, 0)
	r.rf8188(0xdf, 0x140)
	r.rf8188(0x1b, 0x1c6c)
}

func (b Board) initialize88F(r *registerIO) {
	// Route the antenna switch to the Wi-Fi baseband before loading its tables.
	r.update32(0x64, 1<<20|1<<24, 0)
	r.update32(0x40, 0x18, 8)
	r.update32(0x4c, 0x01800000, 0x01000000)
	r.update32(0x944, 3, 3)
	r.update32(0x930, 0xff, 0x77)
	r.update32(0x38, 1<<11, 1<<11)
	for _, row := range mac88F {
		r.write8(uint16(row.reg), byte(row.value))
	}
	r.write16(R92C_SYS_FUNC_EN, r.read16(R92C_SYS_FUNC_EN)|0x2003)
	r.write8(R92C_RF_CTRL, 7)
	r.delay(10 * time.Microsecond)
	r.rf8188(1, 0x780)
	r.write8(R92C_SYS_FUNC_EN, 0x17)
	for _, row := range bb88F {
		r.write32(uint16(row.reg), row.value)
	}
	for _, value := range agc88F {
		r.write32(0xc78, value)
	}
	r.write32(0xc50, 0x69553422)
	r.write32(0xc50, 0x69553420)
	cap := uint32(b.CrystalCap)
	r.update32(0x24, 0x7ff800, (cap|cap<<6)<<11)
	r.configureRF88F()
	if r.err != nil {
		return
	}
	r.setupQueues88F()
	r.update32(0x800, 3<<24, 3<<24)
	r.write32(R92C_CAMCMD, 0xc0000000)
	for i, v := range b.MAC {
		r.write8(R92C_MACID0+uint16(i), v)
	}
	r.write32(R92C_MAR, 0xffffffff)
	r.write32(R92C_MAR+4, 0xffffffff)
	b.tune88F(r, 1)
	r.write16(0x896, 0xc350)
	r.write16(0x892, 0xffff)
	r.write32(0x898, 0xffffff50)
	r.write32(0x89c, 0xffffffff)
	r.update32(0xe28, 0xff, 0xff)
	r.update32(0x890, 0x700, 0x100)
	r.update32(0xc0c, 0x80, 0x80)
	r.update32(0x520, 1<<15, 0)
	r.update32(0x524, 1<<11, 1<<11)
	r.write32(0x908, 0x208)
	r.update32(0xe24, 3<<20, 1<<20)
	r.calibrate88F()
	r.update8(R92C_MSR, 3, 0)
	r.write32(R92C_RCR, 0x9000382f)
	for _, reg := range []uint16{R92C_RXFLTMAP0, R92C_RXFLTMAP1, R92C_RXFLTMAP2} {
		r.write16(reg, 0xffff)
	}
}
