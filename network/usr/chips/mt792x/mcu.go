package mt792x

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"time"
)

type command struct {
	id      uint32
	payload []byte
}

const (
	unified = 1 << 17
	offload = 1 << 18
)

func capabilityCommand(f Family) command {
	if f == MT7925AU {
		return command{unified | MCU_UNI_CMD_CHIP_CONFIG, []byte{0, 0, 0, 0, UNI_CHIP_CONFIG_NIC_CAPA, 0, 4, 0}}
	}
	return command{offload | CE_CMD_GET_NIC_CAPAB, nil}
}

// An MCU message has an SDIO length, a legacy or unified command descriptor,
// a payload and at least four bytes of USB tail padding.
func (c command) wire(f Family, seq byte) []byte {
	h := 64
	if c.id&unified != 0 {
		h = 48
	}
	size := h + len(c.payload)
	b := make([]byte, 4+((size+3)&^3)+4)
	d := b[4:]
	le := binary.LittleEndian
	le.PutUint32(b, uint32(size))
	le.PutUint32(d, TXD0_BASE|uint32(size))
	d1 := uint32(C2_TXD1_CMD)
	if f == MT7925AU {
		d1 = C3_TXD1_CMD
	}
	le.PutUint32(d[4:], d1)
	le.PutUint16(d[32:], uint16(size-32))
	d[37], d[39] = MCU_PKT_ID, seq
	if c.id&unified != 0 {
		le.PutUint16(d[34:], uint16(byte(c.id)))
		d[43] = 7 // ACK | UNI | SET
		if f == MT7925AU && byte(c.id) == MCU_UNI_CMD_CHIP_CONFIG {
			d[43] &^= 1
		}
	} else {
		le.PutUint16(d[34:], MCU_PQ_ID)
		d[36], d[38] = byte(c.id), 3
		if c.id&offload != 0 {
			d[38] = 1
		}
		if ext := byte(c.id >> 8); ext != 0 {
			d[38], d[41], d[43] = 1, ext, 1
		}
	}
	copy(d[h:], c.payload)
	return b
}

func eventBytes(f Family, data []byte) []byte {
	if len(data) < 4 {
		return nil
	}
	d0 := binary.LittleEndian.Uint32(data)
	size := int(uint16(d0))
	if d0>>27 != PKT_TYPE_RX_EVENT || d0>>16&15 == 1 || size < f.eventHeader() || size > len(data) {
		return nil
	}
	return data[:size]
}

func writeFull(ctx context.Context, out bulkTransfer, b []byte) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	n, err := out(ctx, b)
	if err == nil && n != len(b) {
		return io.ErrShortWrite
	}
	return err
}

type replyWaiter struct {
	seq, eid  byte
	commandID uint32
	data      chan []byte
}

// One reader owns EP 0x84 throughout download. An in-flight read lets the
// hardware drain its RX FIFO while the firmware endpoint is busy.
type mcu struct {
	f       Family
	write   bulkTransfer
	seq     byte
	pending atomic.Pointer[replyWaiter]
	done    chan struct{}
	stop    context.CancelFunc
	readErr error // published by closing done
}

func startMCU(parent context.Context, f Family, read, write bulkTransfer, receive func([]byte)) *mcu {
	ctx, cancel := context.WithCancel(parent)
	m := &mcu{f: f, write: write, done: make(chan struct{}), stop: cancel}
	go func() {
		defer close(m.done)
		buf := make([]byte, 16384)
		for {
			n, err := read(ctx, buf)
			if ctx.Err() != nil {
				m.readErr = ctx.Err()
				return
			}
			if err != nil {
				m.readErr = err
				return
			}
			if n < 0 || n > len(buf) {
				m.readErr = errors.New("invalid MT792x USB read length")
				return
			}
			if event := eventBytes(f, buf[:n]); event != nil {
				pos := f.eventHeader() - 8
				req := m.pending.Load()
				if req != nil && event[pos+1] == req.seq && (req.eid == 0 || event[pos] == req.eid) {
					body := event[f.eventHeader():]
					if req.commandID&unified != 0 && req.commandID != unified|MCU_UNI_CMD_CHIP_CONFIG && event[pos] == 1 && len(body) >= 8 && body[0] != byte(req.commandID) {
						continue
					}
					select {
					case req.data <- bytes.Clone(event):
					default:
					}
				}
			} else if receive != nil && n != 0 {
				receive(buf[:n])
			}
		}
	}()
	return m
}

func (m *mcu) close() { m.stop(); <-m.done }

// Called by the owner under serialized command access. A device can return
// unsolicited events or delayed acknowledgements for earlier commands.
func (m *mcu) send(ctx context.Context, c command, wait bool, eid byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	select {
	case <-m.done:
		return nil, m.readErr
	default:
	}
	m.seq = m.seq%15 + 1
	var req *replyWaiter
	if wait {
		req = &replyWaiter{m.seq, eid, c.id, make(chan []byte, 1)}
		m.pending.Store(req)
		defer m.pending.Store(nil)
	}
	if err := writeFull(ctx, m.write, c.wire(m.f, m.seq)); err != nil {
		return nil, fmt.Errorf("MCU command %#x: %w", c.id, err)
	}
	if !wait {
		return nil, nil
	}
	for {
		select {
		case data := <-req.data:
			// Unified result events carry a command ID and completion status.
			// Capability queries instead carry a variable-length TLV report.
			if c.id&unified != 0 && c.id != unified|MCU_UNI_CMD_CHIP_CONFIG && data[m.f.eventHeader()-8] == 1 {
				body := data[m.f.eventHeader():]
				if len(body) < 8 {
					return nil, fmt.Errorf("MCU command %#x: short result", c.id)
				}
				if body[0] != byte(c.id) {
					continue
				}
				if status := binary.LittleEndian.Uint32(body[4:]); status != 0 {
					return nil, fmt.Errorf("MCU command %#x: firmware status %#x", c.id, status)
				}
			}
			return data, nil
		case <-m.done:
			return nil, m.readErr
		case <-ctx.Done():
			return nil, fmt.Errorf("MCU command %#x sequence %d: %w", c.id, m.seq, ctx.Err())
		}
	}
}

func words32(v ...uint32) []byte {
	data := make([]byte, 0, 4*len(v))
	for _, w := range v {
		data = binary.LittleEndian.AppendUint32(data, w)
	}
	return data
}
