package wpa

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"math/big"
	"testing"
)

func testHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestMTKStream(t *testing.T) {
	stream, _ := MTKStreamFrom(0x12345678, 64)
	want := testHex(t, "12d0569430fd13d35752ab38c5454bce1ea40bdbf44c85835dfcf5bb9a638d83a37e0832d9f84a7ae4ad499bfcbe6a3257effeb2c96f09e57a4bbf5f6a75d495")
	if !bytes.Equal(stream, want) {
		t.Fatalf("stream mismatch: got %x", stream)
	}
}

func TestMTKGenRandom(t *testing.T) {
	mac := testHex(t, "001122334455")
	cases := []struct {
		tick uint64
		slip int
		want string
	}{
		{0x1000, -1, "aa21017c0dedc443afcbb95595795b0fd932f41fa4cd0170034dc13140ee740f"},
		{0x1000, 5, "b6d6ad79d5bcca1f5a1d8e767860155ea012c3bcdb0504df985e86d2cb116b0a"},
		{0xffffffffffffffff, -1, "238fb82bc44f2b2d21920360e8f6ca90d87e93b5bb0126eaa154b9e5898cc34b"},
	}
	for _, tc := range cases {
		got := MTKGenRandom(mac, tc.tick, tc.slip, 64)
		if !bytes.Equal(got[:], testHex(t, tc.want)) {
			t.Fatalf("tick %x slip %d: got %x, want %s", tc.tick, tc.slip, got, tc.want)
		}
	}
	slips := mtkGenSlips(mac, 0x1000, 64)
	if !bytes.Equal(slips[5][:], testHex(t, cases[1].want)) {
		t.Fatalf("slip 5 mismatch: %x", slips[5])
	}
}

func TestMTKSearchState(t *testing.T) {
	scalar, ok := new(big.Int).SetString("852b073077ff9a40394bac1b748b163ab13ea3d47a44cbaa5f3c4ecad61edf85", 16)
	if !ok {
		t.Fatal("bad scalar")
	}
	found := MTKSearchState(scalar, 2, 0x00abcdef+1, false, nil)
	if len(found) != 1 || found[0] != 0x00fe2b18 {
		t.Fatalf("got states %x, want 00fe2b18", found)
	}
}

func mtkAuthFrame(addr1, addr2, addr3 []byte, seq, status uint16, body []byte) []byte {
	out := make([]byte, 0, 30+len(body))
	out = append(out, 0xb0, 0x00, 0, 0)
	out = append(out, addr1...)
	out = append(out, addr2...)
	out = append(out, addr3...)
	out = append(out, 0, 0)
	out = binary.LittleEndian.AppendUint16(out, 3)
	out = binary.LittleEndian.AppendUint16(out, seq)
	out = binary.LittleEndian.AppendUint16(out, status)
	out = append(out, body...)
	return out
}

func TestMTKDerivePMKFromCapture(t *testing.T) {
	bssid := testHex(t, "001122334455")
	sta := testHex(t, "66778899aabb")
	apScalar := testHex(t, "0c328cf4d01511197595a328508dab38bdfae693bfcfb6849280bda9bc2e3e6b")
	apElem := testHex(t, "67d17a792efe2f851dcfa58447c1ec260dbcedfa9f2197238cc84c053107fc47de3a6cba0a1313e575d3c62e53bb7fc66d5700eb741ae9dbad6fff59385e9e97")
	stScalar := testHex(t, "0000000000000000000000000000000000000000000000000123456789abcdef")
	stElem := testHex(t, "e13800beaf6a7dede4dddf874e4adcc271bf069e8cfc2c5ef989084bec33b260165724349a377da36e357a79cf733cd24ce12981bd9a19675b08b1d36ed56801")
	stConfirm := testHex(t, "010013aea63cede8364c46377cdbd27bf483bc1a951f1278da823276ce54e8c2375d")
	apConfirm := testHex(t, "0200a13b92583ff31e09c9cfcda23cc52cac4913d1b20becf4f62efcb59526608fd1")

	mkBody := func(group uint16, scalar, elem []byte) []byte {
		out := binary.LittleEndian.AppendUint16(nil, group)
		out = append(out, scalar...)
		return append(out, elem...)
	}
	apBody := mkBody(19, apScalar, apElem)
	stBody := mkBody(19, stScalar, stElem)

	cap := &MTKSAECapture{}
	cap.AddFrame(mtkAuthFrame(sta, bssid, bssid, 1, 0, apBody), bssid, 1)
	cap.AddFrame(mtkAuthFrame(bssid, sta, bssid, 1, 0, stBody), bssid, 2)
	cap.AddFrame(mtkAuthFrame(bssid, sta, bssid, 2, 0, stConfirm), bssid, 3)
	cap.AddFrame(mtkAuthFrame(sta, bssid, bssid, 2, 0, apConfirm), bssid, 4)

	res, err := MTKDerivePMKFromCapture(0x00abcdef, cap)
	if err != nil {
		t.Fatal(err)
	}
	if !res.ScalarMatch {
		t.Fatal("scalar did not match")
	}
	if !res.ConfirmChecked || !res.ConfirmMatch {
		t.Fatalf("confirm did not match (checked=%v source=%s)", res.ConfirmChecked, res.ConfirmSource)
	}
	if got, want := hex.EncodeToString(res.PMK), "fa6a7e1be1e27272931f833c43d7a8e547261c7e8f47d17788cac174f5db2f80"; got != want {
		t.Fatalf("pmk got %s want %s", got, want)
	}
	if got, want := hex.EncodeToString(res.KCK), "8df559e9611fe277a4bf15ddffb566f4cc104f56c96e235bf124cb5cfef36851"; got != want {
		t.Fatalf("kck got %s want %s", got, want)
	}

	cap2 := &MTKSAECapture{}
	cap2.AddFrame(mtkAuthFrame(sta, bssid, bssid, 1, 0, apBody), bssid, 1)
	cap2.AddFrame(mtkAuthFrame(bssid, sta, bssid, 1, 0, stBody), bssid, 2)
	cap2.AddFrame(mtkAuthFrame(sta, bssid, bssid, 2, 0, apConfirm), bssid, 3)
	res2, err := MTKDerivePMKFromCapture(0x00abcdef, cap2)
	if err != nil {
		t.Fatal(err)
	}
	if res2.ConfirmSource != "access point" || !res2.ConfirmMatch {
		t.Fatalf("AP confirm fallback failed: source=%s match=%v", res2.ConfirmSource, res2.ConfirmMatch)
	}
}
