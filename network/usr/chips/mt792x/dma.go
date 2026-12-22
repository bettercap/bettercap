package mt792x

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/gousb"
)

// Keep the first control error and stop further transfers in the register sequence.
type registers struct {
	ctx  context.Context
	ctrl controlTransfer
	err  error
}

func (r *registers) xfer(typ, req byte, addr uint32, data []byte) {
	if r.err != nil {
		return
	}
	if r.err = r.ctx.Err(); r.err != nil {
		return
	}
	n, err := r.ctrl(typ, req, uint16(addr>>16), uint16(addr), data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
		if typ&0x80 != 0 {
			err = io.ErrUnexpectedEOF
		}
	}
	if err != nil {
		r.err = fmt.Errorf("MT792x USB %#02x/%#02x at %#08x: %w", typ, req, addr, err)
	}
}

func (r *registers) readOn(typ, req byte, addr uint32) uint32 {
	var b [4]byte
	r.xfer(typ, req, addr, b[:])
	return binary.LittleEndian.Uint32(b[:])
}

func (r *registers) writeOn(typ, req byte, addr, value uint32) {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], value)
	r.xfer(typ, req, addr, b[:])
}

func (r *registers) read(addr uint32) uint32 {
	return r.readOn(MT_REQ_IN_VENDOR, MT_VEND_READ_EXT, addr)
}
func (r *registers) write(addr, value uint32) {
	r.writeOn(MT_REQ_OUT_VENDOR, MT_VEND_WRITE_EXT, addr, value)
}
func (r *registers) update(addr, clear, set uint32) { r.write(addr, r.read(addr)&^clear|set) }

func (r *registers) poll(addr, mask, want uint32, attempts int, delay time.Duration) {
	for range attempts {
		if r.read(addr)&mask == want || r.err != nil {
			return
		}
		if delay > 0 {
			select {
			case <-r.ctx.Done():
				r.err = r.ctx.Err()
				return
			case <-time.After(delay):
			}
		}
	}
	r.err = fmt.Errorf("MT792x register %#08x: timed out waiting for %#x under mask %#x", addr, want, mask)
}

func (r *registers) epResetOptions(f Family) {
	if r.err != nil {
		return
	}
	if f == MT7925AU {
		v := r.readOn(MT_REQ_IN_UHW_VENDOR, MT_VEND_DEV_MODE, MT_SSUSB_EPCTL_CSR_EP_RST_OPT)
		r.writeOn(MT_REQ_OUT_UHW_VENDOR, MT_VEND_WRITE, MT_SSUSB_EPCTL_CSR_EP_RST_OPT, v&^MT_EPCTL_EP_RST_OPT_MASK)
		// WinUSB can reject the UHW recipient. This register is also mapped on the unified bus.
		if !errors.Is(r.err, gousb.ErrorIO) && !errors.Is(r.err, gousb.ErrorPipe) && !errors.Is(r.err, gousb.ErrorNotSupported) {
			return
		}
		r.err = nil
	}
	r.update(MT_SSUSB_EPCTL_CSR_EP_RST_OPT, MT_EPCTL_EP_RST_OPT_MASK, 0)
}

func (r *registers) dma(f Family, resume bool) {
	for _, p := range prefetch {
		r.update(MT_UWFDMA0_TX_RING_EXT_CTRL_BASE+4*p[0], MT_WPDMA0_MAX_CNT_MASK|MT_WPDMA0_BASE_PTR_MASK, p[1]|p[2]<<16)
	}
	r.update(MT_UWFDMA0_GLO_CFG, MT_WFDMA0_GLO_CFG_OMIT_RX_INFO, 0)
	r.update(MT_UWFDMA0_GLO_CFG, 0, MT_WFDMA0_GLO_CFG_OMIT_TX_INFO|MT_WFDMA0_GLO_CFG_OMIT_RX_INFO_PFET2|MT_WFDMA0_GLO_CFG_FW_DWLD_BYPASS_DMASHDL|MT_WFDMA0_GLO_CFG_TX_DMA_EN|MT_WFDMA0_GLO_CFG_RX_DMA_EN)
	r.update(MT_DMASHDL_REFILL, MT_DMASHDL_REFILL_MASK, 0xffe00000)
	r.update(MT_DMASHDL_PAGE, MT_DMASHDL_GROUP_SEQ_ORDER, 0)
	r.update(MT_DMASHDL_PKT_MAX_SIZE, MT_DMASHDL_PKT_MAX_SIZE_PLE|MT_DMASHDL_PKT_MAX_SIZE_PSE, 1)
	for i := range uint32(16) {
		var value uint32
		if i < 5 {
			value = MT_DMASHDL_GROUP_QUOTA_VAL
		}
		r.write(MT_DMASHDL_GROUP_QUOTA_BASE+4*i, value)
	}
	for i, v := range queueMap {
		r.write(MT_DMASHDL_Q_MAP_BASE+4*uint32(i), v)
	}
	for i, v := range scheduler {
		r.write(MT_DMASHDL_SCHED_SET_BASE+4*uint32(i), v)
	}
	r.update(MT_WFDMA_DUMMY_CR, 0, MT_WFDMA_NEED_REINIT)
	r.update(MT_UDMA_WLCFG_0, MT_WL_RX_FLUSH, 0)
	r.update(MT_UDMA_WLCFG_0, 0, MT_WL_RX_EN|MT_WL_TX_EN|MT_WL_RX_MPSZ_PAD0|MT_TICK_1US_EN)
	r.update(MT_UDMA_WLCFG_0, MT_WL_RX_AGG_TO|MT_WL_RX_AGG_LMT, 0)
	r.update(MT_UDMA_WLCFG_1, MT_WL_RX_AGG_PKT_LMT, 0)
	if resume {
		return
	}
	r.poll(MT_UWFDMA0_GLO_CFG, MT_WFDMA0_GLO_CFG_RX_DMA_BUSY, 0, 100, 0)
	r.update(MT_UWFDMA0_GLO_CFG, MT_WFDMA0_GLO_CFG_RX_DMA_EN, 0)
	r.update(MT_WFDMA_HOST_CONFIG, 0, MT_WFDMA_HOST_CONFIG_USB_RXEVT_EP4_EN)
	r.update(MT_UWFDMA0_GLO_CFG, 0, MT_WFDMA0_GLO_CFG_RX_DMA_EN)
	r.epResetOptions(f)
}

func (r *registers) resetWLAN(f Family) error {
	r.epResetOptions(f)
	read := func(reg uint32) uint32 { return r.readOn(MT_REQ_IN_UHW_VENDOR, MT_VEND_DEV_MODE, reg) }
	write := func(reg, val uint32) { r.writeOn(MT_REQ_OUT_UHW_VENDOR, MT_VEND_WRITE, reg, val) }
	const reset = MT_CBTOP_RGU_WF_SUBSYS_RST
	write(reset, read(reset)|MT_CBTOP_RGU_WF_SUBSYS_RST_WF_WHOLE_PATH)
	time.Sleep(20 * time.Microsecond)
	write(reset, read(reset)&^MT_CBTOP_RGU_WF_SUBSYS_RST_WF_WHOLE_PATH)
	write(MT_UDMA_CONN_INFRA_STATUS_SEL, 0)
	for range 2 {
		if read(MT_UDMA_CONN_INFRA_STATUS)&MT_UDMA_CONN_WFSYS_INIT_DONE != 0 || r.err != nil {
			return r.err
		}
		select {
		case <-r.ctx.Done():
			return r.ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return errors.New("MT792x WLAN reset did not complete")
}
