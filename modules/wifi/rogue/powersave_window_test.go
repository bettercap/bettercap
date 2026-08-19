package rogue

import (
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket/layers"
)

// TestDeliverDuringAssocWindow: a client that just associated is awake by
// definition (it just transmitted), even when its request carries the PM bit.
// Queueing its frames in that window deadlocks the association/handshake —
// iOS retries the whole association after ~1 s without a response.
func TestDeliverDuringAssocWindow(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionOpen)

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	// associate (with the PM bit set, like iOS does)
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

	// the client is marked asleep (PM bit seen on some frame) but just
	// associated: frames must go out immediately, not into the queue
	ap.mu.Lock()
	cl := ap.clients[testCliMAC.String()]
	cl.asleep = true
	ap.mu.Unlock()

	eth := append(append(append([]byte(nil), testCliMAC...), testAPMAC...), 0x08, 0x00)
	eth = append(eth, []byte("payload")...)
	ap.sendToClient(testCliMAC, eth)

	deadline := time.After(2 * time.Second)
	for {
		select {
		case pkt := <-m.apToClient:
			dot11 := mustDot11(t, pkt)
			// beacons and other management frames are skipped: we care
			// about the data frame
			if dot11.Type.MainType() == layers.Dot11TypeData {
				if len(cl.queue) != 0 {
					t.Fatalf("nothing must be queued during the assoc window, got %d", len(cl.queue))
				}
				return
			}
		case <-deadline:
			t.Fatal("frame was queued instead of delivered during the assoc window")
		}
	}
}
