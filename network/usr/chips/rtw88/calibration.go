package rtw88

import (
	"encoding/binary"
	"fmt"
	"time"
)

// The PHY command uses a different RF-type enumeration from the MCU mailbox.
type fwRadioInfo struct{ phyRF, mailboxRF, antennas, pkg byte }

func (r *registers) configureFirmware(b Board, send sendFirmware) {
	r.sendRadioInfo(b, fifo8822B, fwRadioInfo{2, 2, 0x33, 7}, send)
}

func (r *registers) sendRadioInfo(b Board, fifo macFIFO, info fwRadioInfo, send sendFirmware) {
	for seq, sub := range [...]byte{0x0d, 0x11} {
		pkt := make([]byte, fwDescSize+32)
		pkt[0], pkt[5] = 32, 0x13
		binary.LittleEndian.PutUint16(pkt[28:], 0x1320)
		cmd := pkt[fwDescSize:]
		cmd[0], cmd[1], cmd[2], cmd[4], cmd[6] = 1, 0xff, sub, 12, byte(seq)
		if seq == 0 {
			cmd[10] = byte(fifo.txPages - fifo.csiPages - 4 - fifo.boundary())
		} else {
			cmd[4], cmd[8], cmd[9], cmd[10], cmd[11], cmd[13] = 16, b.RFE, info.phyRF, b.Cut, info.antennas, info.pkg
		}
		if r.err != nil {
			return
		}
		if err := send(r.ctx, pkt); err != nil {
			r.err = fmt.Errorf("rtw88 firmware board information: %w", err)
			return
		}
	}
	// Check that USB DMA
	// delivered the command header before handing the mailbox to the MCU.
	offset := fifo.ringStart()
	rcr := r.read(reg_rcr+2, 1)
	r.write(reg_rcr+2, 1, rcr|8)
	old := r.read(0x140, 2)
	r.write(0x140, 2, (old&0xf000)|(0x780+offset/4096))
	r.poll(uint16(0x8000+offset%4096), 4, 0xff7f, 0xff01, 200*time.Millisecond)
	r.write(0x140, 2, old)
	r.write(reg_rcr+2, 1, rcr)
	r.poll(0x1cc, 1, 1, 0, 100*time.Millisecond)
	r.write(0x1f0, 4, uint32(info.antennas))
	r.write(0x1d0, 4, 0x4c|uint32(b.RFE)<<8|uint32(info.mailboxRF)<<16|uint32(b.Cut)<<24)
}

func (r *registers) initReceiver(b Board) {
	for _, base := range [...]uint16{0xc00, 0xe00} {
		r.bb(base+8, 0xffff, 0x3231)
	}
	r.bb(0xa2c, 1<<22|1<<18, 0)
	r.bb(0xa04, 0xf<<24, 0)
	r.bb(0x808, 0xff, 0x33)
	r.bb(0x1904, 1<<16, 1)
	r.bb(0x800, 1<<28, 1)
	r.bb(0x850, 1<<23, 1)
	r.rfWrite(0, 0xef, 0x80000)
	r.rfWrite(0, 0x33, 1)
	r.poll(0x2800+4*0x33, 4, 0xfffff, 1, 100*time.Millisecond)
	r.rfWrite(0, 0x3e, 0x34)
	r.rfWrite(0, 0x3f, 0x4080c)
	r.rfWrite(0, 0xef, 0)
	r.toggleGain()
	r.cca(b, 1)
	if v := r.rfRead(0, 0xc9) >> 3 & 31; v < 4 || v > 7 {
		r.rfField(0, 0xca, 1<<19, 0)
		r.rfField(0, 0xb2, 0x7c000, 6)
	}
	r.bb(0x1990, 0x3f, 0x30)
	r.bb(0x1990, 0xc00, 3)
	r.bb(0x974, 0x3f, 0x3f)
	r.bb(0x974, 0xc00, 3)
	r.bb(0xa00, 1<<15, 0)
	r.bb(0xa70, 1<<7, 0)
	r.bb(0xa74, 1<<8, 0)
	r.bb(0xa14, 1<<7, 0)
	r.bb(0xa20, 0x30, 1)
	r.write(0x19a8, 4, 0xd90a0000)
	r.write(0xa0a, 1, 0x83)
	r.bb(0x10, 1<<6, 1)
	r.dcOffsets()
	r.bb(0x4c, 0x1800000, 2)
	r.bb(0xcb4, 0xff, 0x77)
	r.bb(0x974, 0x300, 3)
	r.bb(0x1990, 0x300, 0)
	r.bb(0xcbc, 1<<19, 0)
	r.bb(0x70, 0xff000000, 0xe)
}

