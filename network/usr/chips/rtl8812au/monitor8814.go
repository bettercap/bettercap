package rtl8812au

import "encoding/binary"

// rxDMA8814 configures monitor records for the negotiated USB packet size.
func (r *registerIO) rxDMA8814() {
	r.write16(0x10c, r.read16(0x10c)&7|0xf5b4)
	r.write16(0x11c, 0x5bff)
	r.write8(0x60f, 4) // 32-byte PHY report
	r.write32(0xb0, 0)
	r.write32(0xb8, 0)
	r.update8(0x10c, 4, 4)
	r.update8(0x283, 0x80, 0)
	if r.read8(0xff)&0x80 == 0 {
		r.write8(0x290, 0x0e)
		r.write16(0x280, 0x0a05)
		r.update8(0xf008, 0x18, 0)
		r.write16(0xf002, 0)
		r.update8(0x4bc, 0x40, 0)
	} else {
		burst := byte(0x1e)
		if r.usb.Intf.Setting.Endpoints[2].MaxPacketSize != 512 {
			burst = 0x2e
		}
		r.write8(0x290, burst)
		r.write16(0x280, 0x2005)
	}
}

func (r *registerIO) receiverGain8814() {
	r.write32(0x670, 0xc0000000) // invalidate hardware keys for unassociated reception
	r.write8(0x577, 3)
	r.update8(0x40, 0x20, 0)
	r.update32(0xa00, 1<<15, 0)
	r.update32(0xa70, 1<<7, 0)
	r.update32(0xa74, 1<<8, 0)
	r.update32(0xa14, 1<<7, 0)
	r.update32(0xa20, 0x30, 0x10)
	r.update32(0xa84, 1<<28, 1<<28)
	r.write8(0xa0a, 0x40)
	r.update32(0x994, 0x107, 0)
	r.update32(0x994, 1<<8, 1<<8)
	igi := int(r.read32(0xc50) & 0x7f)
	var th [11]byte
	for i := range th {
		th[i] = byte((igi-14)*2 + 4*i)
	}
	r.write32(0x998, binary.LittleEndian.Uint32(th[:4]))
	r.write32(0x99c, binary.LittleEndian.Uint32(th[4:8]))
	r.update32(0x9a0, 0xff, uint32(th[8]))
	r.update32(0x994, 0xffff0000, uint32(th[9])<<16|uint32(th[10])<<24)
	r.update32(0x990, 0xffff, 0xffff)
	r.update32(0x944, 3<<28, 1<<28)
	r.update32(0x8a4, 0xffff, 0x7f7f)
	r.update32(0x520, 1<<15, 0)
	r.update32(0x524, 1<<11, 1<<11)
	for path := range rfReadBase8814 {
		r.rfWrite8814(path, 0xef, r.rfRead8814(path, 0xef)|1<<19)
	}
	for path := range rfReadBase8814 {
		r.rfWrite8814(path, 0x30, 0x18000)
	}
	for path := range rfReadBase8814 {
		r.rfWrite8814(path, 0x31, 0xbe77f)
		r.rfWrite8814(path, 0x32, 0x226bf)
	}
	r.rfWrite8814(0, 0x32, 0xe26bf)
	for path := range rfReadBase8814 {
		r.rfWrite8814(path, 0xef, r.rfRead8814(path, 0xef)&^(1<<19))
	}
	for _, v := range [...]uint32{0xfc00, 0xec00, 0x2c00, 0x2c00, 0x2c00} {
		r.update32(0x910, 0xfc00, v)
	}
}

func (b Board) monitor8814(r *registerIO) {
	r.rxDMA8814()
	b.tune8814(r, 1, true)
	r.receiverGain8814()
	if b.RFE <= 2 {
		r.update32(0x1994, 15, 15)
		pins := byte(0xf0)
		if b.RFE == 0 {
			pins = 0xc0
		}
		r.update8(0x42, pins, pins)
	}
	r.write8(0x70, 0)
	r.write8(0x3e, 0)
	for i, v := range b.MAC {
		r.write8(uint16(0x610+i), v)
	}
	r.update8(0x102, 3, 0)   // no link
	r.write16(0x550, 0x1010) // disable beacon generation and TSF updates on both ports
	r.update8(0x422, 0x40, 0)
	for _, reg := range [...]uint16{0x6a0, 0x6a2, 0x6a4} {
		r.write16(reg, 0xffff)
	}
	r.write32(0x608, 0x90003b2f)
}
