//go:build linux

package wifi

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/bettercap/bettercap/v2/modules/wifi/wpa"
)

func TestSaenguineHandlerParse(t *testing.T) {
	mod := NewWiFiModule(createMockSession())
	for _, handler := range mod.Handlers() {
		if handler.Name != "wifi.saenguine MODE|TARGET" {
			continue
		}
		cases := []struct {
			cmd  string
			want string
		}{
			{"wifi.saenguine Corp WiFi", "Corp WiFi"},
			{"wifi.saenguine 02:00:00:00:00:01", "02:00:00:00:00:01"},
			{"wifi.saenguine kick 02:00:00:00:00:01 02:00:00:00:00:02", "kick 02:00:00:00:00:01 02:00:00:00:00:02"},
		}
		for _, tc := range cases {
			matched, args := handler.Parse(tc.cmd)
			if !matched || len(args) != 1 || args[0] != tc.want {
				t.Fatalf("command %q -> matched=%v args=%q", tc.cmd, matched, args)
			}
		}
		return
	}
	t.Fatal("wifi.saenguine handler not found")
}

func TestReadSaenguineCaptureAndStateFrames(t *testing.T) {
	bssid := []byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	sta := []byte{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb}
	apScalar := make([]byte, 32)
	apScalar[31] = 1
	apElem := make([]byte, 64)
	apElem[31] = 2
	apElem[63] = 3
	stScalar := make([]byte, 32)
	stScalar[31] = 4
	stElem := make([]byte, 64)
	stElem[31] = 5
	stElem[63] = 6
	mkBody := func(scalar, elem []byte) []byte {
		out := binary.LittleEndian.AppendUint16(nil, 19)
		out = append(out, scalar...)
		return append(out, elem...)
	}
	mkAuth := func(fromAP bool, tseq, seq uint16, body []byte) []byte {
		frame := wpa.BuildAuthFrame(bssid, sta, 3, tseq, 0, body, seq)
		if fromAP {
			copy(frame[4:10], sta)
			copy(frame[10:16], bssid)
		}
		return frame
	}
	apCommit := mkAuth(true, 1, 1, mkBody(apScalar, apElem))
	stCommit := mkAuth(false, 1, 2, mkBody(stScalar, stElem))
	stConfirm := mkAuth(false, 2, 3, append([]byte{1, 0}, make([]byte, 32)...))

	var pcap bytes.Buffer
	_ = binary.Write(&pcap, binary.LittleEndian, uint32(0xa1b2c3d4))
	_ = binary.Write(&pcap, binary.LittleEndian, uint16(2))
	_ = binary.Write(&pcap, binary.LittleEndian, uint16(4))
	_ = binary.Write(&pcap, binary.LittleEndian, int32(0))
	_ = binary.Write(&pcap, binary.LittleEndian, uint32(0))
	_ = binary.Write(&pcap, binary.LittleEndian, uint32(65535))
	_ = binary.Write(&pcap, binary.LittleEndian, uint32(105))
	for _, frame := range [][]byte{apCommit, stCommit, stConfirm} {
		_ = binary.Write(&pcap, binary.LittleEndian, uint32(0))
		_ = binary.Write(&pcap, binary.LittleEndian, uint32(0))
		_ = binary.Write(&pcap, binary.LittleEndian, uint32(len(frame)))
		_ = binary.Write(&pcap, binary.LittleEndian, uint32(len(frame)))
		pcap.Write(frame)
	}
	path := filepath.Join(t.TempDir(), "login.pcap")
	if err := os.WriteFile(path, pcap.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	frames, err := readSaenguineCapture(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 3 || frames[0].link != 105 {
		t.Fatalf("unexpected frames: %+v", frames)
	}
	capture := &wpa.MTKSAECapture{}
	for i, f := range frames {
		capture.AddFrame(f.data, bssid, i+1)
	}
	if len(capture.APCommits) != 1 || len(capture.STACommits) != 1 || len(capture.STAConfirms) != 1 {
		t.Fatalf("unexpected capture parse: ap=%d sta=%d conf=%d", len(capture.APCommits), len(capture.STACommits), len(capture.STAConfirms))
	}
	unique := capture.UniqueAPCommits()
	if len(unique) != 1 {
		t.Fatalf("unique AP commits = %d", len(unique))
	}
	scalar, err := wpa.MTKCommitScalar(unique[0].Body)
	if err != nil || scalar.BitLen() != 1 || scalar.Int64() != 1 {
		t.Fatalf("scalar=%v err=%v", scalar, err)
	}
}