func (r *registers) setReceiverGain(v, step uint32, newCCK bool) {
	steps := [...]uint32{24, 30, 40, 50, 60, 70, 80, 90}
	var index uint32
	for index < step && v+steps[index+1] <= 100 {
		index++
	}
	r.bb(0x8c8, 0xe, index)
	if newCCK {
		r.bb(0xa0c, 0x3f00, v>>1)
	}
	r.bb(0xc50, 0x7f, v)
	r.bb(0xe50, 0x7f, v)
}

// Measure I/Q DC while each path is idle. The ADC reports signed ten-bit
// components, which the baseband consumes negated in two separate bit fields.
func (r *registers) dcOffsets() {
	step := r.read(0x8c8, 4) >> 1 & 7
	cck := r.read(0xa9c, 4)&(1<<17) != 0
	var samples [2]uint32
	for path := range samples {
		r.bb(0x198c, 7, 7)
		r.write(0x8fc, 4, 0)
		r.poll(0xfa0, 4, 1<<17|1<<3, 0, 100*time.Millisecond)
		if r.err != nil {
			return
		}
		r.bb(0x198c, 7, 0)
		r.bb(0x8f8, 0x3c00000, 0)
		pause := r.read(0x522, 1)
		r.write(0x522, 1, 0xff)
		r.bb(0x838, 2, 1)
		previous := r.read(0xa04, 4) >> 28
		r.bb(0x808, 1<<28, 0)
		r.bb(0xa04, 0xf0000000, 0)
		r.setReceiverGain(0x7e, step, cck)
		for _, reg := range [...]uint16{0xc00, 0xe00} {
			r.bb(reg, 15, 4)
		}
		r.bb(0x198c, 7, 7)
		r.write(0x8fc, 4, 0x200+uint32(2*path))
		r.bb(0x8f8, 0x3c00000, 0)
		r.bb(0xa78, 0xff00, 0)
		r.bb(0x8b4, 1<<6, 1)
		samples[path] = r.read(0xfa0, 4)
		r.bb(0x8b4, 1<<6, 0)
		r.bb(0x198c, 7, 0)
		for _, reg := range [...]uint16{0xc00, 0xe00} {
			r.bb(reg, 15, 7)
		}
		r.setReceiverGain(0x20, step, cck)
		r.write(0x522, 1, pause)
		r.bb(0x838, 2, 0)
		r.bb(0x808, 1<<28, 1)
		r.bb(0xa04, 0xf0000000, previous)
	}
	r.bb(0xa9c, 1<<20, 1)
	for path, sample := range samples {
		for i, v := range [...]uint32{sample >> 10, sample} {
			correction := -v & 0x3ff
			reg := uint16(0xc10 + path*0x200 + 4*i)
			r.bb(reg, 0x3c000000, correction>>6)
			r.bb(reg, 0xfc00, correction&63)
		}
	}
	// The unassociated monitor uses the vendor's maximum coverage gain.
	r.setReceiverGain(0x1c, step, cck)
	r.update(0x8a4, 4, 0xffff, 0x2830) // EDCCA thresholds for the unassociated 0x1c gain
}
