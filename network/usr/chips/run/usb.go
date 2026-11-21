package run

import (
	"encoding/binary"
	"fmt"
	"time"
)

// Register access. The RT2870/RT3070 exposes a 32-bit register window over
// vendor control requests: write 16 bits at a time (the region write is not
// stable on RT2860, see run_write_region_1 in if_run.c), read 32 bits at once.
//
// Every request is retried like run_do_request() does: these chips NAK while
// their 8051 is busy, and a single failure is not fatal.

const usbRequestRetries = 10

func (d *Driver) read(reg uint16) (uint32, error) {
	var buf [4]byte

	var err error
	for i := 0; i < usbRequestRetries; i++ {
		if err = d.usb.ControlIn(usbReqReadRegion1, 0, reg, buf[:]); err == nil {
			return binary.LittleEndian.Uint32(buf[:]), nil
		}
		time.Sleep(10 * time.Millisecond)
	}

	return 0xffffffff, err
}

func (d *Driver) write2(reg, val uint16) error {
	var err error
	for i := 0; i < usbRequestRetries; i++ {
		if err = d.usb.ControlOut(usbReqWrite2, val, reg, nil); err == nil {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return err
}

func (d *Driver) write(reg uint16, val uint32) error {
	if err := d.write2(reg, uint16(val&0xffff)); err != nil {
		return err
	}
	return d.write2(reg+2, uint16(val>>16))
}

func (d *Driver) readRegion1(reg uint16, buf []byte) error {
	var err error
	for i := 0; i < usbRequestRetries; i++ {
		if err = d.usb.ControlIn(usbReqReadRegion1, 0, reg, buf); err == nil {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return err
}

// writeRegion1 writes a byte buffer as a sequence of 16-bit register writes,
// exactly like the FreeBSD driver (WRITE_REGION_1 is not stable on RT2860).
func (d *Driver) writeRegion1(reg uint16, buf []byte) error {
	if len(buf)%2 != 0 {
		return fmt.Errorf("run: region write of odd length %d", len(buf))
	}

	for i := 0; i < len(buf); i += 2 {
		val := uint16(buf[i]) | uint16(buf[i+1])<<8
		if err := d.write2(reg+uint16(i), val); err != nil {
			return err
		}
	}

	return nil
}

// reset issues the vendor reset request, used both early in init and after
// the firmware image has been written.
func (d *Driver) vendorReset(val uint16) error {
	var err error
	for i := 0; i < usbRequestRetries; i++ {
		if err = d.usb.ControlOut(usbReqReset, val, 0, nil); err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return err
}

// read2 reads a 16-bit value from a register (used by the BBP/RF indirect
// access paths where the low half is the payload).
func (d *Driver) low16(reg uint16) (uint16, error) {
	val, err := d.read(reg)
	return uint16(val & 0xffff), err
}
