package rtl8812au

import (
	"context"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

//go:embed firmware/rtl8812au_fw.bin
var nicImage []byte

//go:embed firmware/rtl8821au_fw.bin
var nicImage8821 []byte

//go:embed firmware/rtl8188eufw.bin
var nicImage8188 []byte

const firmwareName = "rtl8812au_fw.bin"

type microcode struct {
	version, subversion uint16
	body                []byte
}

func (c chip) parseFirmware(data []byte) (microcode, error) {
	const hdr = 32
	if len(data) <= hdr || len(data)-hdr > R12A_MAX_FW_SIZE || (c == rtl8192cu && len(data) > 0x4000) || (c == rtl8188ftv && len(data) > 0x8000) {
		return microcode{}, fmt.Errorf("%s: invalid firmware size %d", c, len(data))
	}
	if sig := binary.LittleEndian.Uint16(data); sig>>4 != chips[c].signature && !(c == rtl8192cu && sig>>4 == 0x92c) {
		return microcode{}, fmt.Errorf("%s: invalid firmware signature %#04x", c, sig)
	}
	if n := int(binary.LittleEndian.Uint16(data[12:])); n != len(data)-hdr {
		return microcode{}, fmt.Errorf("%s: firmware declares %d RAM bytes, contains %d", c, n, len(data)-hdr)
	}
	return microcode{binary.LittleEndian.Uint16(data[4:]), binary.LittleEndian.Uint16(data[6:]), data[hdr:]}, nil
}

func (r *registerIO) powerOn8812() {
	// Reset the two RF paths. A warm device may have been left on either band.
	for _, reg := range []uint16{R92C_RF_CTRL, R12A_RF_B_CTRL} {
		r.write8(reg, 5)
		r.write8(reg, 7)
	}
	r.update8(R92C_SPS0_CTRL+1, 0, 1)
	r.update8(0x14, 0x80, 0)
	r.update8(0x15, 1, 0)
	r.update8(R92C_LPLDO_CTRL, 0x10, 0)
	r.write8(R92C_GPIO_IOSEL, 0)
	r.write8(R92C_MAC_PINMUX_CFG, 0)
	r.update8(R92C_APS_FSMCO+1, 8, 0)
	r.update8(R92C_SYS_FUNC_EN+1, 0, R92C_SYS_FUNC_EN_CPUEN>>8)
	r.update8(0x24, 0, 2)
	r.update8(0x28, 0, 8)
	r.update8(R92C_APS_FSMCO+1, 4, 0)
	r.poll(R92C_APS_FSMCO+2, 1, 2, 2, time.Second)
	r.update8(R92C_APS_FSMCO+1, 8, 0)
	r.update8(R92C_APS_FSMCO+1, 0, 1)
	r.poll(R92C_APS_FSMCO+1, 1, 1, 0, time.Second)
	r.update8(0x24, 2, 0)
	r.update8(0x28, 8, 0)
}

func (r *registerIO) powerOn() {
	switch r.chip {
	case rtl8192fu:
		r.powerOn92F()
	case rtl8192eu:
		r.powerOn92E()
	case rtl8188ftv:
		r.powerOn88F()
	case rtl8192cu:
		r.powerOn92C()
	case rtl8188:
		r.powerOn8188()
	case rtl8821:
		r.powerOn8821()
	default:
		r.powerOn8812()
	}
	const dma = R92C_CR_HCI_TXDMA_EN | R92C_CR_HCI_RXDMA_EN | R92C_CR_TXDMA_EN | R92C_CR_RXDMA_EN
	r.write16(R92C_CR, 0)
	r.write16(R92C_CR, dma|R92C_CR_PROTOCOL_EN|R92C_CR_SCHEDULE_EN|R92C_CR_ENSEC|R92C_CR_CALTMR_EN)
	if r.chip == rtl8821 && r.read8(R92C_SYS_CFG+3)&1 != 0 {
		r.update8(R92C_LDO_SWR_CTRL, 0, 0x40)
	}
}

// Firmware uses separate linked lists for the reserved packet pages and the
// circular public queue. A command is complete once the two operation bits clear.
func (r *registerIO) initPages(last int) {
	boundary := int(chips[r.chip].pageBoundary)
	for page := 0; page <= last && r.err == nil; page++ {
		next := page + 1
		switch page {
		case boundary - 1:
			next = 0xff
		case last:
			next = boundary
		}
		r.write32(R92C_LLT_INIT, R92C_LLT_INIT_OP_WRITE<<R92C_LLT_INIT_OP_S|uint32(page)<<R92C_LLT_INIT_ADDR_S|uint32(next))
		r.poll(R92C_LLT_INIT, 4, R92C_LLT_INIT_OP_M, 0, 50*time.Millisecond)
	}
	r.write32(R92C_TXDMA_OFFSET_CHK, r.read32(R92C_TXDMA_OFFSET_CHK)|R92C_TXDMA_OFFSET_DROP_DATA_EN)
}

func (r *registerIO) resetMCU() {
	r.update8(R92C_RSV_CTRL, R92C_RSV_CTRL_WLOCK_00, 0)
	r.update8(R92C_RSV_CTRL+1, chips[r.chip].mcuReset, 0)
	r.update8(R92C_SYS_FUNC_EN+1, R92C_SYS_FUNC_EN_CPUEN>>8, 0)
	r.update8(R92C_RSV_CTRL, R92C_RSV_CTRL_WLOCK_00, 0)
	r.update8(R92C_RSV_CTRL+1, 0, chips[r.chip].mcuReset)
	r.update8(R92C_SYS_FUNC_EN+1, 0, R92C_SYS_FUNC_EN_CPUEN>>8)
}

func (r *registerIO) writeFirmwarePages(body []byte, blockSize int) {
	for base := 0; base < len(body) && r.err == nil; base += R92C_FW_PAGE_SIZE {
		page := body[base:min(base+R92C_FW_PAGE_SIZE, len(body))]
		r.update8(R92C_MCUFWDL+2, 7, byte(base/R92C_FW_PAGE_SIZE))
		addr := uint16(R92C_FW_START_ADDR)
		if r.chip.is92EF() {
			if r.chip == rtl8192fu {
				addr = 0x4000
			}
			for len(page) > 0 && r.err == nil {
				n := min(blockSize, len(page))
				r.transfer(true, addr, page[:n])
				addr += uint16(n)
				page = page[n:]
			}
			continue
		}
		for _, width := range []int{blockSize, 8, 1} {
			for len(page) >= width && r.err == nil {
				r.transfer(true, addr, page[:width])
				addr += uint16(width)
				page = page[width:]
			}
		}
	}
}

func (r *registerIO) loadRAM(body []byte) {
	if r.chip == rtl8192cu {
		// The USB 92C ROM reports its checksum after closing the download
		// window. The gate is a 32-bit register, the checksum bit is W1C.
		v := r.read32(R92C_MCUFWDL)
		r.write32(R92C_MCUFWDL, v|R92C_MCUFWDL_EN|R92C_MCUFWDL_CHKSUM_RPT)
		r.writeFirmwarePages(body, 64)
		r.cleanup(func(c *registerIO) {
			c.write32(R92C_MCUFWDL, c.read32(R92C_MCUFWDL)&^(R92C_MCUFWDL_EN|R92C_MCUFWDL_CHKSUM_RPT))
		})
	} else {
		r.update8(R92C_MCUFWDL, 0, R92C_MCUFWDL_CHKSUM_RPT)
		r.writeFirmwarePages(body, R92C_FW_MAX_BLOCK_SIZE)
	}
	r.poll(R92C_MCUFWDL, 4, R92C_MCUFWDL_CHKSUM_RPT, R92C_MCUFWDL_CHKSUM_RPT, 50*time.Millisecond)
}

func (r *registerIO) download(fw microcode) {
	if r.read8(R92C_MCUFWDL)&R92C_MCUFWDL_RAM_DL_SEL != 0 {
		r.write8(R92C_MCUFWDL, 0)
		if r.chip == rtl8192cu {
			r.reset92C()
		} else {
			r.resetMCU()
		}
	}
	if r.chip == rtl8192cu || r.chip == rtl8188ftv {
		r.update8(R92C_SYS_FUNC_EN+1, 0, R92C_SYS_FUNC_EN_CPUEN>>8)
	}
	if r.chip != rtl8192cu {
		r.update8(R92C_MCUFWDL, 0, R92C_MCUFWDL_EN)
		if r.chip == rtl8188ftv {
			r.poll(R92C_MCUFWDL, 1, R92C_MCUFWDL_EN, R92C_MCUFWDL_EN, 100*time.Millisecond)
		}
		r.update8(R92C_MCUFWDL+2, 8, 0)
	}
	if r.err != nil {
		return
	}
	// A short transfer makes the device's checksum accumulator unusable.
	// Restart from page zero and clear the checksum for each transfer attempt.
	for attempt := 0; attempt < 3; attempt++ {
		trial := registerIO{ctx: r.ctx, usb: r.usb, chip: r.chip}
		trial.loadRAM(fw.body)
		r.err = trial.err
		if r.err == nil || r.ctx.Err() != nil {
			break
		}
	}
	if r.chip != rtl8192cu {
		r.update8(R92C_MCUFWDL, R92C_MCUFWDL_EN, 0)
	}
	if r.chip == rtl8188 {
		r.write8(R92C_MCUFWDL+1, 0)
	}
	r.write32(R92C_MCUFWDL, r.read32(R92C_MCUFWDL)&^R92C_MCUFWDL_WINTINI_RDY|R92C_MCUFWDL_RDY)
	if r.chip != rtl8192cu {
		r.resetMCU()
	}
	ready := uint32(R92C_MCUFWDL_WINTINI_RDY)
	if r.chip == rtl8188ftv {
		ready |= R92C_MCUFWDL_RAM_DL_SEL | R92C_MCUFWDL_RDY | R92C_MCUFWDL_CHKSUM_RPT
	}
	r.poll(R92C_MCUFWDL, 4, ready, ready, 500*time.Millisecond)
	if r.chip != rtl8192cu {
		r.write8(R92C_HMETFR, 0x0f)
	}
}

func (b Board) loadFirmware() (microcode, error) {
	c := b.chip
	cfg := &chips[c]
	name, data := cfg.firmwareName, cfg.image
	if c == rtl8192cu {
		name, data = b.firmware92C()
	}
	img, err := firmware.Load(name, data, "rtlwifi")
	if err != nil {
		return microcode{}, err
	}
	fw, err := c.parseFirmware(img.Data)
	if err != nil {
		return microcode{}, fmt.Errorf("%s: %w", img.Source, err)
	}
	return fw, nil
}

func (r *registerIO) start(fw microcode) {
	r.powerOn()
	if r.chip.is92EF() {
		if r.chip == rtl8192eu {
			r.setupQueues92E()
		} else {
			r.setupQueues92F()
		}
		r.download92EF(fw)
		return
	}
	if r.chip == rtl8188ftv {
		r.update32(0x224, 1<<16, 1<<16) // hardware initializes its own linked-list table
		r.poll(0x224, 4, 1<<16, 0, time.Second)
		r.download(fw)
		return
	}
	if r.chip == rtl8188 {
		// RTL8188E needs the RX FIFO layout before firmware and the LLT after RF setup.
		r.setupQueues8188()
	} else {
		r.initPages(255)
		if r.chip == rtl8192cu {
			r.setupQueues92C()
		}
	}
	r.download(fw)
}

func (r *registerIO) stopMCU() {
	r.cleanup(func(c *registerIO) { c.write16(R92C_CR, 0) })
	r.cleanup(func(c *registerIO) { c.update8(R92C_SYS_FUNC_EN+1, R92C_SYS_FUNC_EN_CPUEN>>8, 0) })
	r.cleanup(func(c *registerIO) { c.write8(R92C_MCUFWDL, 0) })
}

// Boot reads a claimed RTL8812AU board, initializes packet memory and starts
// its NIC firmware. The radio MAC remains disabled until receiver setup.
func Boot(ctx context.Context, u *usr.USB) (Board, uint16, uint16, error) {
	if u == nil || u.ControlIn == nil || u.ControlOut == nil {
		return Board{}, 0, 0, errors.New("rtl8812au: missing USB control endpoint")
	}
	fw, err := (Board{chip: rtl8812}).loadFirmware()
	if err != nil {
		return Board{}, 0, 0, err
	}
	r := registerIO{ctx: ctx, usb: u}
	board := r.board()
	if r.err != nil {
		return Board{}, 0, 0, r.err
	}
	r.start(fw)
	if r.err != nil {
		r.stopMCU()
		return Board{}, 0, 0, r.err
	}
	return board, fw.version, fw.subversion, nil
}
