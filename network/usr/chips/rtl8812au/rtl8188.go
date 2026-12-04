package rtl8812au

import (
	"encoding/binary"
	"fmt"
	"time"
)

func (r *registerIO) powerOn8188() {
	r.poll(R92C_APS_FSMCO+2, 1, 2, 2, time.Second)
	if r.err != nil {
		return
	}
	r.powered = true
	r.update8(R92C_SYS_FUNC_EN, 3, 0)
	r.update8(0x26, 0, 0x80)
	r.update8(R92C_APS_FSMCO+1, 0x80, 0)
	r.update8(R92C_APS_FSMCO+1, 0x18, 0)
	r.update8(R92C_APS_FSMCO+1, 0, 1)
	r.poll(R92C_APS_FSMCO+1, 1, 1, 0, time.Second)
	r.update8(R92C_LPLDO_CTRL, 0x10, 0)
}

const (
	iolMailbox   = 0x88
	iolReadMap   = 2
	iolPatch     = 4
	fuseSize8188 = 256
)

// The upper nibble echoes commands rejected by the MCU. A USB error and a
// mailbox rejection must stay distinguishable for the direct eFuse fallback.
func (r *registerIO) iolCommand(cmd byte) bool {
	r.update8(iolMailbox, 0, cmd)
	r.poll(iolMailbox, 1, uint32(cmd), 0, time.Second)
	status := r.read8(iolMailbox)
	return r.err == nil && status&(cmd|cmd<<4) == 0
}

func (r *registerIO) readROMMap8188() ([]byte, bool) {
	r.update8(R92C_SYS_CFG, 0, 0x80)
	defer r.cleanup(func(c *registerIO) { c.update8(R92C_SYS_CFG, 0x80, 0) })
	r.resetMCU()
	r.write8(R92C_TDECTRL+1, 0)
	r.write8(0x106, 0x69)
	defer r.cleanup(func(c *registerIO) { c.write8(0x106, 0) })
	if !r.iolCommand(iolReadMap) {
		return nil, false
	}

	// Each debug-port address selects eight bytes. The first little-endian
	// word counts itself. Only the first 256 physical bytes can hold eFuse records.
	var raw []byte
	for page := 0; r.err == nil; page++ {
		r.write16(0x140, uint16(page))
		r.write8(0x143, 0)
		r.waitRegister(0x143, 1, 200*time.Millisecond, func(v uint32) bool { return v != 0 })
		block := binary.LittleEndian.AppendUint32(nil, r.read32(0x144))
		block = binary.LittleEndian.AppendUint32(block, r.read32(0x148))
		if r.err != nil {
			break
		}
		if page == 0 {
			n := int(binary.LittleEndian.Uint16(block)) - 2
			if n < 1 || n > R12A_EFUSE_MAP_LEN {
				r.err = fmt.Errorf("RTL8188EUS: invalid ROM eFuse length %d", n)
				break
			}
			raw = make([]byte, 0, min(n, fuseSize8188))
			block = block[2:]
		}
		raw = append(raw, block[:min(len(block), cap(raw)-len(raw))]...)
		if len(raw) == cap(raw) {
			return raw, true
		}
	}
	return nil, false
}

func (r *registerIO) efuse8188() []byte {
	raw, ok := r.readROMMap8188()
	if r.err != nil {
		return nil
	}
	if !ok {
		return r.logicalMap(fuseSize8188, r.efuseByte)
	}
	return r.logicalMap(len(raw), func(i int) byte { return raw[i] })
}

func (r *registerIO) countAlarms8188() (total, cck int) {
	r.update32(0xc00, 1<<31, 1<<31)
	r.update32(0xd00, 1<<31, 1<<31)
	r.update32(0xa2c, 0x5000, 0x5000)
	sync := r.read32(0xcf0)
	rate := r.read32(0xda4)
	sum := (sync & 0xffff) + (sync >> 16) + (rate & 0xffff) + (rate >> 16)
	sum += (r.read32(0xda0) >> 16) + (r.read32(0xda8) & 0xffff)
	cck = int(r.read8(0xa5c)) | int(r.read8(0xa5b))<<8
	r.update32(0xc0c, 1<<31, 1<<31)
	r.update32(0xc0c, 1<<31, 0)
	r.update32(0xd00, 1<<27, 1<<27)
	r.update32(0xd00, 1<<27|1<<31, 0)
	r.update32(0xc00, 1<<31, 0)
	r.update32(0xa2c, 0xf000, 0)
	r.update32(0xa2c, 0xf000, 0xa000)
	return int(sum) + cck, cck
}

func (r *registerIO) setupQueues8188() {
	r.write8(R92C_RQPN_NPQ, 0)
	r.write32(R92C_RQPN, 0x80a70000)
	r.write16(R92C_TRXDMA_CTRL, r.read16(R92C_TRXDMA_CTRL)&7|0xfaf0)
	r.write16(R92C_TRXFF_BNDY+2, 0x25ff)
	r.write8(R92C_PBP, 0x11)
}

func (r *registerIO) initLLT8188() {
	boundary := chips[rtl8188].pageBoundary
	for _, addr := range []uint16{R92C_TXPKTBUF_BCNQ_BDNY, R92C_TXPKTBUF_MGQ_BDNY, R92C_TXPKTBUF_WMAC_LBK_BF_HD, R92C_TRXFF_BNDY, R92C_TDECTRL + 1} {
		r.write8(addr, boundary)
	}
	r.initPages(175)
}

