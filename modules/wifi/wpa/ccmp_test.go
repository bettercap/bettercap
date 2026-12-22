package wpa

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestCCMPVector(t *testing.T) {
	tk := make([]byte, 16)
	for i := range tk {
		tk[i] = byte(i)
	}
	header := testHex(t, "0841000000112233445566778899aabbffffffffffff3012")
	plain := testHex(t, "aaaa030000000806000108000604000166778899aabbc0a80132000000000000c0a80101")
	want := testHex(t, "0841000000112233445566778899aabbffffffffffff30120100002000000000219cbb0a35d0996a89924e1f044c403ce8bc37db708337072845587518466f32a9eda405083d21bc4c294d21")

	aad, err := CCMPAAD(header)
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(aad); got != "084100112233445566778899aabbffffffffffff0000" {
		t.Fatalf("aad got %s", got)
	}
	nonce, err := CCMPNonce(header, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(nonce); got != "0066778899aabb000000000001" {
		t.Fatalf("nonce got %s", got)
	}

	ct, err := CCMPEncrypt(tk, header, plain, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ct, want) {
		t.Fatalf("encrypt mismatch:\ngot  %x\nwant %x", ct, want)
	}
	dec := CCMPDecrypt(tk, want)
	if !bytes.Equal(dec, plain) {
		t.Fatalf("decrypt mismatch: got %x", dec)
	}
}

func TestCCMPDecryptRejectsTamper(t *testing.T) {
	tk := make([]byte, 16)
	for i := range tk {
		tk[i] = byte(i)
	}
	frame := testHex(t, "0841000000112233445566778899aabbffffffffffff30120100002000000000219cbb0a35d0996a89924e1f044c403ce8bc37db708337072845587518466f32a9eda405083d21bc4c294d21")
	frame[len(frame)-1] ^= 0x01
	if plain := CCMPDecrypt(tk, frame); plain != nil {
		t.Fatalf("tampered frame decrypted: %x", plain)
	}
}
