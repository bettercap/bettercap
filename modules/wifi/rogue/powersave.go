package rogue

import (
	"time"

	"github.com/gopacket/gopacket/layers"
)

// Client power saving (802.11 PS mode) support: frames for sleeping clients
// are queued, advertised in the TIM information element of our beacons and
// delivered on PS-Poll or when the client wakes. Real clients (iOS above
// all) doze aggressively and drop everything sent while they sleep.

// maxQueuedFrames caps the per-client queue of pending frames.
const maxQueuedFrames = 16

// noteClientActivity tracks the client's power management bit: set means the
// client is dozing, clear means awake. Returns true if the client just woke
// up (its queue should be flushed).
func (ap *RogueAP) noteClientActivity(cl *clientState, flags layers.Dot11Flags) bool {
	asleep := flags&layers.Dot11FlagsPowerManagement != 0
	ap.mu.Lock()
	woke := cl.asleep && !asleep
	cl.asleep = asleep
	ap.mu.Unlock()
	return woke
}

// queueForClient stores a frame for a sleeping client, dropping the oldest
// when the queue is full.
func (ap *RogueAP) queueForClient(cl *clientState, raw []byte) {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	if len(cl.queue) >= maxQueuedFrames {
		cl.queue = cl.queue[1:]
	}
	cl.queue = append(cl.queue, raw)
}

// popQueued removes and returns the oldest queued frame, or nil.
func (ap *RogueAP) popQueued(cl *clientState) []byte {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	if len(cl.queue) == 0 {
		return nil
	}
	raw := cl.queue[0]
	cl.queue = cl.queue[1:]
	return raw
}

// flushSleeping delivers queued frames to sleeping clients right after the
// beacons that advertised them in the TIM: clients wake on the TIM bit and
// receive what follows. Without this, frames for power-saving clients (iOS
// does it aggressively) only ever move on PS-Poll — which iOS rarely sends,
// deadlocking its DHCP/EAPOL exchanges.
func (ap *RogueAP) flushSleeping() {
	ap.mu.RLock()
	var pending []*clientState
	for _, cl := range ap.clients {
		if cl.assoc && cl.asleep && len(cl.queue) > 0 {
			pending = append(pending, cl)
		}
	}
	ap.mu.RUnlock()

	for _, cl := range pending {
		ap.flushQueued(cl)
	}
}

// flushQueued sends all frames queued for a client that just woke up.
func (ap *RogueAP) flushQueued(cl *clientState) {
	for {
		raw := ap.popQueued(cl)
		if raw == nil {
			return
		}
		if err := ap.tx.Send(raw); err != nil {
			ap.debug("could not flush queued frame to %s: %v", cl.mac, err)
			return
		}
		ap.mu.Lock()
		cl.txBytes += uint64(len(raw))
		cl.lastAct = time.Now()
		ap.mu.Unlock()
	}
}

// queueLen returns how many frames are pending for the client.
func (ap *RogueAP) queueLen(cl *clientState) int {
	ap.mu.RLock()
	defer ap.mu.RUnlock()
	return len(cl.queue)
}

// beaconTIM builds the TIM information element content, with the bits of the
// clients with pending frames set so they know to stay awake or poll.
func (ap *RogueAP) beaconTIM() []byte {
	ap.mu.RLock()
	maxAID := 0
	var bits [32]byte
	for _, cl := range ap.clients {
		if len(cl.queue) == 0 {
			continue
		}
		aid := int(cl.aid & 0x3ff)
		if aid > 0 && aid < 256 {
			bits[aid/8] |= 1 << (aid % 8)
			if aid > maxAID {
				maxAID = aid
			}
		}
	}
	ap.mu.RUnlock()

	// DTIM count 0, period 1, bitmap control 0, then the partial virtual
	// bitmap up to the highest AID with pending traffic
	tim := []byte{0x00, 0x01, 0x00}
	if maxAID == 0 {
		return append(tim, 0x00)
	}
	return append(tim, bits[:maxAID/8+1]...)
}
