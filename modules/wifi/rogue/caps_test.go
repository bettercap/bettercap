package rogue

import "testing"

func TestRealAPCaps(t *testing.T) {
	// HomeNet's real RSN IE from the air
	ie := []byte{0x30, 0x18, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x01, 0x00, 0x00, 0x0f, 0xac, 0x04, 0x02, 0x00, 0x00, 0x0f, 0xac, 0x02, 0x00, 0x0f, 0xac, 0x06, 0x8c, 0x00}
	caps, ok := rsnIECaps(ie)
	t.Logf("caps=%04x ok=%v", caps, ok)
	if !ok || caps != 0x008c {
		t.Fatalf("got %04x/%v", caps, ok)
	}
	ap := New(testConfig(EncryptionWPA2), nil)
	// the real AP's caps are tracked for the base SSID too (via handleBeacon)
	ap.realCaps["HomeNet"] = 0x008c
	if !ap.PMFCapableESSID("HomeNet") {
		t.Fatal("HomeNet should be PMF-capable")
	}
}
