package usr

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// BulkEndpoints returns endpoint numbers for the claimed alternate setting in USB descriptor order.
// Several chips assign packet and firmware queues by position rather than address.
func (u *USB) BulkEndpoints() (in, out []int, err error) {
	if u == nil || u.Intf == nil || u.Dev == nil {
		return nil, nil, errors.New("USB needs a claimed WLAN interface")
	}
	active, err := u.Dev.ActiveConfigNum()
	if err != nil {
		return nil, nil, err
	}
	get := func(index int, b []byte) error {
		n, e := u.Dev.Control(0x80, 6, 0x0200|uint16(index), 0, b)
		if e == nil && n != len(b) {
			e = io.ErrUnexpectedEOF
		}
		return e
	}
	for i := 0; i < len(u.Dev.Desc.Configs); i++ {
		var header [9]byte
		if err = get(i, header[:]); err != nil {
			return nil, nil, err
		}
		n := int(binary.LittleEndian.Uint16(header[2:]))
		if header[0] < 9 || header[1] != 2 || n < int(header[0]) {
			return nil, nil, errors.New("invalid USB configuration descriptor")
		}
		if int(header[5]) != active {
			continue
		}
		desc := make([]byte, n)
		if err = get(i, desc); err != nil {
			return nil, nil, err
		}
		return bulkPipes(desc, u.Intf.Setting.Number, u.Intf.Setting.Alternate)
	}
	return nil, nil, fmt.Errorf("active USB configuration %d missing", active)
}

func bulkPipes(desc []byte, iface, alt int) (in, out []int, err error) {
	selected := false
	for len(desc) > 0 {
		if len(desc) < 2 || int(desc[0]) > len(desc) || desc[0] < 2 {
			return nil, nil, errors.New("truncated USB descriptor")
		}
		d := desc[:int(desc[0])]
		desc = desc[len(d):]
		switch d[1] {
		case 4:
			if len(d) < 9 {
				return nil, nil, errors.New("short USB interface descriptor")
			}
			selected = int(d[2]) == iface && int(d[3]) == alt
		case 5:
			if len(d) < 7 {
				return nil, nil, errors.New("short USB endpoint descriptor")
			}
			if !selected || d[3]&3 != 2 {
				continue
			}
			num := int(d[2] & 15)
			if d[2]&0x80 != 0 {
				in = append(in, num)
			} else {
				out = append(out, num)
			}
		}
	}
	return in, out, nil
}
