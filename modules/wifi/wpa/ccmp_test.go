package wpa

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestCCMPRoundtrip(t *testing.T) {
	tk, _ := hex.DecodeString("00112233445566778899aabbccddeeff")
	nonce, _ := hex.DecodeString("00123456789abcdef0123456")
	aad := []byte("the quick brown fox")
	plaintext := []byte("attack at dawn, with some padding to cross a block boundary!!")

	ct, mic, err := CCMPEncrypt(tk, nonce, aad, plaintext)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(ct, plaintext) {
		t.Fatal("ciphertext equals plaintext")
	}

	pt, err := CCMPDecrypt(tk, nonce, aad, ct, mic)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pt, plaintext) {
		t.Fatalf("roundtrip failed: %q", pt)
	}

	// tampered MIC must fail
	mic[0] ^= 0xff
	if _, err := CCMPDecrypt(tk, nonce, aad, ct, mic); err == nil {
		t.Fatal("decrypt accepted a tampered MIC")
	}

	// tampered ciphertext must fail
	_, mic, err = CCMPEncrypt(tk, nonce, aad, plaintext)
	if err != nil {
		t.Fatal(err)
	}
	ct[0] ^= 0xff
	if _, err := CCMPDecrypt(tk, nonce, aad, ct, mic); err == nil {
		t.Fatal("decrypt accepted tampered ciphertext")
	}
}

// RFC 3394 test vector: 128 bits KEK, 128 bits plaintext.
func TestAESKeyWrapRFC3394(t *testing.T) {
	kek, _ := hex.DecodeString("000102030405060708090A0B0C0D0E0F")
	plain, _ := hex.DecodeString("00112233445566778899AABBCCDDEEFF")
	want, _ := hex.DecodeString("1FA68B0A8112B447AEF34BD8FB5A7B829D3E862371D2CFE5")

	got, err := AESKeyWrap(kek, plain)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("wrap mismatch:\ngot  %x\nwant %x", got, want)
	}

	back, err := AESKeyUnwrap(kek, want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back, plain) {
		t.Fatalf("unwrap mismatch:\ngot  %x\nwant %x", back, plain)
	}
}

// RFC 3394 multi-block vector (verified against a reference implementation).
func TestAESKeyWrapTwoBlocks(t *testing.T) {
	kek, _ := hex.DecodeString("000102030405060708090A0B0C0D0E0F")
	plain, _ := hex.DecodeString("00112233445566778899AABBCCDDEEFF0001020304050607")
	want, _ := hex.DecodeString("889671106535a9f86d9f9a262f674569efa38d7535aac77527cab92855bddd6e")

	got, err := AESKeyWrap(kek, plain)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("wrap mismatch:\ngot  %x\nwant %x", got, want)
	}

	back, err := AESKeyUnwrap(kek, want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back, plain) {
		t.Fatalf("unwrap mismatch:\ngot  %x\nwant %x", back, plain)
	}
}

func TestCCMPHeaderRoundtrip(t *testing.T) {
	hdr := CCMPHeader(0x0102030405, 1)
	pn, keyID, ok := CCMPParseHeader(hdr)
	if !ok {
		t.Fatal("could not parse header")
	}
	if pn != 0x0102030405 {
		t.Fatalf("pn mismatch: %x", pn)
	}
	if keyID != 1 {
		t.Fatalf("keyID mismatch: %d", keyID)
	}
}
