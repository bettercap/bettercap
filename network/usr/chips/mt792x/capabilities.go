package mt792x

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func (f Family) eventHeader() int {
	if f == MT7925AU {
		return C3_MT7925_RXD_HDR_SIZE
	}
	return 36
}

func capabilityTLV(f Family, b []byte) (tag uint32, data, rest []byte, ok bool) {
	le := binary.LittleEndian
	if f == MT7925AU {
		if len(b) < 4 {
			return
		}
		size := int(le.Uint16(b[2:]))
		if size < 4 || size > len(b) {
			return
		}
		return uint32(le.Uint16(b)), b[4:size], b[size:], true
	}
	if len(b) < 8 {
		return
	}
	size := le.Uint32(b[4:])
	if uint64(size) > uint64(len(b)-8) {
		return
	}
	return le.Uint32(b), b[8 : 8+int(size)], b[8+int(size):], true
}

func parseCapabilities(f Family, event []byte) (Capabilities, error) {
	off := f.eventHeader()
	if len(event) < off+4 {
		return Capabilities{}, io.ErrUnexpectedEOF
	}
	count := binary.LittleEndian.Uint16(event[off:])
	b := event[off+4:]
	c := Capabilities{}
	for range count {
		tag, data, next, ok := capabilityTLV(f, b)
		if !ok {
			return Capabilities{}, fmt.Errorf("%s: malformed NIC capability TLV", f)
		}
		b = next
		switch tag {
		case MT_NIC_CAP_MAC_ADDR:
			if len(data) < 6 || data[0]&1 != 0 || bytes.Equal(data[:6], make([]byte, 6)) {
				return Capabilities{}, fmt.Errorf("%s: invalid factory MAC", f)
			}
			c.MAC = net.HardwareAddr(bytes.Clone(data[:6]))
		case MT_NIC_CAP_PHY:
			if len(data) < 11 || data[4] < 1 || data[4] > 4 {
				return Capabilities{}, fmt.Errorf("%s: invalid PHY capabilities", f)
			}
			c.AntennaMask = (1 << data[4]) - 1
			c.Band2GHz, c.Band5GHz = data[10]&1 != 0, data[10]&2 != 0
		case MT_NIC_CAP_6G:
			if len(data) < 1 {
				return Capabilities{}, io.ErrUnexpectedEOF
			}
			c.Band6GHz = data[0] != 0
		}
	}
	if c.MAC == nil || c.AntennaMask == 0 {
		return Capabilities{}, fmt.Errorf("%s: incomplete NIC capability response", f)
	}
	return c, nil
}

// QueryCapabilities reads factory settings from running firmware on the claimed WLAN interface.
func QueryCapabilities(ctx context.Context, u *usr.USB, b Board) (Capabilities, error) {
	if b.PowerState != MT_TOP_MISC2_FW_N9_RDY {
		return Capabilities{}, errors.New("MT792x firmware is not ready")
	}
	read, write, err := receiverEndpoints(u)
	if err != nil {
		return Capabilities{}, err
	}
	if err := drain(ctx, read); err != nil {
		return Capabilities{}, err
	}
	return queryCapabilities(ctx, b.Family, read, write)
}

func drain(ctx context.Context, read bulkTransfer) error {
	// A previous session can leave sequence-matched acknowledgements in the FIFO.
	buf := make([]byte, 16384)
	for range 8 {
		drain, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
		n, err := read(drain, buf)
		expired := drain.Err()
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if expired == context.DeadlineExceeded {
			break
		}
		if err != nil {
			return err
		}
		if n == 0 {
			break
		}
	}
	return nil
}

func queryCapabilities(ctx context.Context, f Family, read, write bulkTransfer) (Capabilities, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	const seq = 1
	request := capabilityCommand(f).wire(f, seq)
	n, err := write(ctx, request)
	if err != nil {
		return Capabilities{}, err
	}
	if n != len(request) {
		return Capabilities{}, io.ErrShortWrite
	}
	buf := make([]byte, 16384)
	for ctx.Err() == nil {
		n, err = read(ctx, buf)
		if err != nil {
			return Capabilities{}, err
		}
		if n < 4 || n > len(buf) {
			continue
		}
		data := buf[:n]
		data = eventBytes(f, data)
		if data == nil {
			continue
		}
		if data[f.eventHeader()-7] != seq {
			continue
		}
		return parseCapabilities(f, data)
	}
	return Capabilities{}, ctx.Err()
}
