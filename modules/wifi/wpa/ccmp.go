package wpa

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"
	"encoding/binary"
	"errors"
)

type ccmBlock struct {
	block cipher.Block
}

func newCCMBlock(key []byte) (*ccmBlock, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return &ccmBlock{block: block}, nil
}

func (c *ccmBlock) encryptBlock(in []byte) []byte {
	out := make([]byte, 16)
	c.block.Encrypt(out, in)
	return out
}

func xor16(a, b []byte) []byte {
	out := make([]byte, 16)
	subtle.XORBytes(out, a, b)
	return out
}

func ccmLengthLen(nonce []byte) (int, error) {
	if len(nonce) < 7 || len(nonce) > 13 {
		return 0, errors.New("CCM nonce must be 7..13 bytes")
	}
	return 15 - len(nonce), nil
}

func ccmAADBlocks(aad []byte) []byte {
	if len(aad) == 0 {
		return nil
	}
	var enc []byte
	if len(aad) < 0xff00 {
		enc = make([]byte, 2+len(aad))
		binary.BigEndian.PutUint16(enc[:2], uint16(len(aad)))
		copy(enc[2:], aad)
	} else {
		enc = make([]byte, 6+len(aad))
		enc[0], enc[1] = 0xff, 0xfe
		binary.BigEndian.PutUint32(enc[2:6], uint32(len(aad)))
		copy(enc[6:], aad)
	}
	if rem := len(enc) % 16; rem != 0 {
		enc = append(enc, make([]byte, 16-rem)...)
	}
	return enc
}

func ccmTag(c *ccmBlock, nonce, plaintext, aad []byte, tagLen int) []byte {
	lengthLen := 15 - len(nonce)
	flags := byte(0)
	if len(aad) > 0 {
		flags |= 0x40
	}
	flags |= byte((tagLen-2)/2) << 3
	flags |= byte(lengthLen - 1)
	b0 := make([]byte, 16)
	b0[0] = flags
	copy(b0[1:], nonce)
	copy(b0[1+len(nonce):], bigEndianLen(len(plaintext), lengthLen))
	x := c.encryptBlock(b0)
	for _, block := range splitBlocks(ccmAADBlocks(aad)) {
		x = c.encryptBlock(xor16(x, block))
	}
	padded := append([]byte(nil), plaintext...)
	if rem := len(padded) % 16; rem != 0 {
		padded = append(padded, make([]byte, 16-rem)...)
	}
	for _, block := range splitBlocks(padded) {
		x = c.encryptBlock(xor16(x, block))
	}
	return x[:tagLen]
}

func bigEndianLen(v, n int) []byte {
	out := make([]byte, n)
	for i := n - 1; i >= 0; i-- {
		out[i] = byte(v)
		v >>= 8
	}
	return out
}

func splitBlocks(b []byte) [][]byte {
	if len(b) == 0 {
		return nil
	}
	out := make([][]byte, 0, len(b)/16)
	for len(b) >= 16 {
		out = append(out, b[:16])
		b = b[16:]
	}
	return out
}

func ccmCrypt(c *ccmBlock, nonce, data []byte) []byte {
	lengthLen := 15 - len(nonce)
	out := make([]byte, len(data))
	for blockNo, off := 1, 0; off < len(data); blockNo, off = blockNo+1, off+16 {
		a := make([]byte, 16)
		a[0] = byte(lengthLen - 1)
		copy(a[1:], nonce)
		copy(a[1+len(nonce):], bigEndianLen(blockNo, lengthLen))
		stream := c.encryptBlock(a)
		n := len(data) - off
		if n > 16 {
			n = 16
		}
		for i := 0; i < n; i++ {
			out[off+i] = data[off+i] ^ stream[i]
		}
	}
	return out
}

func AESCCMEncrypt(key, nonce, plaintext, aad []byte, tagLen int) ([]byte, error) {
	lengthLen, err := ccmLengthLen(nonce)
	if err != nil {
		return nil, err
	}
	if len(plaintext) >= 1<<(8*lengthLen) {
		return nil, errors.New("CCM plaintext too long")
	}
	c, err := newCCMBlock(key)
	if err != nil {
		return nil, err
	}
	tag := ccmTag(c, nonce, plaintext, aad, tagLen)
	ct := ccmCrypt(c, nonce, plaintext)
	a0 := make([]byte, 16)
	a0[0] = byte(lengthLen - 1)
	copy(a0[1:], nonce)
	s0 := c.encryptBlock(a0)
	out := make([]byte, len(ct)+tagLen)
	copy(out, ct)
	for i := 0; i < tagLen; i++ {
		out[len(ct)+i] = tag[i] ^ s0[i]
	}
	return out, nil
}

