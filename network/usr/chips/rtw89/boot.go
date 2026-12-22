// SPDX-License-Identifier: BSD-3-Clause
// Copyright(c) 2019-2020, 2023 Realtek Corporation. See LICENSE.rtw89.
package rtw89

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func (r *registers) powerCMACs() {
	active := r.read(R_BE_FEN_RST_ENABLE, 4)
	for i, c := range [...]struct{ fen, analog, isolate uint32 }{
		{B_BE_CMAC0_FEN, B_BE_R_SYM_WLCMAC0_ALL_EN, B_BE_R_SYM_ISO_CMAC02PP},
		{B_BE_CMAC1_FEN, B_BE_R_SYM_WLCMAC1_ALL_EN, B_BE_R_SYM_ISO_CMAC12PP},
	} {
		if active&c.fen == 0 {
			continue
		}
		r.set(R_BE_AFE_CTRL1, c.analog)
		r.clear(R_BE_FEN_RST_ENABLE, c.isolate)
		r.set(R_BE_FEN_RST_ENABLE, c.fen)
		delta := uint32(i) * RTW89_MAC_BE_BAND_REG_OFFSET
		r.set(R_BE_CK_EN+delta, B_BE_CK_EN_SET)
		r.set(R_BE_CMAC_FUNC_EN+delta, B_BE_CMAC_FUNC_EN_SET)
	}
}

func (r *registers) prepareBB() {
	for i, p := range [...]struct{ path, ip, platform, ready uint32 }{
		{B_BE_DMAC_BB_PHY0_MASK, B_BE_FEN_BB_IP_RSTN, B_BE_FEN_BBPLAT_RSTB, B_BE_BOOT_RDY0},
		{B_BE_DMAC_BB_PHY1_MASK, B_BE_FEN_BB1_IP_RSTN, B_BE_FEN_BB1PLAT_RSTB, B_BE_BOOT_RDY1},
	} {
		r.update(R_BE_DMAC_SYS_CR32B, 4, p.path, field(p.path, 0x7ff9))
		r.clear(R_BE_FEN_RST_ENABLE, p.ip)
		r.clear(R_BE_FEN_RST_ENABLE, p.platform)
		r.set(R_BE_FEN_RST_ENABLE, p.ip)
		r.update(R_BE_FEN_RST_ENABLE, 4, p.ready, field(p.ready, uint32(i)))
		r.clear(R_BE_MEM_PWR_CTRL, B_BE_MEM_BBMCU0_DS_V1)
		r.wait(time.Microsecond)
		for _, entry := range bbMCUInit {
			addr := entry[0]
			if i != 0 && addr < 0x10000 {
				addr += 0x20000
			}
			r.write(RTW89_BBMCU_ADDR_OFFSET+addr, 4, entry[1])
		}
	}
}

func (r *registers) prepareDownload(baseband bool) {
	r.set(R_BE_HCI_FUNC_EN, B_BE_HCI_TXDMA_EN|B_BE_HCI_RXDMA_EN)
	if baseband {
		r.prepareBB()
	}
	r.set(R_BE_HCI_FUNC_EN, B_BE_HCI_TXDMA_EN|B_BE_HCI_RXDMA_EN)
	r.update(R_BE_HAXI_INIT_CFG1, 4, B_BE_DMA_MODE_MASK|B_BE_STOP_AXI_MST, field(B_BE_DMA_MODE_MASK, S_BE_DMA_MOD_USB)|B_BE_TXDMA_EN|B_BE_RXDMA_EN)
	r.clear(R_BE_HAXI_DMA_STOP1, B_BE_TX_STOP1_MASK)
	r.set(R_BE_DMAC_TABLE_CTRL, B_BE_DMAC_ADDR_MODE)
	r.queueMemory(false)
	r.clear(R_BE_HCI_FC_CTRL, B_BE_HCI_FC_EN|B_BE_HCI_FC_CH12_EN)
	r.write(R_BE_CH_PAGE_CTRL, 4, field(B_BE_PREC_PAGE_CH12_V1_MASK, HFC_H2C_PREC))
	r.update(R_BE_HCI_FC_CTRL, 4, B_BE_HCI_FC_EN, B_BE_HCI_FC_CH12_EN)
	r.clear(R_BE_FW_AUTO_CAL_DELAY, B_BE_WCPU_FW_DELAY_COUNT_VALID)
	r.clear(R_BE_FW_AUTO_CAL_DELAY, B_BE_WCPU_FW_DELAY_COUNT_MASK)
}

