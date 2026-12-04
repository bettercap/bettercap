package run

import (
	"encoding/binary"
	"hash/crc32"
	"slices"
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

func TestStrongestCalibratedSignal(t *testing.T) {
	d := &Driver{nrxchains: 3, rssi5ghz: [3]int8{8, -5, 0}}
	rxwi := make([]byte, rxwiSize)
	rxwi[8], rxwi[9] = 10, 20
	if got := d.strongestSignal(rxwi, 1); got != -22 {
		t.Errorf("2.4 GHz: %d dBm, want -22", got)
	}
	if got := d.strongestSignal(rxwi, 36); got != -27 {
		t.Errorf("5 GHz: %d dBm, want -27", got)
	}
	clear(rxwi)
	if got := d.strongestSignal(rxwi, 36); got != -128 {
		t.Errorf("missing samples reported as %d dBm", got)
	}
}

func TestTuningTableBounds(t *testing.T) {
	d := &Driver{macVer: 0x3572, rfRev: rt3070RF3052}
	for _, ch := range []int{184, 188, 216} {
		if slices.Contains(d.supportedChannels(), ch) || d.SetChannel(ch, false) == nil {
			t.Errorf("accepted unsupported channel %d", ch)
		}
	}
}
