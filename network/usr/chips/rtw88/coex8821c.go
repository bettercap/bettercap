package rtw88

import "time"

type coex8821C struct {
	grant   uint32
	saved   bool
	mailbox byte
}

func (r *registers) coexRead(address uint16) uint32 {
	r.poll(0x1703, 1, 0x20, 0x20, 100*time.Millisecond)
	r.write(0x1700, 4, 0x800f0000|uint32(address))
	return r.read(reg_ltecoex_read_data, 4)
}

func (r *registers) coexWrite(address uint16, value uint32) {
	r.poll(0x1703, 1, 0x20, 0x20, 100*time.Millisecond)
	r.write(reg_ltecoex_write_data, 4, value)
	r.write(0x1700, 4, 0xc00f0000|uint32(address))
}

// Only fixed Bluetooth coexistence commands use the rotating firmware mailbox.
func (c *coex8821C) command(r *registers, command, extension uint32) {
	box := c.mailbox
	r.poll(0x1cc, 1, 1<<box, 0, 101*time.Millisecond)
	r.write(0x1f0+uint16(box)*4, 4, extension)
	r.write(0x1d0+uint16(box)*4, 4, command)
	c.mailbox = (box + 1) % 4
}

func (c *coex8821C) setup(r *registers, b Board8821CU) {
	c.grant = r.coexRead(0x38)
	c.saved = r.err == nil
	c.mailbox = 1 // board information occupied box zero
	if !b.Bluetooth {
		r.bb(0x70, 1<<26, 1)
		r.coexWrite(0x38, 0x7700)
		r.write(0x6c0, 4, 0xaaaaaaaa)
		r.write(0x6c4, 4, 0xaaaaaaaa)
		return
	}
	r.update(0x550, 1, 8, 8)
	r.write(0x790, 1, 5)
	r.write(0x778, 1, 1)
	r.update(0x40, 1, 0x20, 0x20)
	r.update(0x41, 1, 2, 2)
	r.update(0x4c6, 1, 0x30, 0x10)
	r.update(0x763, 1, 0x10, 0x10)
	r.update(0x6cf, 1, 0x18, 0x18)
	r.rfField(0, 1, 2, 0)
	r.write(0x6c8, 4, 0xf0ffffff)
	r.write(0x6cc, 1, 0x1b)
	r.write(0xaa, 2, 0x8003)
	c.command(r, 0x860, 0) // leave power-save TDMA under PTA control
	c.command(r, 0x161, 0) // request BT status
	c.command(r, 0xc69, 0) // enable beacon protection
}

// Choose WLAN/BT grants and the board's physical antenna on a band change.
func (c *coex8821C) route(r *registers, b Board8821CU, five bool) {
	m := b.RFE & 31
	aux := m == 3 || m == 4
	atBT := m == 2 || m == 4 || m == 7
	noSwitch := m == 5 || m == 6
	pins := uint32(0x77)
	if b.Bluetooth {
		aux = aux || m == 11 || m == 12
		atBT = atBT || m == 10 || m == 12 || m == 15
		noSwitch = noSwitch || m == 13 || m == 14
		grant := c.grant &^ 0xff80
		if five {
			grant |= 0x3300 // WLAN high, Bluetooth under PTA
		} else {
			r.poll(0x49c, 1, 3, 0, 250*time.Millisecond)
			if !atBT {
				pins = 0x66
			}
		}
		r.update(0x73, 1, 4, 4)
		r.coexWrite(0x38, grant)
		r.write(0xaa, 2, 0x8403)
		if five {
			r.write(0x6c0, 4, 0x55555555)
			r.write(0x6c4, 4, 0x55555555)
			c.command(r, 0x860, 0)
		} else {
			r.write(0x6c0, 4, 0x66555555)
			r.write(0x6c4, 4, 0x5a5a5a5a)
			c.command(r, 0x03306160, 0x1011)
		}
	}
	if noSwitch {
		return
	}
	inverted := aux
	if !five && !atBT {
		inverted = !inverted
	}
	polarity := uint32(1)
	if inverted {
		polarity = 2
	}
	r.bb(0x4c, 0x1800000, 2)
	r.bb(0xcb4, 0xff, pins)
	r.bb(0xcb4, 0x30000000, polarity)
	if b.Bluetooth {
		r.update(0x67, 1, 0x30, 0x30)
	}
}
