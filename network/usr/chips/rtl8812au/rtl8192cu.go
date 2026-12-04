package rtl8812au

import (
	_ "embed"
	"errors"
	"time"
)

//go:embed firmware/rtl8192cufw_A.bin
var fw92cA []byte

//go:embed firmware/rtl8192cufw_B.bin
var fw92cB []byte

//go:embed firmware/rtl8192cufw_TMSC.bin
var fw92cTSMC []byte

const (
	rtl8188cuBoard = iota
	rtl8188ruBoard
	rtl8188ceBoard
	rtl8192cuBoard
	rtl8192ceBoard
)

type board92C struct {
	boardType, paBias byte
	bonded1T, cckHigh bool
	channelRF         [2]uint32
}

func (b Board) chains92C() int {
	if b.SysConfig&R92C_SYS_CFG_TYPE_92C != 0 {
		return 2
	}
	return 1
}

func (b Board) variant92C() int {
	if b.chains92C() == 2 {
		if b.cu.boardType == 2 {
			return rtl8192ceBoard
		}
		return rtl8192cuBoard
	}
	switch b.cu.boardType {
	case 1:
		return rtl8188ruBoard // external PA
	case 2:
		return rtl8188ceBoard // minicard
	default:
		return rtl8188cuBoard
	}
}

func (b Board) firmware92C() (string, []byte) {
	if b.SysConfig&R92C_SYS_CFG_VENDOR_UMC != 0 {
		if b.Cut != 0 {
			return "rtl8192cufw_B.bin", fw92cB
		}
		if b.chains92C() == 1 || b.cu.bonded1T {
			return "rtl8192cufw_A.bin", fw92cA
		}
	}
	return "rtl8192cufw_TMSC.bin", fw92cTSMC
}

func (r *registerIO) powerOn92C() {
	r.poll(R92C_APS_FSMCO, 1, 2, 2, time.Second)
	r.write8(R92C_RSV_CTRL, 0)
	r.write8(R92C_SPS0_CTRL, 0x2b)
	time.Sleep(100 * time.Microsecond)
	if ldo := r.read8(R92C_LDOV12D_CTRL); ldo&1 == 0 && r.err == nil {
		r.write8(R92C_LDOV12D_CTRL, ldo|1)
		time.Sleep(100 * time.Microsecond)
		r.update8(R92C_SYS_ISO_CTRL, R92C_SYS_ISO_CTRL_MD2PP, 0)
	}
	r.update8(R92C_APS_FSMCO+1, 0, 1)
	r.poll(R92C_APS_FSMCO+1, 1, 1, 0, time.Second)
	r.write16(R92C_APS_FSMCO, 0x0812)
	r.update8(R92C_SYS_ISO_CTRL+1, R92C_SYS_ISO_CTRL_DIOR>>8, 0)
	r.update8(R92C_APSD_CTRL, 0x40, 0)
	r.poll(R92C_APSD_CTRL, 1, 0x80, 0, 100*time.Millisecond)
	r.write8(0xfe10, 0x19)
}

// Ask the RAM firmware to halt itself. Older firmware occasionally needs
// the CPU enable bit cleared by the host after the mailbox deadline.
func (r *registerIO) reset92C() {
	r.write8(R92C_HMETFR+3, 0x20)
	end := time.Now().Add(10 * time.Millisecond)
	for r.err == nil && r.read8(R92C_SYS_FUNC_EN+1)&4 != 0 {
		if time.Now().After(end) {
			r.update8(R92C_SYS_FUNC_EN+1, 4, 0)
			return
		}
		time.Sleep(50 * time.Microsecond)
	}
}

func (r *registerIO) powerOff92C() {
	r.write16(R92C_CR, 0)
	r.write8(R92C_TXPAUSE, 0xff)
	r.write32(0x120, 0)
	r.write32(0x128, 0)
	r.rf92C(0, 0, 0)
	r.write8(R92C_APSD_CTRL, 0x40)
	r.write8(R92C_SYS_FUNC_EN, 0x16)
	r.write8(R92C_SYS_FUNC_EN, 0x14)
	if r.read8(R92C_MCUFWDL)&R92C_MCUFWDL_RDY != 0 {
		r.write8(R92C_MCUFWDL, 0)
		r.reset92C()
	}
	// Return control to the ROM and let the power state machine suspend the
	// RF and analog blocks. Keep USB and the loader available for reopening.
	r.cleanup(func(c *registerIO) { c.write8(R92C_SYS_FUNC_EN+1, 0x54) })
	r.cleanup(func(c *registerIO) { c.write8(R92C_MCUFWDL, 0) })
	r.cleanup(func(c *registerIO) { c.write8(R92C_SPS0_CTRL, 0x23) })
	r.cleanup(func(c *registerIO) { c.write16(R92C_APS_FSMCO, 0x4802) })
	r.cleanup(func(c *registerIO) { c.write8(R92C_RSV_CTRL, 0x0e) })
}

