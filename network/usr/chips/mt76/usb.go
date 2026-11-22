package mt76

import (
	"encoding/binary"
	"fmt"

	"github.com/google/gousb"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// usbBus is the bus implementation on top of the shared USB handle. Register
// windows use the MTW_READ_REGION_1 / MTW_WRITE_2 vendor requests; the MCU and
// data paths use bulk endpoints.
type usbBus struct {
	usb      *usr.USB
	tx       *gousb.OutEndpoint
	fw       *gousb.OutEndpoint
	response *gousb.InEndpoint
	rx       *gousb.InEndpoint
}

func newUSBBus(u *usr.USB, receiveOnly bool) (*usbBus, error) {
	b := &usbBus{usb: u}

	if receiveOnly {
		in, out, err := u.BulkEndpoints()
		if err != nil {
			return nil, err
		}
		if len(in) != 2 || len(out) != 6 {
			return nil, fmt.Errorf("mt7601: expected 2 bulk IN and 6 bulk OUT endpoints, got %d/%d", len(in), len(out))
		}
		if b.rx, err = u.In(in[0]); err != nil {
			return nil, err
		}
		if b.response, err = u.In(in[1]); err != nil {
			return nil, err
		}
		b.fw, err = u.Out(out[0]) // MT_EP_OUT_INBAND_CMD
		return b, err
	}

	var outs []int
	var ins []int
	for _, ep := range u.Intf.Setting.Endpoints {
		if ep.TransferType != gousb.TransferTypeBulk {
			continue
		}
		if ep.Direction == gousb.EndpointDirectionIn {
			ins = append(ins, ep.Number)
		} else {
			outs = append(outs, ep.Number)
		}
	}

	if len(ins) == 0 || len(outs) < 2 {
		return nil, fmt.Errorf("mt76: expected at least 1 bulk IN and 2 bulk OUT endpoints, got %d/%d", len(ins), len(outs))
	}

	var err error
	if b.rx, err = u.In(ins[0]); err != nil {
		return nil, err
	}
	if b.tx, err = u.Out(outs[0]); err != nil {
		return nil, err
	}
	// The command/firmware endpoint is the last bulk OUT on these parts.
	if b.fw, err = u.Out(outs[len(outs)-1]); err != nil {
		return nil, err
	}

	return b, nil
}

func (b *usbBus) read(reg uint16) (uint32, error) {
	var buf [4]byte
	if err := b.usb.ControlIn(MTW_READ_REGION_1, 0, reg, buf[:]); err != nil {
		return 0xffffffff, err
	}
	return binary.LittleEndian.Uint32(buf[:]), nil
}

func (b *usbBus) write2(reg, val uint16) error {
	return b.usb.ControlOut(MTW_WRITE_2, val, reg, nil)
}

func (b *usbBus) write(reg uint16, val uint32) error {
	if err := b.write2(reg, uint16(val&0xffff)); err != nil {
		return err
	}
	return b.write2(reg+2, uint16(val>>16))
}

func (b *usbBus) readRegion(reg uint16, buf []byte) error {
	return b.usb.ControlIn(MTW_READ_REGION_1, 0, reg, buf)
}

func (b *usbBus) writeRegion(reg uint16, buf []byte) error {
	return b.usb.ControlOut(0x6 /* MTW_WRITE_REGION_1 */, 0, reg, buf)
}

func (b *usbBus) writeFW(payload []byte) error {
	_, err := b.fw.Write(payload)
	return err
}

// readConfig ports mtw_read_cfg(): the MCU configuration space is a different
// vendor request than the register window.
func (b *usbBus) readConfig(reg uint16) (uint32, error) {
	var buf [4]byte
	if err := b.usb.ControlIn(MTW_READ_CFG, 0, reg, buf[:]); err != nil {
		return 0xffffffff, err
	}
	return binary.LittleEndian.Uint32(buf[:]), nil
}
