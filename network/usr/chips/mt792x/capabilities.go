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

func capabilityRequest(f Family, seq byte) []byte {
	// The capability command is a legacy 64-byte CE descriptor on Connac2,
	// and a 48-byte unified descriptor with an eight-byte TLV on Connac3.
	size := 64
	d1 := uint32(C2_TXD1_CMD)
	if f == MT7925AU {
		size = 56
		d1 = C3_TXD1_CMD
	}
	b := make([]byte, 4+size+4)
	le := binary.LittleEndian
	le.PutUint32(b, uint32(size))
	d := b[4:]
	le.PutUint32(d, TXD0_BASE|uint32(size))
	le.PutUint32(d[4:], d1)
	le.PutUint16(d[32:], uint16(size-32))
	d[37], d[39] = MCU_PKT_ID, seq
	if f == MT7925AU {
		le.PutUint16(d[34:], MCU_UNI_CMD_CHIP_CONFIG)
		d[43] = 6 // UNI | SET
		le.PutUint16(d[52:], UNI_CHIP_CONFIG_NIC_CAPA)
		le.PutUint16(d[54:], 4)
	} else {
		le.PutUint16(d[34:], MCU_PQ_ID)
		d[36], d[38] = CE_CMD_GET_NIC_CAPAB, 1
	}
	return b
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
	// A previous session can leave sequence-matched acknowledgements in the FIFO.
	buf := make([]byte, 16384)
	for range 8 {
		drain, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
		n, err := read(drain, buf)
		expired := drain.Err()
		cancel()
		if ctx.Err() != nil {
			return Capabilities{}, ctx.Err()
		}
		if expired == context.DeadlineExceeded {
			break
		}
		if err != nil {
			return Capabilities{}, err
		}
		if n == 0 {
			break
		}
	}
	return queryCapabilities(ctx, b.Family, read, write)
}

func queryCapabilities(ctx context.Context, f Family, read, write bulkTransfer) (Capabilities, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	const seq = 1
	request := capabilityRequest(f, seq)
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
		d0 := binary.LittleEndian.Uint32(data)
		size := int(uint16(d0))
		if d0>>27 != PKT_TYPE_RX_EVENT || (d0>>16)&15 == 1 || size < f.eventHeader()+4 || size > n {
			continue
		}
		if data[f.eventHeader()-7] != seq {
			continue
		}
		return parseCapabilities(f, data[:size])
	}
	return Capabilities{}, ctx.Err()
}
