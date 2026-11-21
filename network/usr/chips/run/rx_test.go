package run

import (
	"encoding/binary"
	"hash/crc32"
	"testing"
)

func testBeacon() []byte {
	frame := make([]byte, 0, 32)
	frame = append(frame, 0x80, 0x00, 0x00, 0x00)
	frame = append(frame, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}...) // addr1
	frame = append(frame, []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}...) // addr2
	frame = append(frame, []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}...) // addr3
	frame = append(frame, 0x00, 0x00)
	frame = append(frame, make([]byte, 12)...)
	return frame
}

func TestSplitFCS(t *testing.T) {
	mpdu := testBeacon()
	fcs := crc32.ChecksumIEEE(mpdu)

	withFCS := append([]byte{}, mpdu...)
	var trailer [4]byte
	binary.LittleEndian.PutUint32(trailer[:], fcs)
	withFCS = append(withFCS, trailer[:]...)

	body, got, ok := splitFCS(withFCS)
	if !ok {
		t.Fatal("valid FCS was not recognized")
	}
	if got != fcs {
		t.Errorf("fcs = %#x, want %#x", got, fcs)
	}
	if len(body) != len(mpdu) {
		t.Errorf("body length = %d, want %d", len(body), len(mpdu))
	}

	if _, _, ok := splitFCS(mpdu); ok {
		t.Error("a frame without FCS was stripped")
	}
}

func TestPHYToRate(t *testing.T) {
	rxwi := make([]byte, rxwiSize)

	binary.LittleEndian.PutUint16(rxwi[6:8], RT2860_PHY_CCK|2) // CCK 5.5Mbps
	if got := phyToRate(rxwi); got != 11 {
		t.Errorf("CCK rate = %d, want 11", got)
	}

	binary.LittleEndian.PutUint16(rxwi[6:8], RT2860_PHY_OFDM|4) // OFDM 48Mbps
	if got := phyToRate(rxwi); got != 48 {
		t.Errorf("OFDM rate = %d, want 48", got)
	}
}

func TestMaxRSSIChain(t *testing.T) {
	d := &Driver{nrxchains: 2}
	rxwi := make([]byte, rxwiSize)
	rxwi[8] = 10
	rxwi[9] = 30

	if got := d.maxRSSIChain(rxwi); got != 1 {
		t.Errorf("chain = %d, want 1", got)
	}
}
