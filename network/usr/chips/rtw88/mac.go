package rtw88

import (
	"errors"
	"time"
)

const (
	macRX    = 1 << 7
	macTX    = 1 << 6
	macGates = macRX | macTX
)

// Each three-bulk-OUT layout keeps the command ring before the four firmware
// pages and, on 8822C, the reserved channel-state information buffer.
type macFIFO struct{ txPages, queuePages, rxBytes, driverPages, csiPages uint32 }

var fifo8822B = macFIFO{2048, 64, 24576, 8, 0}
var fifo8821C = macFIFO{512, 16, 16384, 8, 0}
var fifo8822C = macFIFO{2048, 64, 24576, 16, 50}

func (f macFIFO) ringStart() uint32 { return (f.txPages - f.csiPages - 12) * 128 }
func (f macFIFO) boundary() uint32  { return f.txPages - f.csiPages - 44 - f.driverPages }

// Initialize internal DMA queues while the over-the-air MAC gates are closed.
func (r *registers) initQueues(f macFIFO, resetWidth int) {
	if r.err != nil {
		return
	}
	if v := r.read(reg_wmac_fwpkt_cr, 1); r.err == nil && v&0x80 != 0 {
		r.err = errors.New("rtw88 firmware fast-forward mode is active")
		return
	}
	r.write(reg_txdma_pq_map, 2, 0xf5a0)
	r.write(reg_cr, resetWidth, 0)
	r.write(reg_fwff_ctrl, 2, r.read(reg_fwff_pkt_info, 2))
	r.write(reg_cr, 1, 0x3f)
	r.write(reg_h2cq_csr, 4, 1<<31)
	boundary := f.boundary()
	for i, pages := range [...]uint32{f.queuePages, f.queuePages, f.queuePages, 0, boundary - 3*f.queuePages - 1} {
		r.write(reg_fifopage_info_1+uint16(4*i), 2, pages)
	}
	r.update(reg_rqpn_ctrl_2, 4, 1<<31, 1<<31)
	r.write(reg_fifopage_ctrl_2, 2, boundary)
	if f.csiPages != 0 {
		r.write(0x169c, 2, f.txPages-f.csiPages)
	}
	r.update(reg_fwhw_txq_ctrl+2, 1, 0x10, 0x10)
	for _, reg := range [...]uint16{reg_bcnq_bdny_v1, reg_fifopage_ctrl_2 + 2, reg_bcnq1_bdny_v1} {
		r.write(reg, 2, boundary)
	}
	r.write(reg_rxff_bndy, 4, f.rxBytes-256-1)
	r.update(reg_auto_llt_v1, 1, 0xf0, 0x30)
	r.write(reg_auto_llt_v1+3, 1, 3)
	r.update(reg_txdma_offset_chk+1, 1, 2, 2)
	r.update(reg_auto_llt_v1, 1, 1, 1)
	r.poll(reg_auto_llt_v1, 1, 1, 0, 200*time.Millisecond)
	r.write(reg_cr+3, 1, 0)

	ringStart := f.ringStart()
	r.update(reg_h2c_head, 4, 0x3ffff, ringStart)
	r.update(reg_h2c_read_addr, 4, 0x3ffff, ringStart)
	r.update(reg_h2c_tail, 4, 0x3ffff, ringStart+8*128)
	r.update(reg_h2c_info, 1, 3, 1)
	r.update(reg_h2c_info, 1, 4, 4)
	r.update(reg_txdma_offset_chk+1, 1, 0x80, 0x80)
}

func (r *registers) initMAC() {
	r.initQueues(fifo8822B, 2)
	r.update(reg_txdma_pq_map, 1, 1, 1)
	r.rxOptions()
}

func (r *registers) rxOptions() {
	r.write(reg_rx_pkt_limit, 1, 24)
	r.update(reg_wmac_trxptcl_ctl+4, 1, 2, 2)
	r.update(reg_snd_ptcl_ctrl, 1, 0x40, 0x40)
	r.write(reg_wmac_option_function+8, 4, 0x30810041)
	r.write(reg_wmac_option_function+4, 1, 0x98)
}

func (r *registers) usbRX() {
	timeout, burst := uint32(0x20), uint32(0x2e)
	if r.read(reg_sys_cfg2+3, 1) == 0x20 {
		timeout, burst = 0xa, 0x0e
	} else if r.read(0xfe11, 1)&3 == 1 {
		burst = 0x1e
	}
	r.update(reg_rxdma_agg_pg_th, 4, 1<<29, 1<<29)
	r.update(reg_txdma_pq_map, 1, 4, 4)
	r.update(reg_rxdma_agg_pg_th+3, 1, 0x80, 0)
	r.write(reg_rxdma_agg_pg_th, 2, (timeout<<8)|5)
	r.write(0x290, 1, burst)
	r.update(reg_txdma_offset_chk, 2, 1<<9, 1<<9)
}
