package rtw88

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

// Every CFG_PARAM batch occupies the same internal page until the MCU
// acknowledges the sequence and both sums.
type params8822C struct {
	r               *registers
	send            sendFirmware
	read            readUSB
	seq             uint16
	data            []byte
	offsets, values uint32
	buffer          []byte
}

func (p *params8822C) add(word, value, mask uint32) {
	if p.r.err != nil {
		return
	}
	p.data = binary.LittleEndian.AppendUint32(p.data, word)
	p.data = binary.LittleEndian.AppendUint32(p.data, value)
	p.data = binary.LittleEndian.AppendUint32(p.data, mask)
	if mask != 0 {
		p.offsets += word >> 16
		p.values += value
	}
	if len(p.data) == 337*12 {
		p.flush()
	}
}

func (p *params8822C) flush() {
	if p.r.err != nil || len(p.data) == 0 {
		return
	}
	p.r.stagePage(p.send, page8822C(p.data, false), fifo8822C.boundary())
	if p.r.err != nil {
		return
	}
	var cmd [fwDescSize + 32]byte
	cmd[0], cmd[5] = 32, 0x13
	checksumPage(cmd[:fwDescSize])
	body := cmd[fwDescSize:]
	copy(body, []byte{0x81, 0xff, 8, 0, 12})
	binary.LittleEndian.PutUint16(body[6:], p.seq)
	binary.LittleEndian.PutUint16(body[8:], uint16(len(p.data)/12))
	body[10] = 1
	if err := p.send(p.r.ctx, cmd[:]); err != nil {
		p.r.err = fmt.Errorf("RTL8822C applying PHY batch %d: %w", p.seq, err)
		return
	}
	p.r.err = p.waitAck()
	p.seq++
	p.offsets, p.values = 0, 0
	p.data = p.data[:0]
}

func (p *params8822C) waitAck() error {
	ctx, cancel := context.WithTimeout(p.r.ctx, 500*time.Millisecond)
	defer cancel()
	for ctx.Err() == nil {
		n, err := p.read(ctx, p.buffer)
		for rec := range rxRecords(p.buffer[:n]) {
			a := rec.payload
			if rec.header[11]&0x10 == 0 || len(a) < 20 || a[0] != 0xff || a[2] != 1 || a[5] != 0xff || binary.LittleEndian.Uint16(a[6:]) != 8 || binary.LittleEndian.Uint16(a[8:]) != p.seq {
				continue
			}
			if a[4] != 0 {
				return fmt.Errorf("RTL8822C PHY batch %d returned status %#x", p.seq, a[4])
			}
			if binary.LittleEndian.Uint32(a[12:]) != p.offsets || binary.LittleEndian.Uint32(a[16:]) != p.values {
				return fmt.Errorf("RTL8822C PHY batch %d checksum mismatch", p.seq)
			}
			return nil
		}
		if err != nil && !errors.Is(err, gousb.ErrorTimeout) {
			return fmt.Errorf("RTL8822C reading PHY batch %d acknowledgment: %w", p.seq, err)
		}
	}
	return fmt.Errorf("RTL8822C waiting for PHY batch %d: %w", p.seq, ctx.Err())
}

func (r *registers) latchPHY8822C(b Board8822CU, post bool) {
	dpd := uint32(0x3ff)
	if b.useTSSI {
		dpd = 0
	}
	r.bb(0xa70, 0x3ff, dpd)
	for _, reg := range [...]uint16{0x180c, 0x410c} {
		r.bb(reg, 3, 3)
		r.bb(reg, 1<<28, 1)
	}
	enable := uint32(0)
	if post {
		enable = 3
	}
	r.bb(0x1c3c, 3, enable)
	for _, v := range [...]uint32{1, 0, 1} {
		r.bb(0, 1<<16, v)
	}
}

func (r *registers) initPHY8822C(b Board8822CU, tables programs8822C, send sendFirmware, read readUSB) {
	if r.err != nil {
		return
	}
	// The MCU reports configuration completion on bulk IN. Suppress air
	// traffic during initialization and leave RX DMA available for C2H.
	r.write(0x6a0, 4, 0)
	r.write(0x6a4, 2, 0)
	r.update(reg_cr, 1, macGates, macRX)
	r.usbRX()
	r.update(0x1610, 2, 0x77, 7)
	r.write(0x60f, 1, 4)
	r.update(reg_rcr, 4, 1<<28, 1<<28)
	r.update(reg_wmac_option_function+4, 4, 0x300, 0)
	r.update(reg_sys_func_en, 1, 3, 3)
	r.update(reg_rf_ctrl, 1, 7, 7)
	r.update(reg_wlrf1, 4, 7<<24, 7<<24)
	r.latchPHY8822C(b, false)
	params := params8822C{r: r, send: send, read: read, seq: 2, data: make([]byte, 0, 337*12), buffer: make([]byte, 32768)}
	for i, rows := range tables {
		if r.err != nil {
			return
		}
		if i == 2 {
			cap := uint32(b.CrystalCap & 0x7f)
			r.bb(0x1040, 0xfffc00, cap|cap<<7)
			for _, bit := range [...]uint{28, 29, 30} {
				r.bb(0x1cd0, 1<<bit, 1)
			}
			r.bb(0x1cd0, 1<<31, 0)
		}
		for _, row := range rows {
			if r.err != nil {
				return
			}
			switch {
			case i < 3:
				params.add(row.addr<<16|0x8a0c, row.value, 0xffffffff)
			case row.addr == 0xffe:
				params.add(50<<16|0x110c, 0, 0)
			case row.addr == 0xfe:
				params.add(100<<16|0x100c, 0, 0)
			default:
				path := uint32(i - 3)
				params.add(path<<24|row.addr<<16|0x870c, row.value, 0xfffff)
				params.add(1<<16|0x100c, 0, 0)
			}
		}
		params.flush()
	}
	r.latchPHY8822C(b, true)
}

func phyInput8822C(u *usr.USB) (readUSB, error) {
	if u == nil || u.Intf == nil || u.In == nil {
		return nil, errors.New("RTL8822CU requires the WLAN bulk input")
	}
	ep, ok := u.Intf.Setting.Endpoints[0x84]
	if !ok || ep.TransferType != gousb.TransferTypeBulk {
		return nil, errors.New("RTL8822CU bulk IN endpoint 4 is missing")
	}
	input, err := u.In(4)
	if err != nil {
		return nil, err
	}
	return input.ReadContext, nil
}
