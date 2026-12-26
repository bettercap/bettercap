package rogue

import (
	"bytes"
	"context"
	"encoding/hex"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

func waitFrameMatching(t *testing.T, ch chan gopacket.Packet, match func(gopacket.Packet, *layers.Dot11) bool) gopacket.Packet {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case pkt := <-ch:
			if ok, _, dot11 := packets.Dot11Parse(pkt); ok && match(pkt, dot11) {
				return pkt
			}
		case <-deadline:
			t.Fatal("timed out waiting for matching frame")
		}
	}
}

func findIE(pkt gopacket.Packet, id byte) []byte {
	for _, layer := range pkt.Layers() {
		if ie, ok := layer.(*layers.Dot11InformationElement); ok && byte(ie.ID) == id {
			return ie.Info
		}
	}
	return nil
}

func TestBuildBaitIEs(t *testing.T) {
	outer, _ := net.ParseMAC("02:aa:bb:cc:dd:81")
	inner, _ := net.ParseMAC("80:45:dd:70:60:9d")

	got, err := buildBaitIEs(outer, inner, []byte("Free"), 1)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := hex.DecodeString("c91400105101ff8045dd70609d000000000280000100ff2b6b30010b02aabbccdd8100000100001bf100118045dd70609d640000000000000000000300000446726565")
	if !bytes.Equal(got, want) {
		t.Fatalf("bait IEs mismatch:\n got %x\nwant %x", got, want)
	}

	// sanity-check the operating class mapping used by the RNR entry
	for ch, class := range map[int]uint8{1: 81, 13: 81, 14: 82, 36: 115, 64: 116, 100: 117, 149: 118, 165: 119} {
		gotClass, err := ranOperatingClass(ch)
		if err != nil || gotClass != class {
			t.Fatalf("channel %d: got class %d err %v, want %d", ch, gotClass, err, class)
		}
	}
	if _, err := ranOperatingClass(6); err != nil {
		t.Fatalf("channel 6 rejected: %v", err)
	}
}

func TestBaitFiresOnProbeRequest(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	ap.Start()
	defer ap.Stop()

	req, err := ap.armBait(testCliMAC, 11)
	if err != nil {
		t.Fatal(err)
	}

	err, probe := packets.NewDot11ProbeRequest(testCliMAC, 1, "OtherNet", 6)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(probe)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	observed, err := ap.waitBait(ctx, req)
	if err != nil {
		t.Fatalf("waitBait returned %v after probe request", err)
	}
	if !observed {
		t.Fatal("waitBait did not observe the probe request")
	}

	// The bait (random outer BSSID, channel 11) and the normal rogue probe
	// response (our BSSID, channel 6) go out for the same probe request and
	// can arrive in either order: collect both instead of discarding one
	// while waiting for the other.
	var baitPkt, normal gopacket.Packet
	deadline := time.After(2 * time.Second)
	for baitPkt == nil || normal == nil {
		select {
		case pkt := <-m.apToClient:
			ok, _, dot11 := packets.Dot11Parse(pkt)
			if !ok || dot11.Type != layers.Dot11TypeMgmtProbeResp {
				continue
			}
			if bytes.Equal(dot11.Address2, testAPMAC) {
				normal = pkt
			} else {
				baitPkt = pkt
			}
		case <-deadline:
			t.Fatalf("timed out waiting for probe responses (bait=%t normal=%t)", baitPkt != nil, normal != nil)
		}
	}
	if ok, ssid := packets.Dot11ParseIDSSID(baitPkt); !ok || !strings.HasPrefix(ssid, "bait-") {
		t.Fatalf("unexpected bait SSID %q", ssid)
	}
	if found, ch := packets.Dot11ParseDSSet(baitPkt); !found || ch != 11 {
		t.Fatalf("bait DS channel = %d, want 11", ch)
	}
	if findIE(baitPkt, 201) == nil || findIE(baitPkt, 255) == nil {
		t.Fatal("bait frame is missing RNR or EHT MLE IE")
	}

	if ok, ssid := packets.Dot11ParseIDSSID(normal); !ok || ssid != "OtherNet" {
		t.Fatalf("unexpected normal probe response SSID %q", ssid)
	}
	if found, ch := packets.Dot11ParseDSSet(normal); !found || ch != 6 {
		t.Fatalf("normal probe response channel = %d, want 6", ch)
	}
}

