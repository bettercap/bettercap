package wpa

import (
	"bytes"
	"crypto/aes"
	"encoding/binary"
	"fmt"
	"net"
)

// CCMP (AES-CCM, IEEE 802.11-2016 12.5) and AES key wrap (RFC 3394)
// primitives used by the rogue access point full WPA2 authenticator.

const (
	// ccmpNonceLen is the CCMP nonce length (13 bytes: priority || A2 || PN).
	ccmpNonceLen = 13
	// ccmpMICLen is the length of the CCMP message integrity code.
	ccmpMICLen = 8
	// ccmpHeaderLen is the length of the in-frame CCMP header (PN + KeyID).
	CCMPHeaderLen = 8
	// ccmpExtIVBit is set in the KeyID byte when the extended IV is present.
	ccmpExtIVBit = 0x20
)

// ccmCounterBlock returns the CCM counter block for the given nonce and index
// (flags byte with L-1=1, as L=2 for a 13 bytes nonce).
func ccmCounterBlock(nonce []byte, i uint16) []byte {
	block := make([]byte, 16)
	block[0] = 0x01
	copy(block[1:], nonce)
	binary.BigEndian.PutUint16(block[14:], i)
	return block
}

// ccmKeystream generates len bytes of the CCM counter mode keystream.
func ccmKeystream(key, nonce []byte, start uint16, len_ int) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	stream := make([]byte, 0, len_+15)
	for i := start; len(stream) < len_; i++ {
		out := make([]byte, 16)
		block.Encrypt(out, ccmCounterBlock(nonce, i))
		stream = append(stream, out...)
	}
	return stream[:len_], nil
}

// ccmAuth computes the CBC-MAC authentication value T over the authenticated
// data and plaintext (IEEE 802.11-2016 12.5.2).
func ccmAuth(key, nonce, aad, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// B0: flags || nonce || message length
	b0 := make([]byte, 16)
	b0[0] = 0x59 // AAD present, M=8 ((8-2)/2<<3), L=2 (L-1)
	copy(b0[1:], nonce)
	binary.BigEndian.PutUint16(b0[14:], uint16(len(plaintext)))

	mac := make([]byte, 0, 48+len(aad)+len(plaintext)+16)
	mac = append(mac, b0...)

	// encoded AAD: length || data || padding
	aadBlock := make([]byte, 0, (len(aad)+2+15)/16*16)
	aadBlock = binary.BigEndian.AppendUint16(aadBlock, uint16(len(aad)))
	aadBlock = append(aadBlock, aad...)
	aadBlock = append(aadBlock, make([]byte, (16-(len(aadBlock)%16))%16)...)
	mac = append(mac, aadBlock...)

	// payload, zero padded
	mac = append(mac, plaintext...)
	mac = append(mac, make([]byte, (16-(len(plaintext)%16))%16)...)

	x := make([]byte, 16)
	tmp := make([]byte, 16)
	for i := 0; i < len(mac); i += 16 {
		for j := 0; j < 16; j++ {
			tmp[j] = x[j] ^ mac[i+j]
		}
		block.Encrypt(x, tmp)
	}
	return x[:ccmpMICLen], nil
}

// CCMPEncrypt encrypts and authenticates plaintext with the given temporal
// key, nonce and additional authenticated data, returning the ciphertext and
// the 8 bytes MIC.
func CCMPEncrypt(tk, nonce, aad, plaintext []byte) (ciphertext, mic []byte, err error) {
	t, err := ccmAuth(tk, nonce, aad, plaintext)
	if err != nil {
		return nil, nil, err
	}

	s0, err := ccmKeystream(tk, nonce, 0, ccmpMICLen)
	if err != nil {
		return nil, nil, err
	}
	mic = make([]byte, ccmpMICLen)
	for i := range mic {
		mic[i] = t[i] ^ s0[i]
	}

	stream, err := ccmKeystream(tk, nonce, 1, len(plaintext))
	if err != nil {
		return nil, nil, err
	}
	ciphertext = make([]byte, len(plaintext))
	for i := range plaintext {
		ciphertext[i] = plaintext[i] ^ stream[i]
	}
	return ciphertext, mic, nil
}

// CCMPDecrypt authenticates and decrypts ciphertext with the given temporal
// key, nonce and additional authenticated data.
func CCMPDecrypt(tk, nonce, aad, ciphertext, mic []byte) (plaintext []byte, err error) {
	stream, err := ccmKeystream(tk, nonce, 1, len(ciphertext))
	if err != nil {
		return nil, err
	}
	plaintext = make([]byte, len(ciphertext))
	for i := range ciphertext {
		plaintext[i] = ciphertext[i] ^ stream[i]
	}

	t, err := ccmAuth(tk, nonce, aad, plaintext)
	if err != nil {
		return nil, err
	}
	s0, err := ccmKeystream(tk, nonce, 0, ccmpMICLen)
	if err != nil {
		return nil, err
	}
	expected := make([]byte, ccmpMICLen)
	for i := range expected {
		expected[i] = t[i] ^ s0[i]
	}
	if !bytes.Equal(expected, mic) {
		return nil, fmt.Errorf("ccmp: MIC mismatch")
	}
	return plaintext, nil
}

// CCMPNonce builds the 13 bytes CCMP nonce: priority || transmitter || PN
// (48 bits, big endian).
func CCMPNonce(priority byte, a2 net.HardwareAddr, pn uint64) []byte {
	nonce := make([]byte, ccmpNonceLen)
	nonce[0] = priority
	copy(nonce[1:], a2)
	for i := 0; i < 6; i++ {
		nonce[7+i] = byte(pn >> (8 * (5 - i)))
	}
	return nonce
}

// CCMPHeader builds the 8 bytes in-frame CCMP header (packet number, one
// reserved byte, KeyID with the extended IV bit) for the given packet
// number and key id.
func CCMPHeader(pn uint64, keyID int) []byte {
	return []byte{
		byte(pn), byte(pn >> 8),
		0,
		ccmpExtIVBit | byte(keyID<<6),
		byte(pn >> 16), byte(pn >> 24), byte(pn >> 32), byte(pn >> 40),
	}
}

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

// CCMPAAD builds the additional authenticated data for a data frame with the
// given fields (IEEE 802.11-2016 12.5.3.3): frame control with the Retry,
// Power Management, More Data and Order bits masked, addresses, masked
// sequence control and masked QoS control.
func CCMPAAD(protected, fromDS, toDS bool, typeByte byte, a1, a2, a3 net.HardwareAddr, qos bool, tid byte) []byte {
	fc0 := typeByte & 0xfc // version 0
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

// aesKeyWrapBlock performs one AES key wrap round (RFC 3394).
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
