package ar9271

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// Build the HIF, HTC and target RX status envelopes independently of the decoder.
func rxRecord(mpdu []byte, rate byte) []byte {
	payload := 40 + len(mpdu) + 4
	length := 8 + payload
	wire := make([]byte, 4+((length+3)&^3))
	binary.LittleEndian.PutUint16(wire, uint16(length))
	binary.LittleEndian.PutUint16(wire[2:], 0x4e00)
	wire[4] = 3
	be.PutUint16(wire[6:], uint16(payload))
	be.PutUint16(wire[20:], uint16(len(mpdu)+4))
	wire[24], wire[31], wire[32] = 42, 0xff, rate
	copy(wire[52:], mpdu)
	copy(wire[52+len(mpdu):], []byte{0xde, 0xad, 0xbe, 0xef})
	return wire
}

func TestReceiveAtEveryTransferBoundary(t *testing.T) {
	qos := make([]byte, 26)
	qos[0] = 0x88
	wantQos := append(slices.Clone(qos), 1, 2, 3)
	padded := append(qos, 0, 0, 1, 2, 3)
	ack := testHex("d4000000001122334455")
	stream := append(rxRecord(padded, 0x1e), rxRecord(ack, 0x0c)...)
	for split := 0; split <= len(stream); split++ {
		var decoder rxStream
		var frames []usr.Frame
		emit := func(f usr.Frame) { frames = append(frames, f) }
		a, b := slices.Clone(stream[:split]), slices.Clone(stream[split:])
		decoder.decode(a, 2437, emit)
		clear(a)
		decoder.decode(b, 2437, emit)
		clear(b)
		if len(frames) != 2 || !bytes.Equal(frames[0].MPDU, wantQos) || frames[0].Rate != 4 || !frames[0].ShortPreamble || frames[0].RSSI != -53 || frames[0].Noise != -95 || frames[0].Freq != 2437 || !bytes.Equal(frames[1].MPDU, ack) || frames[1].Rate != 108 || frames[1].ShortPreamble {
			t.Fatalf("transfer split %d: %+v", split, frames)
		}
	}
}
func TestReceiveRejectsInvalidRecordsAndRecovers(t *testing.T) {
	for _, mutate := range []func([]byte){
		func(b []byte) { b[4] = 1 }, func(b []byte) { b[5] = 2; b[8] = 255 }, func(b []byte) { b[22] = 1 }, func(b []byte) { b[22] = 2 }, func(b []byte) { b[22] = 4 }, func(b []byte) { b[22] = 64 }, func(b []byte) { b[34] = 1 }, func(b []byte) { b[31] = 128 }, func(b []byte) { b[21] = 0 }, func(b []byte) { b[7]-- },
	} {
		ack := testHex("d4000000001122334455")
		rec := rxRecord(ack, 0xb)
		good := slices.Clone(rec)
		mutate(rec)
		var decoder rxStream
		count := 0
		decoder.decode(append(rec, good...), 2412, func(f usr.Frame) {
			count++
			if !bytes.Equal(f.MPDU, ack) {
				t.Fatal("bad frame")
			}
		})
		if count != 1 {
			t.Fatalf("accepted %d frames", count)
		}
	}
}
func TestReceiveTrailerAndBackToBackShortTransfers(t *testing.T) {
	mpdu := make([]byte, 25)
	mpdu[0] = 0x80
	wire := rxRecord(mpdu, 0x80)
	orig := int(binary.LittleEndian.Uint16(wire))
	wire = wire[:4+orig]
	wire = append(wire, 0x12, 0, 0, 0)
	binary.LittleEndian.PutUint16(wire, uint16(orig+1))
	wire[5], wire[8] = 2, 1
	be.PutUint16(wire[6:], be.Uint16(wire[6:])+1)
	var s rxStream
	count := 0
	for _, b := range wire {
		s.decode([]byte{b}, 2484, func(f usr.Frame) {
			count++
			if f.Rate != 0 || !bytes.Equal(f.MPDU, mpdu) {
				t.Fatalf("HT frame %+v", f)
			}
		})
	}
	if count != 1 {
		t.Fatalf("trailer: %d frames", count)
	}
}
func TestSynthFrequency(t *testing.T) {
	for channel := 1; channel <= 14; channel++ {
		freq := 2407 + channel*5
		if channel == 14 {
			freq = 2484
		}
		raw := uint32(0xb0000000) | uint32(freq*65536/15)
		if got, err := synthFrequency(raw); err != nil || freq != got {
			t.Fatalf("ch%d got %d, %v", channel, got, err)
		}
	}
	for _, bad := range []uint32{0, 0xffffffff, 0x20000000 | (2412 * 65536 / 15), 0x30000000 | (2482 * 65536 / 15)} {
		if _, err := synthFrequency(bad); err == nil {
			t.Fatalf("recognized synth %#x", bad)
		}
	}
}
func TestReceiverDisconnectAndCancellation(t *testing.T) {
	rec := rxRecord(testHex("d4000000001122334455"), 0xb)
	r := Receiver{frequency: 2462, read: func(_ context.Context, b []byte) (int, error) { return copy(b, rec), io.EOF }}
	count := 0
	if err := r.Run(context.Background(), func(f usr.Frame) { count++ }); !errors.Is(err, io.EOF) || count != 1 {
		t.Fatalf("disconnect %v, got %d frames", err, count)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.Run(ctx, func(usr.Frame) { t.Fatal("unexpected frame") }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