func TestBaitTimeout(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	ap.Start()
	defer ap.Stop()

	req, err := ap.armBait(testCliMAC, 11)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	observed, err := ap.waitBait(ctx, req)
	if err != nil {
		t.Fatalf("waitBait returned error during passive window: %v", err)
	}
	if observed {
		t.Fatal("waitBait reported an observed probe request without one")
	}
	ap.mu.RLock()
	left := ap.bait
	ap.mu.RUnlock()
	if left != nil {
		t.Fatal("timed out bait was not cleared")
	}
	// At least one bait frame was transmitted during the window.
	waitFrameMatching(t, m.apToClient, func(pkt gopacket.Packet, dot11 *layers.Dot11) bool {
		return dot11.Type == layers.Dot11TypeMgmtProbeResp && !bytes.Equal(dot11.Address2, testAPMAC)
	})
	// a new bait can be armed after a timeout
	if _, err := ap.armBait(testCliMAC, 1); err != nil {
		t.Fatalf("second armBait failed: %v", err)
	}
}

func TestSendCSA(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	ap.Start()
	defer ap.Stop()

	sent, err := ap.SendCSA(11, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if sent != 4 {
		t.Fatalf("sent %d CSA frames, want 4", sent)
	}

	csaBeacons := 0
	csaActions := 0
	deadline := time.After(2 * time.Second)
	for csaBeacons < 2 || csaActions < 2 {
		select {
		case pkt := <-m.apToClient:
			ok, _, dot11 := packets.Dot11Parse(pkt)
			if !ok {
				continue
			}
			switch dot11.Type {
			case layers.Dot11TypeMgmtBeacon:
				ie := findIE(pkt, 37)
				if ie == nil {
					continue
				}
				if !bytes.Equal(ie, []byte{0, 11, 1}) {
					t.Fatalf("bad beacon CSA IE %x", ie)
				}
				if !bytes.Equal(dot11.Address2, testAPMAC) {
					t.Fatal("CSA beacon has wrong BSSID")
				}
				if found, ch := packets.Dot11ParseDSSet(pkt); !found || ch != 6 {
					t.Fatalf("CSA beacon DS channel = %d, want 6", ch)
				}
				beacon := pkt.Layer(layers.LayerTypeDot11MgmtBeacon).(*layers.Dot11MgmtBeacon)
				if beacon.Flags&0x0100 == 0 {
					t.Fatal("CSA beacon missing spectrum management capability")
				}
				csaBeacons++
			case layers.Dot11TypeMgmtAction:
				if !bytes.Equal(dot11.Address1, network.BroadcastHw) || !bytes.Equal(dot11.Address2, testAPMAC) {
					t.Fatalf("bad CSA action addresses %v %v", dot11.Address1, dot11.Address2)
				}
				if len(dot11.Payload) < 7 || dot11.Payload[0] != 0 || dot11.Payload[1] != 4 ||
					!bytes.Equal(dot11.Payload[2:7], []byte{37, 3, 0, 11, 1}) {
					t.Fatalf("bad CSA action body %x", dot11.Payload)
				}
				csaActions++
			}
		case <-deadline:
			t.Fatalf("timed out waiting for CSA frames (beacons=%d actions=%d)", csaBeacons, csaActions)
		}
	}

	ap.SetChannel(11)
	if ap.Channel() != 11 {
		t.Fatalf("channel = %d, want 11", ap.Channel())
	}
	if _, err := ap.SendCSA(11, 1, 0); err == nil {
		t.Fatal("SendCSA accepted the current channel")
	}
}

func TestSendCustomProbeResponse(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	ap.Start()
	defer ap.Stop()

	extra := []byte{201, 4, 0x00, 0x10, 81, 11}
	if err := ap.SendCustomProbeResponse(testCliMAC, "Custom", 11, extra); err != nil {
		t.Fatal(err)
	}
	pkt := waitFrameMatching(t, m.apToClient, func(pkt gopacket.Packet, dot11 *layers.Dot11) bool {
		return dot11.Type == layers.Dot11TypeMgmtProbeResp && bytes.Equal(dot11.Address2, testAPMAC)
	})
	if ok, ssid := packets.Dot11ParseIDSSID(pkt); !ok || ssid != "Custom" {
		t.Fatalf("unexpected SSID %q", ssid)
	}
	if found, ch := packets.Dot11ParseDSSet(pkt); !found || ch != 11 {
		t.Fatalf("DS channel = %d, want 11", ch)
	}
	if !bytes.HasSuffix(pkt.Data(), extra) {
		t.Fatal("custom raw IEs were not appended verbatim")
	}
}
