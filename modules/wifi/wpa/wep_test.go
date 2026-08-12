package wpa

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"testing"
)

// Well-known RC4 keystream vector (key "Key").
func TestRC4(t *testing.T) {
	c, err := newRC4([]byte("Key"))
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, 10)
	c.XORKeyStream(out, make([]byte, 10))
	want := mustHex(t, "eb9f7781b734ca72a719")
	if !bytes.Equal(out, want) {
		t.Fatalf("got %x, want %x", out, want)
	}
}

func TestWEPParseKey(t *testing.T) {
	for _, tv := range []struct {
		in   string
		want string // hex
		fail bool
	}{
		{"hello", "68656c6c6f", false},                                      // 5 ascii
		{"68656c6c6f", "68656c6c6f", false},                                 // 10 hex
		{"hello world!!", "68656c6c6f20776f726c642121", false},              // 13 ascii
		{"0102030405060708090a0b0c0d", "0102030405060708090a0b0c0d", false}, // 26 hex
		{"hi", "", true},
		{"012345678", "", true},  // 9 chars: neither
		{"zzzzzzzzzz", "", true}, // 10 chars, not hex
	} {
		got, err := wepParseKey(tv.in)
		if tv.fail {
			if err == nil {
				t.Fatalf("%q: expected error, got %x", tv.in, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: %v", tv.in, err)
		}
		if want := mustHex(t, tv.want); !bytes.Equal(got, want) {
			t.Fatalf("%q: got %x, want %x", tv.in, got, want)
		}
	}
}

func TestWEPEncryptChallengeRoundTrip(t *testing.T) {
	key := []byte("hello")
	challenge := bytes.Repeat([]byte{0x42}, 128)

	body, err := wepEncryptChallenge(key, challenge)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) != 4+6+2+128+4 {
		t.Fatalf("bad body length %d", len(body))
	}

	// decrypt with the same key: IV is the first 3 bytes, keyid the 4th
	iv := body[:3]
	c, err := newRC4(append(append([]byte{}, iv...), key...))
	if err != nil {
		t.Fatal(err)
	}
	plain := make([]byte, len(body)-4)
	c.XORKeyStream(plain, body[4:])

	// auth header: shared key algo, transaction 3, success
	if binary.LittleEndian.Uint16(plain[0:2]) != 1 {
		t.Fatalf("bad algorithm %d", binary.LittleEndian.Uint16(plain[0:2]))
	}
	if binary.LittleEndian.Uint16(plain[2:4]) != 3 {
		t.Fatalf("bad transaction %d", binary.LittleEndian.Uint16(plain[2:4]))
	}
	// challenge IE
	if plain[6] != 16 || plain[7] != 128 {
		t.Fatalf("bad challenge IE header %x", plain[6:8])
	}
	if !bytes.Equal(plain[8:8+128], challenge) {
		t.Fatal("challenge mismatch")
	}
	// ICV
	data := plain[:len(plain)-4]
	if binary.LittleEndian.Uint32(plain[len(plain)-4:]) != crc32.ChecksumIEEE(data) {
		t.Fatal("bad ICV")
	}
}
