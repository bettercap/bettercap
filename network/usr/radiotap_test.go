package usr

import (
	"encoding/binary"
	"testing"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// testBeacon is a minimal 802.11 beacon MPDU (no FCS) from aa:bb:cc:dd:ee:ff.
func testBeacon() []byte {
	frame := make([]byte, 0, 32)
	frame = append(frame, 0x80, 0x00) // beacon
	frame = append(frame, 0x00, 0x00) // duration
	bssid := []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	frame = append(frame, bssid...) // addr1 broadcast is required
	copy(frame[4:], []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	frame = append(frame, bssid...) // addr2
	frame = append(frame, bssid...) // addr3
	frame = append(frame, 0x00, 0x00)
	frame = append(frame, make([]byte, 12)...) // timestamp/interval/capability
	return frame
}

func TestBuildRadiotapIsDecodable(t *testing.T) {
	frame := Frame{
		MPDU:  testBeacon(),
		Freq:  2437,
		RSSI:  -42,
		Rate:  11,
		Noise: -95,
	}

	data := buildRadiotap(frame.MPDU, frame)

	packet := gopacket.NewPacket(data, layers.LinkTypeIEEE80211Radio, gopacket.Default)
	if packet.ErrorLayer() != nil {
		t.Fatalf("packet did not decode: %v", packet.ErrorLayer().Error())
	}

	rt, ok := packet.Layer(layers.LayerTypeRadioTap).(*layers.RadioTap)
	if !ok {
		t.Fatal("no radiotap layer")
	}

	vals := rt.RadioTapValues[0]
	if got := int(vals.ChannelFrequency); got != 2437 {
		t.Errorf("channel frequency = %d, want 2437", got)
	}
	if got := vals.DBMAntennaSignal; got != -42 {
		t.Errorf("dbm signal = %d, want -42", got)
	}
	if got := vals.Rate; got != 11 {
		t.Errorf("rate = %d, want 11", got)
	}

	// The whole point of clearing the FCS flag: gopacket recomputes the
	// CRC and Dot11.ChecksumValid() passes, which is what keeps
	// wifi.skip-broken from dropping every frame.
	dot11, ok := packet.Layer(layers.LayerTypeDot11).(*layers.Dot11)
	if !ok {
		t.Fatal("no dot11 layer")
	}
	if !dot11.ChecksumValid() {
		t.Error("dot11 checksum is not valid: bettercap would skip this frame")
	}
}

func TestBuildRadiotap5GHz(t *testing.T) {
	data := buildRadiotap(testBeacon(), Frame{Freq: 5180, RSSI: -60})
	packet := gopacket.NewPacket(data, layers.LinkTypeIEEE80211Radio, gopacket.Default)
	vals := packet.Layer(layers.LayerTypeRadioTap).(*layers.RadioTap).RadioTapValues[0]

	if int(vals.ChannelFrequency) != 5180 {
		t.Errorf("frequency = %d, want 5180", vals.ChannelFrequency)
	}
	if vals.ChannelFlags&0x80 == 0 {
		t.Error("5GHz channel flag not set")
	}
}

func TestStripRadiotap(t *testing.T) {
	mpdu := testBeacon()

	hdr := make([]byte, 8)
	binary.LittleEndian.PutUint16(hdr[2:4], uint16(len(hdr)))

	got, err := stripRadiotap(append(hdr, mpdu...))
	if err != nil {
		t.Fatalf("stripRadiotap: %v", err)
	}
	if len(got) != len(mpdu) {
		t.Fatalf("length = %d, want %d", len(got), len(mpdu))
	}
	if got[0] != 0x80 {
		t.Errorf("first byte = %#x, want 0x80", got[0])
	}

	if _, err := stripRadiotap(hdr[:4]); err == nil {
		t.Error("a truncated frame should be rejected")
	}
}