func (r *registerIO) patch8188() {
	if r.err != nil {
		return
	}
	r.update8(R92C_SYS_CFG, 0, 0x80)
	defer r.cleanup(func(c *registerIO) { c.update8(R92C_SYS_CFG, 0x80, 0) })
	for _, cmd := range []byte{iolReadMap, iolPatch} {
		if !r.iolCommand(cmd) {
			if r.err == nil {
				r.err = fmt.Errorf("RTL8188EUS: firmware rejected eFuse command %#x", cmd)
			}
			return
		}
	}
}

func (r *registerIO) rf8188(addr byte, value uint32) {
	r.write32(0x840, uint32(addr)<<20|value&0xfffff)
}

func (r *registerIO) readRF8188(addr byte) uint32 {
	latch := r.read32(0x824)
	if r.chip == rtl8188ftv {
		latch = latch&^(0xff<<23) | uint32(addr)<<23
	}
	r.write32(0x824, latch&^(1<<31))
	r.write32(0x824, latch&^(0xff<<23)|uint32(addr)<<23|1<<31)
	if r.chip == rtl8188ftv {
		r.delay(120 * time.Microsecond)
	} else {
		time.Sleep(20 * time.Microsecond)
	}
	if r.read32(0x820)&(1<<8) != 0 {
		return r.read32(0x8b8) & 0xfffff
	}
	return r.read32(0x8a0) & 0xfffff
}

func (b Board) tune8188(r *registerIO, ch int) {
	v := r.readRF8188(0x18)&^0x3ff | uint32(ch)
	r.rf8188(0x18, v)
	r.update8(0x603, 0, 4)
	r.update32(0x800, 1, 0)
	r.update32(0x900, 1, 0)
	r.rf8188(0x18, v|0xc00)
	if b.Cut >= 8 {
		if ch >= 13 {
			r.update32(0xd3c, 7<<6, 2<<6)
			r.update32(0xc40, 0x1f000200, 0x1f000200)
		} else {
			r.update32(0xc40, 1<<9, 0)
		}
	}
}

func (b Board) initialize8188(r *registerIO) {
	for _, row := range mac8188 {
		r.write8(uint16(row.reg), byte(row.value))
	}
	r.write16(R92C_SYS_FUNC_EN, r.read16(R92C_SYS_FUNC_EN)|0x2003)
	r.write8(R92C_RF_CTRL, 7)
	r.write8(R92C_SYS_FUNC_EN, 0x17)
	for _, row := range bb8188 {
		r.write32(uint16(row.reg), row.value)
	}
	for _, v := range agc8188 {
		r.write32(0xc78, v)
	}
	r.write32(0xc50, 0x69553422)
	r.write32(0xc50, 0x69553420)
	cap := uint32(b.CrystalCap)
	r.update32(0x24, 0xfff<<11, (cap|cap<<6)<<11)
	r.configureRF8188()
	r.patch8188()
	r.initLLT8188()
	r.write8(R92C_RX_DRVINFO_SZ, 4)
	r.write32(R92C_MAR, 0xffffffff)
	r.write32(R92C_MAR+4, 0xffffffff)
	r.update8(R92C_TRXDMA_CTRL, R92C_TRXDMA_CTRL_RXDMA_AGG_EN, 0)
	r.update8(0xfe55, 0, 0x18) // USB aggregation and interrupt reports on the bulk pipe
	r.write8(0xfe5d, 0x10)
	r.write8(0xfe5c, 6)
	r.update32(0x800, 3<<24, 3<<24) // enable CCK and OFDM demodulators
	r.write32(R92C_CAMCMD, 0xc0000000)
	for i, v := range b.MAC {
		r.write8(R92C_MACID0+uint16(i), v)
	}
	r.write16(R92C_RXFLTMAP1, r.read16(R92C_RXFLTMAP1)|1<<8)
	r.calibrateLC8188()
	b.tune(r, 1, true)
	r.update8(R92C_MSR, 3, 0)
	r.write32(R92C_RCR, 0x9000382f)
	r.write16(R92C_RXFLTMAP2, 0xffff)
}

// Start oscillator calibration with the data MAC gated off and the RF on.
func (r *registerIO) calibrateLC8188() {
	v := r.readRF8188(0x18)
	r.rf8188(0x18, v|1<<15)
	if r.err == nil {
		select {
		case <-time.After(100 * time.Millisecond):
		case <-r.ctx.Done():
			r.err = r.ctx.Err()
		}
	}
}

func (r *registerIO) configureRF8188() {
	env := r.read32(0x870)
	if r.err != nil {
		return
	}
	defer r.cleanup(func(c *registerIO) { c.update32(0x870, 0x10, env) })
	r.update32(0x860, 0x100010, 0x100010)
	r.update32(0x824, 0xc00, 0)
	for _, row := range rf8188 {
		if r.err != nil {
			return
		}
		if row.reg == 0xfe {
			select {
			case <-time.After(50 * time.Millisecond):
			case <-r.ctx.Done():
				r.err = r.ctx.Err()
			}
			continue
		}
		r.rf8188(byte(row.reg), row.value)
	}
}
