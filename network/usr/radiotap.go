package usr

import (
	"encoding/binary"
	"time"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// radiotap field indices, see the radiotap specification. We only emit the
// handful of fields bettercap actually reads (channel + signal) plus rate and
// flags, which keeps the synthesized header small and stable.
const (
	rtFlags    = 1 << 1
	rtRate     = 1 << 2
	rtChannel  = 1 << 3
	rtSignal   = 1 << 5
	rtNoise    = 1 << 6
	rtPresent  = rtFlags | rtRate | rtChannel | rtSignal | rtNoise
	rtHdrLen   = 8 + 1 + 1 + 4 + 1 + 1 // version/pad/len/present + fields
	chanFlag2G = 0x0010 | 0x0020 | 0x0040
	chanFlag5G = 0x0020 | 0x0080
	flagShortP = 0x02
	flagL2Pad  = 0x20
	flagBadFCS = 0x40
)

// buildRadiotap prepends a radiotap header to an MPDU.
//
// This is the whole trick that makes a userland driver a drop-in replacement:
// gopacket's radiotap decoder sees the FCS flag clear and appends a computed
// CRC32, so Dot11.ChecksumValid() passes and wifi.skip-broken keeps working,
// exactly as with a libpcap capture from a kernel driver.
func buildRadiotap(mpdu []byte, frame Frame) []byte {
	out := make([]byte, rtHdrLen+len(mpdu))

	out[0] = 0 // version
	out[1] = 0 // pad
	binary.LittleEndian.PutUint16(out[2:4], uint16(rtHdrLen))
	binary.LittleEndian.PutUint32(out[4:8], rtPresent)

	flags := uint8(0)
	if frame.ShortPreamble {
		flags |= flagShortP
	}
	if frame.L2Pad {
		flags |= flagL2Pad
	}
	if frame.BadFCS {
		flags |= flagBadFCS
	}

	off := 8
	out[off] = flags
	off++
	out[off] = frame.Rate
	off++

	freq := frame.Freq
	if freq == 0 {
		freq = 2412
	}
	chFlags := uint16(chanFlag2G)
	if freq > 2484 {
		chFlags = chanFlag5G
	}
	binary.LittleEndian.PutUint16(out[off:], uint16(freq))
	binary.LittleEndian.PutUint16(out[off+2:], chFlags)
	off += 4

	out[off] = uint8(frame.RSSI)
	off++
	out[off] = uint8(frame.Noise)

	copy(out[rtHdrLen:], mpdu)
	return out
}

func captureInfo(now time.Time, n int) gopacket.CaptureInfo {
	return gopacket.CaptureInfo{
		Timestamp:     now,
		CaptureLength: n,
		Length:        n,
	}
}

// radiotapLinkType is what the synthesized frames are tagged as.
const radiotapLinkType = layers.LinkTypeIEEE80211Radio
