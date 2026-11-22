package rtw89

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type readUSB func(context.Context, []byte) (int, error)

// One reader owns the bulk IN pipe. Firmware calibration reports share this
// pipe with monitor frames and must remain readable while a tune is in progress.
type stream struct {
	cancel  context.CancelFunc
	done    chan struct{}
	frames  chan usr.Frame
	channel atomic.Pointer[channel20]
	mu      sync.Mutex
	report  chan byte
	err     error // published when done closes
}

func startStream(ctx context.Context, read readUSB) *stream {
	ctx, cancel := context.WithCancel(ctx)
	s := &stream{cancel: cancel, done: make(chan struct{}), frames: make(chan usr.Frame, 64)}
	go func() {
		defer close(s.done)
		defer close(s.frames)
		buf := make([]byte, 20480)
		for {
			current := s.channel.Load()
			n, err := read(ctx, buf)
			if err == nil {
				err = ctx.Err()
			}
			if err != nil {
				s.err = err
				return
			}
			for v := range records(buf[:n]) {
				if v.kind == 10 {
					if len(v.payload) >= 9 && binary.LittleEndian.Uint32(v.payload)&0xffff == 2|9<<2 {
						s.mu.Lock()
						if s.report != nil {
							select {
							case s.report <- v.payload[8]:
							default:
							}
						}
						s.mu.Unlock()
					}
				} else if current != nil && current == s.channel.Load() {
					frame := usr.Frame{MPDU: bytes.Clone(v.payload), RSSI: v.rssi, Freq: int(current.frequency), BadFCS: v.badFCS}
					select {
					case s.frames <- frame:
					default:
					}
				}
			}
		}
	}()
	return s
}

func (s *stream) stop() { s.cancel(); <-s.done }

func (s *stream) await(h *firmwareCommands, function byte, payload []byte, timeout time.Duration) {
	r := h.r
	if r.err != nil {
		return
	}
	report := make(chan byte, 1)
	s.mu.Lock()
	s.report = report
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.report = nil; s.mu.Unlock() }()
	h.send(H2C_CAT_OUTSRC, H2C_CL_OUTSRC_RF_FW_RFK, function, 0, payload)
	if r.err != nil {
		return
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case state := <-report:
		if state != 1 {
			r.err = fmt.Errorf("RTL8922AU calibration %d failed (state %d)", function, state)
		}
	case <-r.ctx.Done():
		r.err = r.ctx.Err()
	case <-s.done:
		r.err = errors.Join(errors.New("RTL8922AU receiver disconnected during calibration"), s.err)
	case <-timer.C:
		r.err = fmt.Errorf("RTL8922AU calibration %d timed out", function)
	}
}