func AESCCMDecrypt(key, nonce, ciphertext, aad []byte, tagLen int) ([]byte, error) {
	if len(ciphertext) < tagLen {
		return nil, errors.New("CCM ciphertext too short")
	}
	lengthLen, err := ccmLengthLen(nonce)
	if err != nil {
		return nil, err
	}
	c, err := newCCMBlock(key)
	if err != nil {
		return nil, err
	}
	ct := ciphertext[:len(ciphertext)-tagLen]
	plaintext := ccmCrypt(c, nonce, ct)
	tag := ccmTag(c, nonce, plaintext, aad, tagLen)
	a0 := make([]byte, 16)
	a0[0] = byte(lengthLen - 1)
	copy(a0[1:], nonce)
	s0 := c.encryptBlock(a0)
	want := make([]byte, tagLen)
	for i := 0; i < tagLen; i++ {
		want[i] = tag[i] ^ s0[i]
	}
	if subtle.ConstantTimeCompare(ciphertext[len(ciphertext)-tagLen:], want) != 1 {
		return nil, errors.New("CCM authentication failed")
	}
	return plaintext, nil
}

type ccmpHeaderInfo struct {
	fc0, fc1 byte
	a4       bool
	qos      bool
	hlen     int
}

func ccmpParseHeader(header []byte) (ccmpHeaderInfo, error) {
	var info ccmpHeaderInfo
	if len(header) < 24 {
		return info, errors.New("short 802.11 header")
	}
	info.fc0, info.fc1 = header[0], header[1]
	if info.fc0&0x0c != 0x08 {
		return info, errors.New("not an 802.11 data frame")
	}
	info.a4 = info.fc1&0x03 == 0x03
	info.qos = info.fc0&0x80 != 0
	info.hlen = 24
	if info.a4 {
		info.hlen += 6
	}
	if info.qos {
		info.hlen += 2
	}
	if info.fc1&0x80 != 0 {
		info.hlen += 4
	}
	return info, nil
}

func CCMPAAD(header []byte) ([]byte, error) {
	info, err := ccmpParseHeader(header)
	if err != nil {
		return nil, err
	}
	aad := make([]byte, 22)
	if info.qos {
		aad[0] = info.fc0 & 0x8f
	} else {
		aad[0] = info.fc0
	}
	aad[1] = (info.fc1 & 0xc7) | 0x40
	copy(aad[2:20], header[4:22])
	aad[20] = header[22] & 0x0f
	aad[21] = 0
	if info.a4 {
		aad = append(aad, header[24:30]...)
	}
	if info.qos {
		qosOff := 24
		if info.a4 {
			qosOff = 30
		}
		aad = append(aad, header[qosOff]&0x0f, 0)
	}
	return aad, nil
}

func CCMPNonce(header []byte, pn uint64) ([]byte, error) {
	info, err := ccmpParseHeader(header)
	if err != nil {
		return nil, err
	}
	var priority byte
	if info.qos {
		qosOff := 24
		if info.a4 {
			qosOff = 30
		}
		priority = header[qosOff] & 0x0f
	}
	nonce := make([]byte, 13)
	nonce[0] = priority
	copy(nonce[1:7], header[10:16])
	pn &= 0xffffffffffff
	for i := 0; i < 6; i++ {
		nonce[7+i] = byte(pn >> uint(8*(5-i)))
	}
	return nonce, nil
}

func CCMPHeader(pn uint64, keyID byte) []byte {
	pn &= 0xffffffffffff
	return []byte{
		byte(pn),
		byte(pn >> 8),
		0,
		0x20 | (keyID&3)<<6,
		byte(pn >> 16),
		byte(pn >> 24),
		byte(pn >> 32),
		byte(pn >> 40),
	}
}

func CCMPEncrypt(tk, header, plaintext []byte, pn uint64, keyID byte) ([]byte, error) {
	aad, err := CCMPAAD(header)
	if err != nil {
		return nil, err
	}
	nonce, err := CCMPNonce(header, pn)
	if err != nil {
		return nil, err
	}
	enc, err := AESCCMEncrypt(tk, nonce, plaintext, aad, 8)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(header)+8+len(enc))
	out = append(out, header...)
	out = append(out, CCMPHeader(pn, keyID)...)
	out = append(out, enc...)
	return out, nil
}

func CCMPDecrypt(tk, frame []byte) []byte {
	info, err := ccmpParseHeader(frame)
	if err != nil || info.fc1&0x40 == 0 || len(frame) < info.hlen+16 {
		return nil
	}
	ch := frame[info.hlen : info.hlen+8]
	if ch[3]&0x20 == 0 {
		return nil
	}
	pn := uint64(ch[0]) | uint64(ch[1])<<8 | uint64(ch[4])<<16 | uint64(ch[5])<<24 | uint64(ch[6])<<32 | uint64(ch[7])<<40
	header := frame[:info.hlen]
	nonce, err := CCMPNonce(header, pn)
	if err != nil {
		return nil
	}
	aad, err := CCMPAAD(header)
	if err != nil {
		return nil
	}
	plain, err := AESCCMDecrypt(tk, nonce, frame[info.hlen+8:], aad, 8)
	if err != nil {
		return nil
	}
	return plain
}