func (r *registers) startROM(baseband bool) {
	r.clear(R_BE_PLATFORM_ENABLE, B_BE_WCPU_EN)
	r.set(R_BE_PLATFORM_ENABLE, B_BE_HOLD_AFTER_RESET)
	r.set(R_BE_PLATFORM_ENABLE, B_BE_WCPU_EN)
	r.clear(R_BE_WCPU_FW_CTRL, ^uint32(B_BE_RUN_ENV_MASK))
	r.set(R_BE_DCPU_PLATFORM_ENABLE, B_BE_DCPU_PLATFORM_EN)
	r.write(R_BE_UDM0, 4, 0)
	r.write(R_BE_HALT_C2H, 4, 0)
	r.write(R_BE_UDM2, 4, 0)
	cpus := uint32(B_BE_WLANCPU_FWDL_EN)
	if baseband {
		cpus |= B_BE_BBMCU0_FWDL_EN
	}
	r.set(R_BE_WCPU_FW_CTRL, cpus)
	for _, addr := range [...]uint32{R_BE_UDM1, R_BE_UDM2, R_BE_BOOT_DBG, R_BE_HALT_H2C, R_BE_HALT_C2H, R_BE_HALT_H2C_CTRL, R_BE_HALT_C2H_CTRL} {
		r.write(addr, 4, 0)
	}
	r.write(R_BE_HISR0, 4, B_BE_HALT_C2H_INT)
	r.set(R_BE_SYS_CLK_CTRL, B_BE_CPU_CLK_EN)
	r.clear(R_BE_SYS_CFG5, B_BE_WDT_WAKE_PCIE_EN|B_BE_WDT_WAKE_USB_EN)
	r.clear(R_BE_WCPU_FW_CTRL, B_BE_WDT_PLT_RST_EN|B_BE_WCPU_ROM_CUT_GET)
	r.write(R_BE_SECURE_BOOT_MALLOC_INFO, 4, 0)
	r.clear(R_BE_GPIO_MUXCFG, B_BE_BOOT_MODE)
	r.update(R_BE_BOOT_REASON, 2, B_BE_BOOT_REASON_MASK, 0)
	r.clear(R_BE_PLATFORM_ENABLE, B_BE_WCPU_EN)
	r.clear(R_BE_PLATFORM_ENABLE, B_BE_HOLD_AFTER_RESET)
	r.set(R_BE_PLATFORM_ENABLE, B_BE_WCPU_EN)
}

func (r *registers) firmwareReady(processor uint32) {
	deadline := time.Now().Add(FWDL_WAIT_CNT * time.Microsecond)
	for r.err == nil {
		state := r.read(R_BE_WCPU_FW_CTRL, 4)
		if r.err != nil {
			return
		}
		status := unpack(B_BE_WCPU_FWDL_STATUS_MASK, state)
		switch status {
		case 3:
			return
		case 4:
			r.err = errors.New("RTL8922AU firmware checksum rejected")
		case 5, 6:
			r.err = fmt.Errorf("RTL8922AU firmware signature rejected (status %d)", status)
		case 7:
			r.err = errors.New("RTL8922AU firmware silicon cut mismatch")
		default:
			if processor != 0 && state&processor == 0 {
				return
			}
			if !time.Now().Before(deadline) {
				r.err = fmt.Errorf("RTL8922AU firmware startup timed out, control %#08x", state)
				return
			}
			r.wait(50 * time.Microsecond)
		}
	}
}

type writeFirmware func(context.Context, []byte) (int, error)

func (r *registers) bulkFirmware(write writeFirmware, packet []byte) {
	if r.err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(r.ctx, time.Second)
	n, err := write(ctx, packet)
	cancel()
	if err == nil && n != len(packet) {
		err = io.ErrShortWrite
	}
	if err != nil {
		r.err = fmt.Errorf("RTL8922AU firmware transfer: %w", err)
		return
	}

}

func (r *registers) downloadImage(image suit, cpu uint32, write writeFirmware) {
	if cpu == B_BE_WLANCPU_FWDL_EN {
		r.write(R_BE_SECURE_BOOT_MALLOC_INFO, 4, SECURE_BOOT_MALLOC_VALUE)
	}
	r.poll(R_BE_WCPU_FW_CTRL, 4, B_BE_H2C_PATH_RDY, B_BE_H2C_PATH_RDY, time.Microsecond, time.Second)
	header := true
	for packet := range image.packets() {
		if r.err != nil {
			return
		}
		r.bulkFirmware(write, packet)
		if r.err != nil {
			return
		}
		if header {
			r.poll(R_BE_WCPU_FW_CTRL, 4, B_BE_DLFW_PATH_RDY, B_BE_DLFW_PATH_RDY, time.Microsecond, time.Second)
			r.write(R_AX_HALT_H2C_CTRL, 4, 0)
			r.write(R_AX_HALT_C2H_CTRL, 4, 0)
			header = false
		}
	}
	r.firmwareReady(cpu)
}

