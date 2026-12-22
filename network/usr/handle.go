package usr

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"

	"github.com/bettercap/bettercap/v2/network"
)

// handle adapts a userland driver to network.Handle, the same interface
// *pcap.Handle implements, so gopacket.NewPacketSource and the wifi module's
// WritePacketData path work unchanged.
type handle struct {
	drv     Driver
	frames  <-chan Frame
	samples chan Frame

	closed    chan struct{}
	closeOnce sync.Once

	reads  atomic.Uint64
	writes atomic.Uint64
	errors atomic.Uint64
}

func newHandle(drv Driver) *handle {
	return &handle{
		drv:     drv,
		frames:  drv.Frames(),
		samples: make(chan Frame),
		closed:  make(chan struct{}),
	}
}

func (h *handle) ReadPacketData() ([]byte, gopacket.CaptureInfo, error) {
	select {
	case frame, ok := <-h.frames:
		if !ok {
			h.Close()
			return nil, gopacket.CaptureInfo{}, io.EOF
		}
		data := buildRadiotap(frame.MPDU, frame)
		frame.Timestamp = time.Now()
		// A waiting operator gets the same capture as recon. Never hold up
		// the capture loop or accumulate packets between read requests.
		select {
		case h.samples <- frame:
		default:
		}
		h.reads.Add(1)
		return data, captureInfo(frame.Timestamp, len(data)), nil
	case <-h.closed:
		return nil, gopacket.CaptureInfo{}, io.EOF
	}
}

// NextFrame observes one frame from the running packet reader.
func (h *handle) NextFrame(ctx context.Context) (Frame, error) {
	select {
	case frame := <-h.samples:
		return frame, nil
	case <-ctx.Done():
		return Frame{}, ctx.Err()
	case <-h.closed:
		return Frame{}, io.EOF
	}
}

// WritePacketData takes what the wifi module serialized, which is a radiotap
// header (empty, from packets.emptyRadioTap) followed by the 802.11 frame, and
// hands the bare MPDU to the chip.
func (h *handle) WritePacketData(data []byte) error {
	select {
	case <-h.closed:
		return io.EOF
	default:
	}

	mpdu, err := stripRadiotap(data)
	if err != nil {
		h.errors.Add(1)
		return err
	}

	if err := h.drv.InjectFrame(mpdu); err != nil {
		h.errors.Add(1)
		return err
	}

	h.writes.Add(1)
	return nil
}

func (h *handle) LinkType() layers.LinkType { return radiotapLinkType }

func (h *handle) Close() {
	h.closeOnce.Do(func() { close(h.closed) })
}

// stripRadiotap removes the radiotap header from a serialized frame and
// validates that what is left looks like an 802.11 frame.
func stripRadiotap(data []byte) ([]byte, error) {
	if len(data) >= 4 && data[0] == 0 {
		hdrLen := int(binary.LittleEndian.Uint16(data[2:4]))
		if hdrLen > 0 && hdrLen < len(data) {
			data = data[hdrLen:]
		}
	}

	if len(data) < 10 {
		return nil, errors.New("frame too short to be 802.11")
	}

	return data, nil
}

var _ network.Handle = (*handle)(nil)