// The USB serial interface engine reports one endpoint nibble per DMA queue.
func (r *registerIO) dmaQueues() []uint16 {
	sie := r.read16(0xfe66)
	var queues []uint16
	for i := range 3 {
		if (sie>>(4*i))&15 != 0 {
			queues = append(queues, uint16(3-i))
		}
	}
	return queues
}

func (r *registerIO) setupQueues92C() {
	queues := r.dmaQueues()
	if r.err != nil {
		return
	}
	if len(queues) == 0 {
		r.err = errors.New("RTL8192CU: USB SIE has no configured DMA queues")
		return
	}
	var pages [4]byte
	const public = 0xe7
	const reserved = 0xf8 - public
	for _, q := range queues {
		pages[q] = byte(reserved / len(queues))
	}
	pages[queues[0]] += byte(reserved % len(queues))
	r.write8(R92C_RQPN_NPQ, pages[2])
	r.write32(R92C_RQPN, 1<<31|public<<16|uint32(pages[1])<<8|uint32(pages[3]))
	r.write16(R92C_TRXDMA_CTRL, r.read16(R92C_TRXDMA_CTRL)&3|queuePriority(queues))
	for _, reg := range []uint16{R92C_TXPKTBUF_BCNQ_BDNY, R92C_TXPKTBUF_MGQ_BDNY, R92C_TXPKTBUF_WMAC_LBK_BF_HD, R92C_TRXFF_BNDY, R92C_TDECTRL + 1} {
		r.write8(reg, chips[rtl8192cu].pageBoundary)
	}
	r.write16(R92C_TRXFF_BNDY+2, 0x27ff)
	r.write8(R92C_PBP, 0x11)
	r.update8(0xfe55, 8, 0) // one frame per bulk IN
	r.write8(R92C_RX_DRVINFO_SZ, 4)
	r.write32(0x124, 0xffffffff) // clear pending interrupts before enabling the mask
	r.write32(0x120, 0xffffffff)
}

func queuePriority(queues []uint16) uint16 {
	high, low := queues[0], queues[len(queues)-1]
	video := high
	if len(queues) == 3 {
		video = queues[1]
	}
	return high<<14 | high<<12 | low<<10 | low<<8 | video<<6 | high<<4
}

func (r *registerIO) rf92C(path int, addr byte, v uint32) {
	r.write32(0x840+uint16(4*path), uint32(addr&63)<<20|v&0xfffff)
}

func (r *registerIO) readRF92C(path int, addr byte) uint32 {
	return r.readRFSerial(path, addr&63)
}

func (r *registerIO) readRFSerial(path int, addr byte) uint32 {
	a := r.read32(0x824)
	reg := uint16(0x824 + 8*path)
	latch := a
	if path != 0 {
		latch = r.read32(reg)
	}
	r.write32(0x824, a&^uint32(1<<31))
	time.Sleep(10 * time.Microsecond)
	r.write32(reg, latch&^(0xff<<23)|uint32(addr)<<23|1<<31)
	time.Sleep(100 * time.Microsecond)
	r.write32(0x824, a|1<<31)
	time.Sleep(10 * time.Microsecond)
	src := uint16(0x8a0 + 4*path)
	if r.read32(reg-4)&(1<<8) != 0 {
		src = uint16(0x8b8 + 4*path)
	}
	return r.read32(src) & 0xfffff
}

func (r *registerIO) configurePath92C(path int, program []tableRow) {
	mask := uint32(0x10) << (16 * path)
	env := r.read32(0x870)
	if r.err != nil {
		return
	}
	defer r.cleanup(func(c *registerIO) { c.update32(0x870, mask, env) })
	pins := uint16(0x860 + 4*path)
	r.update32(pins, 1<<20, 1<<20)
	r.update32(pins, 0x10, 0x10)
	r.update32(uint16(0x824+8*path), 0xc00, 0)
	for _, row := range program {
		if r.err != nil {
			return
		}
		if row.reg > 0xf8 {
			select {
			case <-time.After(time.Duration(row.value) * time.Microsecond):
			case <-r.ctx.Done():
				r.err = r.ctx.Err()
			}
		} else {
			r.rf92C(path, byte(row.reg), row.value)
		}
	}
}

