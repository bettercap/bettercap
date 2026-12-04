package rtw89

import (
	"encoding/binary"
	"iter"
)

// The firmware uses the H2C USB queue for both its command header and sections.
// A packet ending on a 512-byte boundary receives four bytes of USB padding.
func firmwarePacket(payload []byte, kind uint32) []byte {
	n := len(payload)
	if (H2C_DESC_SIZE+n)%512 == 0 {
		n += RTW89_USB_MOD512_PADDING
	}
	pkt := make([]byte, H2C_DESC_SIZE+n)
	binary.LittleEndian.PutUint32(pkt, uint32(n)|kind<<BE_RXD_RPKT_TYPE_SHIFT)
	copy(pkt[H2C_DESC_SIZE:], payload)
	return pkt
}

func (s suit) packets() iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		hdr := make([]byte, H2C_HEADER_LEN+len(s.header))
		binary.LittleEndian.PutUint32(hdr, H2C_HDR_CAT_MAC|H2C_CL_MAC_FWDL<<H2C_HDR_CLASS_SHIFT)
		binary.LittleEndian.PutUint32(hdr[4:], uint32(len(hdr)))
		copy(hdr[H2C_HEADER_LEN:], s.header)
		if !yield(firmwarePacket(hdr, RTW89_CORE_RX_TYPE_H2C)) {
			return
		}
		for _, sec := range s.sections {
			for len(sec) > 0 {
				n := min(s.part, len(sec))
				if !yield(firmwarePacket(sec[:n], RTW89_CORE_RX_TYPE_FWDL)) {
					return
				}
				sec = sec[n:]
			}
		}
	}
}
