package rogue

import (
	"net"
	"testing"
	"time"
)

// TestFlushSleeping: queued frames for a sleeping client are delivered right
// after the TIM beacons, without any PS-Poll from the client.
func TestFlushSleeping(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionOpen), apTransport{m})
	ap.Start()
	defer ap.Stop()

	hw := testCliMAC
	cl := &clientState{
		mac:    hw,
		ssid:   "TestNet",
		assoc:  true,
		asleep: true,
		aid:    0xc001,
	}
	ap.clients[hw.String()] = cl

	ap.queueForClient(cl, []byte("frame-one"))
	ap.queueForClient(cl, []byte("frame-two"))
	ap.flushSleeping()

	seen := 0
	deadline := time.After(time.Second)
	for seen < 2 {
		select {
		case <-m.apToClient:
			seen++
		case <-deadline:
			t.Fatalf("only %d queued frames flushed, want 2", seen)
		}
	}
	if len(cl.queue) != 0 {
		t.Fatalf("queue not empty after flush: %d", len(cl.queue))
	}

	// an awake client is not part of the flush set
	awakeMAC, _ := net.ParseMAC("02:00:00:00:00:02")
	cl2 := &clientState{mac: awakeMAC, ssid: "TestNet", assoc: true, aid: 0xc002}
	ap.clients[awakeMAC.String()] = cl2
	ap.queueForClient(cl2, []byte("awake-frame"))
	ap.flushSleeping()
	if len(cl2.queue) != 1 {
		t.Fatal("awake client's queue was touched by the sleeping flush")
	}
}
