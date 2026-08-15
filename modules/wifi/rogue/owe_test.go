package rogue

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"testing"

	"golang.org/x/crypto/hkdf"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

func TestOWEPMKRoundtrip(t *testing.T) {
	curve := ecdh.P256()
	cliPriv, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	// compact (x-only) wire encoding of the client public key
	cliX := cliPriv.PublicKey().Bytes()[1 : 1+owePubKeyLen]

	pmk, element, err := owePMK(oweGroup, cliX)
	if err != nil {
		t.Fatal(err)
	}

	// element: 0xff, len, ext-id 32, group(2 LE), 32-byte x-coordinate
	if len(element) != 3+2+owePubKeyLen || element[0] != 0xff || element[2] != oweExtID {
		t.Fatalf("bad DH element: %x", element)
	}
	ourX := element[5:]

	// independently: the client reconstructs our point and derives the PMK
	ourKey, err := owePointFromX(ourX)
	if err != nil {
		t.Fatal(err)
	}
	z, err := cliPriv.ECDH(ourKey)
	if err != nil {
		t.Fatal(err)
	}
	salt := append(append([]byte(nil), cliX...), ourX...)
	salt = binary.LittleEndian.AppendUint16(salt, oweGroup)
	hk := hkdf.New(sha256.New, z, salt, []byte("OWE Key Generation"))
	want := make([]byte, 32)
	if _, err := hk.Read(want); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pmk, want) {
		t.Fatalf("PMK mismatch:\n got %x\nwant %x", pmk, want)
	}

	// wrong group, out-of-range and off-curve keys are rejected
	if _, _, err := owePMK(20, cliX); err == nil {
		t.Fatal("group 20 accepted")
	}
	if _, _, err := owePMK(oweGroup, bytes.Repeat([]byte{0xff}, owePubKeyLen)); err == nil {
		t.Fatal("out-of-range key accepted")
	}
	if _, _, err := owePMK(oweGroup, make([]byte, owePubKeyLen)); err == nil {
		t.Fatal("zero key accepted")
	}
}

func TestOWEParseDH(t *testing.T) {
	pubX := bytes.Repeat([]byte{0x42}, owePubKeyLen)
	raw := []byte{
		0, 0, 8, 0, 0, 0, 0, 0, // radiotap
		0x00, 0x00, // frame control: association request
		0, 0, // duration
		0xde, 0xad, 0xbe, 0xef, 0xca, 0xfe, // addr1: AP
		0xde, 0xad, 0xbe, 0xef, 0x00, 0x01, // addr2: client
		0xde, 0xad, 0xbe, 0xef, 0xca, 0xfe, // addr3: AP
		0, 0, // seq
		0x31, 0x04, 0x0a, 0x00, // capability + listen interval
		0x00, 0x06, 'T', 'e', 's', 't', 'O', 'W', // SSID
	}
	// OWE DH parameter extension element
	ie := []byte{0xff, byte(1 + 2 + len(pubX)), oweExtID, byte(oweGroup), 0}
	ie = append(ie, pubX...)
	raw = append(raw, ie...)

	pkt := gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	group, gotX, ok := oweParseDH(pkt)
	if !ok {
		t.Fatal("could not parse the OWE DH element")
	}
	if group != oweGroup {
		t.Fatalf("bad group %d", group)
	}
	if !bytes.Equal(gotX, pubX) {
		t.Fatalf("bad public key:\n got %x\nwant %x", gotX, pubX)
	}
}