func (r *registers) startFirmware(fw bundle, baseband bool, write writeFirmware) {
	r.prepareDownload(baseband)
	r.startROM(baseband)
	r.downloadImage(fw.normal, B_BE_WLANCPU_FWDL_EN, write)
	if baseband {
		r.downloadImage(fw.baseband, B_BE_BBMCU0_FWDL_EN, write)
	}
	r.wait(5 * time.Millisecond)
	r.firmwareReady(0)
}

func (r *registers) shutdown() error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.ctx), 4*time.Second)
	defer cancel()
	clean := registers{ctx: ctx, u: r.u}
	clean.powerOff()
	return clean.err
}

type radioState struct {
	cut      byte
	board    Board
	factory  Factory
	firmware bundle
	commands firmwareCommands
	tables   phyTables
	gain     rxGain
}

func (r *registers) prepareBoard(board Board, write writeFirmware) (*radioState, error) {
	s := &radioState{board: board, commands: firmwareCommands{r: r, write: write}}
	r.powerOn(board.Cut)
	s.cut = r.firmwareCut(board.Cut)
	if r.err != nil {
		return nil, r.err
	}
	var err error
	s.firmware, err = loadBundle(s.cut)
	if err != nil {
		return nil, err
	}
	r.write(R_BE_SCOREBOARD+3, 1, MAC_AX_NOTIFY_TP_MAJOR)
	r.startFirmware(s.firmware, false, write)
	s.factory, err = r.factory(s.cut)
	if err != nil {
		return nil, err
	}
	report := r.phyCapability(0)
	r.phyCapability(1)
	s.factory.RXNSS = byte(report[0] >> 16)
	if s.factory.RXNSS == 0 || s.factory.RXNSS > 2 {
		s.factory.RXNSS = 2
	}
	r.powerOff()
	if r.err != nil {
		return nil, r.err
	}
	return s, nil
}
func (s *radioState) startOperational() {
	r := s.commands.r
	r.powerOn(s.cut)
	r.write(R_BE_SCOREBOARD+3, 1, MAC_AX_NOTIFY_TP_MAJOR)
	r.powerCMACs()
	r.startFirmware(s.firmware, true, s.commands.write)
}

func (s *radioState) loadTables() error {
	tables, err := s.firmware.phyTables(s.factory.RFE, s.cut, s.board.AnalogID)
	if err != nil {
		return err
	}
	s.tables, s.gain = tables, decodeGain(tables.gain)
	return nil
}

func (s *radioState) programPHY() error {
	h := &s.commands
	r := h.r
	h.initMAC(s.cut)
	r.baseband(s.tables.bb, 0)
	r.baseband(s.tables.bb, 1)
	r.basebandPostInit()
	h.radioTables(&s.tables)
	s.coexistInit()
	r.receiverDefaults(&s.factory)
	r.radioCalibrationClocks()
	r.nctl(s.tables.nctl)
	r.receiverPaths(&s.factory)
	return r.err
}

func (r *registers) bootCheck(board Board, write writeFirmware, includePHY bool) (factory Factory, err error) {
	defer func() { err = errors.Join(err, r.shutdown()) }()
	s, err := r.prepareBoard(board, write)
	if err != nil {
		return factory, err
	}
	if includePHY {
		if err := s.loadTables(); err != nil {
			return s.factory, err
		}
	}
	s.startOperational()
	if err = r.err; err == nil && includePHY {
		err = s.programPHY()
		for _, n := range []int{36, 1} {
			if err != nil {
				break
			}
			ch, _ := channelFor(n)
			for phy := range 2 {
				s.tunePHY(ch, phy, true)
			}
			r.synthReadback(ch)
			err = r.err
		}
	}
	return s.factory, err
}

// Boot initializes the WLAN processor, reads factory calibration, then checks a
// fresh operational download with both processors. It powers down on return.
func Boot(ctx context.Context, u *usr.USB) (Factory, error) { return diagnostic(ctx, u, false) }

// BootPHY also programs the MACs and both RF paths with the factory-selected
// register tables and checks both synthesizers on channels 36 and 1.
func BootPHY(ctx context.Context, u *usr.USB) (Factory, error) { return diagnostic(ctx, u, true) }

func diagnostic(ctx context.Context, u *usr.USB, includePHY bool) (Factory, error) {
	b, err := Inspect(ctx, u)
	if err != nil {
		return Factory{}, err
	}
	_, out, err := endpoints(u)
	if err != nil {
		return Factory{}, err
	}
	if u.Out == nil {
		return Factory{}, errors.New("RTL8922AU has no USB bulk writer")
	}
	ep, err := u.Out(out[2])
	if err != nil {
		return Factory{}, err
	}
	r := registers{ctx: ctx, u: u}
	return r.bootCheck(b, ep.WriteContext, includePHY)
}
