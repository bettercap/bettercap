package ar9271

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"sync"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	transferSize = 16384
	streamTag    = 0x4e00
	rxEndpoint   = 3 // RX_ENDPOINT_ID is fixed in the target firmware, independently of service assignments.
	rxStatusSize = 40
)

// Receiver reads complete MPDUs on one tuned channel.
type Receiver struct {
	closeOnce sync.Once
	closeErr  error
	stop      func() error
	read      func(context.Context, []byte) (int, error)
	frequency int
	stream    rxStream
}

// OpenReceiver reads the live synthesizer and filter state before claiming the
// bulk stream. The caller owns the claimed USB interface for the receiver's lifetime.
func OpenReceiver(ctx context.Context, u *usr.USB) (*Receiver, error) {
	c, err := openControl(u)
	if err != nil {
		return nil, err
	}
	c.endpoint = 1
	values, err := c.readRegs(ctx, []uint32{ar_phy_synth_control, ar_rx_filter, ar_diag_sw})
	if err != nil {
		return nil, err
	}
	if values[1]&ath9k_rx_filter_prom == 0 || values[2]&(ar_diag_rx_dis|ar_diag_rx_abort) != 0 {
		return nil, errors.New("AR9271 monitor receiver is disabled")
	}
	freq, err := synthFrequency(values[0])
	if err != nil {
		return nil, err
	}
	in, err := u.In(usb_wlan_rx_pipe)
	if err != nil {
		return nil, err
	}
	return &Receiver{read: in.ReadContext, frequency: freq}, nil
}

// Close releases the receive stream after Run finishes. A sampled pre-existing monitor stays active.
func (r *Receiver) Close() error {
	r.closeOnce.Do(func() {
		if r.stop != nil {
			r.closeErr = r.stop()
		}
	})
	return r.closeErr
}

func synthFrequency(value uint32) (int, error) {
	// AR9271 uses the fractional 2 GHz synthesizer for all fourteen primary channels.
	for ch := 1; ch <= 14; ch++ {
		freq := usr.ChannelFreq(ch)
		if value&0x3fffffff == synthControl(freq) {
			return freq, nil
		}
	}
	return 0, fmt.Errorf("unrecognized AR9271 synthesizer value %#08x", value)
}

// Run delivers owned MPDUs until cancellation or a USB transfer error. Only one
// goroutine may read a receiver at a time.
func (r *Receiver) Run(ctx context.Context, emit func(usr.Frame)) error {
	buf := make([]byte, transferSize)
	for ctx.Err() == nil {
		n, err := r.read(ctx, buf)
		if n > 0 {
			r.stream.decode(buf[:n], r.frequency, emit)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return fmt.Errorf("AR9271 bulk RX: %w", err)
		}
	}
	return ctx.Err()
}

type rxStream struct {
	pending []byte
	padding int
}

func (s *rxStream) decode(chunk []byte, freq int, emit func(usr.Frame)) {
	owned := len(s.pending) != 0
	if owned {
		chunk = append(s.pending, chunk...)
		s.pending = nil
	}
	for len(chunk) > 0 {
		skip := min(s.padding, len(chunk))
		chunk = chunk[skip:]
		s.padding -= skip
		if len(chunk) < 4 {
			break
		}
		length := int(binary.LittleEndian.Uint16(chunk))
		if binary.LittleEndian.Uint16(chunk[2:]) != streamTag || length < 8 || length > 2*transferSize {
			return // Resynchronize at the next USB transfer boundary.
		}
		end := 4 + length
		if len(chunk) < end {
			break
		}
		if frame, ok := decodeRX(chunk[4:end], freq); ok {
			emit(frame)
		}
		chunk = chunk[end:]
		s.padding = (-length) & 3
	}
	if len(chunk) > 0 {
		if owned {
			s.pending = chunk
		} else {
			s.pending = bytes.Clone(chunk)
		}
	}
}

func decodeRX(wire []byte, freq int) (usr.Frame, bool) {
	ep, status, err := htcPayload(wire)
	if err != nil || ep != rxEndpoint || int(be.Uint16(wire[2:])) != len(wire)-8 || len(status) < rxStatusSize {
		return usr.Frame{}, false
	}
	data := status[rxStatusSize:]
	if int(be.Uint16(status[8:])) != len(data) || len(data) < 14 || status[10]&(0x01|0x02|0x04|0x40) != 0 || status[22] != 0 {
		return usr.Frame{}, false
	}
	if key := status[19]; key >= 128 && key != 0xff {
		return usr.Frame{}, false
	}
	mpdu := data[:len(data)-4] // FCS
	// The MAC pads a data header to a word boundary when it has a payload.
	// Normalize that padding here so both radiotap and raw reads see an ordinary MPDU.
	frameType := (mpdu[0] >> 2) & 3
	header := 24
	if frameType == 2 && mpdu[1]&3 == 3 {
		header += 6
	}
	if frameType == 2 && mpdu[0]&0x80 != 0 {
		header += 2
		if mpdu[1]&0x80 != 0 {
			header += 4
		}
	}
	if (frameType == 0 || frameType == 2) && len(mpdu) < header {
		return usr.Frame{}, false
	}
	if frameType == 2 && header%4 == 2 && len(mpdu) >= header+2 {
		b := make([]byte, len(mpdu)-2)
		copy(b, mpdu[:header])
		copy(b[header:], mpdu[header+2:])
		mpdu = b
	} else {
		mpdu = bytes.Clone(mpdu)
	}
	noise := int8(-95)
	signal := noise
	if rssi := int8(status[12]); rssi > 0 {
		signal += rssi
	}
	rate, short := legacyRate(status[20])
	return usr.Frame{MPDU: mpdu, Freq: freq, Noise: noise, RSSI: signal, Rate: rate, ShortPreamble: short}, true
}

func legacyRate(code byte) (byte, bool) {
	switch code {
	case 0x1b:
		return 2, false
	case 0x1a, 0x1e:
		return 4, code == 0x1e
	case 0x19, 0x1d:
		return 11, code == 0x1d
	case 0x18, 0x1c:
		return 22, code == 0x1c
	case 0xb:
		return 12, false
	case 0xf:
		return 18, false
	case 0xa:
		return 24, false
	case 0xe:
		return 36, false
	case 0x9:
		return 48, false
	case 0xd:
		return 72, false
	case 0x8:
		return 96, false
	case 0xc:
		return 108, false
	default:
		return 0, false
	}
}
