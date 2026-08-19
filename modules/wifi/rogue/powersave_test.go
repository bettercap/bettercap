package rogue

import (
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// TestPowerSaveQueuing: frames for a sleeping client are queued, advertised
// in the TIM, and flushed when the client wakes.
func TestPowerSaveQueuing(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionOpen)
	assocCh := make(chan string, 1)
	cfg.OnAssociation = func(client net.HardwareAddr, ssid string) { assocCh <- ssid }

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	// associate
	err, auth := packets.NewDot11Authentication(testCliMAC, testAPMAC, layers.Dot11AlgorithmOpen, 1, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(auth)
	waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAuthentication)

	err, assoc := packets.NewDot11AssociationRequestEx(testCliMAC, testAPMAC, "TestNet", 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(assoc)
	waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAssociationResp)
	<-assocCh

	// age the association past the post-assoc grace window: a settled client
	ap.mu.Lock()
	ap.clients[testCliMAC.String()].assocAt = time.Now().Add(-10 * time.Second)
	ap.mu.Unlock()

	// client goes to sleep: any frame with the PM bit set
	doze := mkDataFrame(t, testCliMAC, layers.Dot11FlagsToDS|layers.Dot11FlagsPowerManagement)
	m.clientToAp <- toPacket(doze)
	time.Sleep(100 * time.Millisecond)

	// a frame for the client must be queued, not sent
	gwMAC := testAPMAC
	eth := append(append(append([]byte(nil), testCliMAC...), gwMAC...), 0x08, 0x00)
	eth = append(eth, []byte("payload")...)
	ap.sendToClient(testCliMAC, eth)

	select {
	case pkt := <-m.apToClient:
		dot11 := mustDot11(t, pkt)
		if dot11.Type.MainType() == layers.Dot11TypeData {
			t.Fatal("frame was sent to a sleeping client")
		}
	case <-time.After(300 * time.Millisecond):
	}

	// and the TIM must carry its AID bit
	ap.mu.RLock()
	cl := ap.clients[testCliMAC.String()]
	ap.mu.RUnlock()
	if len(cl.queue) != 1 {
		t.Fatalf("expected 1 queued frame, got %d", len(cl.queue))
	}
	tim := ap.beaconTIM()
	aid := int(cl.aid & 0x3ff)
	if len(tim) < 3+aid/8+1 || tim[3+aid/8]&(1<<(aid%8)) == 0 {
		t.Fatalf("TIM does not advertise the client AID %d: %x", aid, tim)
	}

	// client wakes: PM bit clear -> queue flushed
	wake := mkDataFrame(t, testCliMAC, layers.Dot11FlagsToDS)
	m.clientToAp <- toPacket(wake)

	deadline := time.After(2 * time.Second)
	for {
		select {
		case pkt := <-m.apToClient:
			dot11 := mustDot11(t, pkt)
			if dot11.Type.MainType() == layers.Dot11TypeData {
				return // flushed
			}
		case <-deadline:
			t.Fatal("queued frame not flushed on wake")
		}
	}
}

func mkDataFrame(t *testing.T, client net.HardwareAddr, flags layers.Dot11Flags) []byte {
	t.Helper()
	body := append([]byte{0xaa, 0xaa, 0x03, 0, 0, 0, 0x08, 0x00}, []byte("01234567890123456789")...)
	err, frame := packets.Serialize(
		&layers.RadioTap{Present: []layers.RadioTapPresent{0}, RadioTapValues: []layers.RadioTapNamespace{{}}},
		&layers.Dot11{
			Address1: testAPMAC,
			Address2: client,
			Address3: testAPMAC,
			Type:     layers.Dot11TypeData,
			Flags:    flags,
		},
		gopacket.Payload(body),
	)
	if err != nil {
		t.Fatal(err)
	}
	return frame
}
