package wpa

import (
	"bytes"
	"crypto/aes"
	"fmt"
	"net"
)

// Rogue AP helpers layered on the frame CCMP implementation in ccmp.go.

const (
	// CCMPHeaderLen is the length of the in-frame CCMP header (PN + KeyID).
	CCMPHeaderLen = 8
	// ccmpExtIVBit is set in the KeyID byte when the extended IV is present.
	ccmpExtIVBit = 0x20
	// ccmpMICLen is the length of the CCMP message integrity code.
	ccmpMICLen = 8
)

// CCMPParseHeader extracts the packet number and key id from the in-frame
// CCMP header at the beginning of the given payload.
func CCMPParseHeader(payload []byte) (pn uint64, keyID int, ok bool) {
	if len(payload) < CCMPHeaderLen || payload[3]&ccmpExtIVBit == 0 {
		return 0, 0, false
	}
	pn = uint64(payload[0]) | uint64(payload[1])<<8 |
		uint64(payload[4])<<16 | uint64(payload[5])<<24 |
		uint64(payload[6])<<32 | uint64(payload[7])<<40
	keyID = int(payload[3] >> 6)
	return pn, keyID, true
}

// CCMPBuildNonce builds the 13-byte CCMP nonce: priority || transmitter || PN
// (48 bits, big endian).
func CCMPBuildNonce(priority byte, a2 net.HardwareAddr, pn uint64) []byte {
	nonce := make([]byte, 13)
	nonce[0] = priority
	copy(nonce[1:], a2)
	for i := 0; i < 6; i++ {
		nonce[7+i] = byte(pn >> uint(8*(5-i)))
	}
	return nonce
}

// CCMPBuildAAD builds the additional authenticated data for a data frame with
// the given fields (IEEE 802.11-2016 12.5.3.3).
func CCMPBuildAAD(protected, fromDS, toDS bool, typeByte byte, a1, a2, a3 net.HardwareAddr, qos bool, tid byte) []byte {
	fc0 := typeByte & 0xfc
	fc1 := byte(0)
	if toDS {
		fc1 |= 0x01
	}
	if fromDS {
		fc1 |= 0x02
	}
	if protected {
		fc1 |= 0x40
	}

	aad := make([]byte, 0, 30)
	aad = append(aad, fc0, fc1)
	aad = append(aad, a1...)
	aad = append(aad, a2...)
	aad = append(aad, a3...)
	aad = append(aad, 0, 0) // sequence control: seq num masked, frag 0
	if qos {
		aad = append(aad, tid&0x0f, 0)
	}
	return aad
}

// CCMPEncryptPayload encrypts and authenticates plaintext with the given
// temporal key, nonce and additional authenticated data, returning the
// ciphertext and the 8-byte MIC.
func CCMPEncryptPayload(tk, nonce, aad, plaintext []byte) (ciphertext, mic []byte, err error) {
	out, err := AESCCMEncrypt(tk, nonce, plaintext, aad, ccmpMICLen)
	if err != nil {
		return nil, nil, err
	}
	return out[:len(out)-ccmpMICLen], out[len(out)-ccmpMICLen:], nil
}

// CCMPDecryptPayload authenticates and decrypts ciphertext with the given
// temporal key, nonce and additional authenticated data.
func CCMPDecryptPayload(tk, nonce, aad, ciphertext, mic []byte) ([]byte, error) {
	combined := make([]byte, 0, len(ciphertext)+len(mic))
	combined = append(combined, ciphertext...)
	combined = append(combined, mic...)
	return AESCCMDecrypt(tk, nonce, combined, aad, ccmpMICLen)
}

// AESKeyWrap wraps plaintext with KEK as per RFC 3394.
func AESKeyWrap(kek, plaintext []byte) ([]byte, error) {
	if len(plaintext)%8 != 0 || len(plaintext) < 16 {
		return nil, fmt.Errorf("aes key wrap: invalid plaintext length %d", len(plaintext))
	}
	block, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}

	n := len(plaintext) / 8
	a := []byte{0xa6, 0xa6, 0xa6, 0xa6, 0xa6, 0xa6, 0xa6, 0xa6}
	r := make([][]byte, n)
	for i := range r {
		r[i] = append([]byte(nil), plaintext[i*8:(i+1)*8]...)
	}

	buf := make([]byte, 16)
	enc := make([]byte, 16)
	for j := 0; j < 6; j++ {
		for i := 0; i < n; i++ {
			copy(buf, a)
			copy(buf[8:], r[i])
			block.Encrypt(enc, buf)
			t := uint64(n*j + i + 1)
			for k := 0; k < 8; k++ {
				a[7-k] = enc[7-k] ^ byte(t>>(8*k))
			}
			copy(r[i], enc[8:])
		}
	}

	out := append([]byte(nil), a...)
	for i := range r {
		out = append(out, r[i]...)
	}
	return out, nil
}

// AESKeyUnwrap is the inverse of AESKeyWrap.
func AESKeyUnwrap(kek, ciphertext []byte) ([]byte, error) {
	if len(ciphertext)%8 != 0 || len(ciphertext) < 24 {
		return nil, fmt.Errorf("aes key unwrap: invalid ciphertext length %d", len(ciphertext))
	}
	block, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}

	n := len(ciphertext)/8 - 1
	a := append([]byte(nil), ciphertext[:8]...)
	r := make([][]byte, n)
	for i := range r {
		r[i] = append([]byte(nil), ciphertext[(i+1)*8:(i+2)*8]...)
	}

	buf := make([]byte, 16)
	dec := make([]byte, 16)
	for j := 5; j >= 0; j-- {
		for i := n - 1; i >= 0; i-- {
			t := uint64(n*j + i + 1)
			for k := 0; k < 8; k++ {
				buf[7-k] = a[7-k] ^ byte(t>>(8*k))
			}
			copy(buf[8:], r[i])
			block.Decrypt(dec, buf)
			copy(a, dec[:8])
			copy(r[i], dec[8:])
		}
	}

	if !bytes.Equal(a, []byte{0xa6, 0xa6, 0xa6, 0xa6, 0xa6, 0xa6, 0xa6, 0xa6}) {
		return nil, fmt.Errorf("aes key unwrap: integrity check failed")
	}

	out := make([]byte, 0, n*8)
	for i := range r {
		out = append(out, r[i]...)
	}
	return out, nil
}