func (b *Board) initialize92C(r *registerIO) {
	program := programs92C[b.variant92C()]
	for _, row := range mac92C {
		r.write8(uint16(row.reg), byte(row.value))
	}
	r.write16(R92C_SYS_FUNC_EN, r.read16(R92C_SYS_FUNC_EN)|0x2003)
	r.write16(R92C_AFE_PLL_CTRL, 0xdb83)
	r.write8(R92C_RF_CTRL, 7)
	r.write8(R92C_SYS_FUNC_EN, 0x17)
	r.write8(R92C_LDOHCI12_CTRL, 15)
	r.write8(0x15, 0xe9)
	r.write8(R92C_AFE_XTAL_CTRL+1, 0x80)
	for _, row := range program.bb {
		r.write32(uint16(row.reg), row.value)
	}
	if b.cu.bonded1T {
		r.update32(0x804, 3, 2)
		r.update32(0x90c, 0x300033, 0x200022)
		r.update32(0xa04, 0xff000000, 0x45000000)
		r.update32(0xc04, 0xff, 0x23)
		r.update32(0xc70, 0x30, 0x10)
		for _, reg := range []uint16{0xe74, 0xe78, 0xe7c, 0xe80, 0xe88} {
			r.update32(reg, 0xc000000, 0x8000000)
		}
	}
	for _, row := range program.agc {
		r.write32(uint16(row.reg), row.value)
	}
	b.cu.cckHigh = r.read32(0x824)&R92C_HSSI_PARAM2_CCK_HIPWR != 0
	for path := range b.chains92C() {
		radio := program.radio
		if path == 1 {
			radio = radioB92C
		}
		r.configurePath92C(path, radio)
		b.cu.channelRF[path] = r.readRF92C(path, 0x18) &^ R92C_RF_CHNLBW_LCSTART
	}
	if b.SysConfig&R92C_SYS_CFG_VENDOR_UMC != 0 && b.Cut == 0 && b.chains92C() == 1 {
		r.rf92C(0, 0x1a, 0x30255)
		r.rf92C(0, 0x1b, 0x50a00)
	}
	r.update32(0x800, 3<<24, 3<<24)
	r.write32(R92C_CAMCMD, 0xc0000000)
	for i, v := range b.MAC {
		r.write8(R92C_MACID0+uint16(i), v)
	}
	// Select the main receive antenna before measuring the RF paths.
	if b.chains92C() == 2 && !b.cu.bonded1T {
		r.update32(0x864, 0x60, 0x20)
	} else {
		r.update32(0x860, 0x300, 0x200)
	}
	b.calibrate92C(r)
	for path := range b.chains92C() {
		if b.cu.paBias&(1<<path) == 0 {
			for _, v := range []uint32{0x0f406, 0x4f406, 0x8f406, 0xcf406} {
				r.rf92C(path, R92C_RF_IPA, v)
			}
		}
		r.update32(uint16(0xc50+path*8), 0x7f, 0x20)
	}
	if b.cu.paBias&0x10 == 0 {
		r.update8(0x16, 0xf0, 0x90)
	}
	b.tune92C(r, 1)
	r.update8(R92C_MSR, 3, 0)
	r.write32(R92C_MAR, 0xffffffff)
	r.write32(R92C_MAR+4, 0xffffffff)
	r.write32(R92C_RCR, 0x9000382f)
	r.write16(R92C_RXFLTMAP0, 0xffff)
	r.write16(R92C_RXFLTMAP1, 0)
	r.write16(R92C_RXFLTMAP2, 0xffff)
}

func (b Board) tune92C(r *registerIO, ch int) {
	for path := range b.chains92C() {
		r.rf92C(path, 0x18, b.cu.channelRF[path]&^0x3ff|uint32(ch))
	}
	r.update8(0x603, 0, 4)
	r.update32(0x800, 1, 0)
	r.update32(0x900, 1, 0)
	r.update32(R92C_FPGA0_ANAPARAM2, R92C_FPGA0_ANAPARAM2_CBW20, R92C_FPGA0_ANAPARAM2_CBW20)
	r.rf92C(0, 0x18, b.cu.channelRF[0]&^0xfff|uint32(ch)|R92C_RF_CHNLBW_BW20)
}
