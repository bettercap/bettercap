package wpa

import "fmt"

// rc4Cipher is a minimal RC4 implementation (KSA + PRGA) for WEP.
// RC4 is only used here because WEP requires it.
type rc4Cipher struct {
	s    [256]byte
	i, j byte
}

func newRC4(key []byte) (*rc4Cipher, error) {
	if len(key) < 1 || len(key) > 256 {
		return nil, fmt.Errorf("invalid RC4 key length %d", len(key))
	}
	c := &rc4Cipher{}
	for i := 0; i < 256; i++ {
		c.s[i] = byte(i)
	}
	j := byte(0)
	for i := 0; i < 256; i++ {
		j += c.s[i] + key[i%len(key)]
		c.s[i], c.s[j] = c.s[j], c.s[i]
	}
	return c, nil
}

// XORKeyStream XORs src with the key stream into dst (in place if equal).
func (c *rc4Cipher) XORKeyStream(dst, src []byte) {
	for k := range src {
		c.i++
		c.j += c.s[c.i]
		c.s[c.i], c.s[c.j] = c.s[c.j], c.s[c.i]
		dst[k] = src[k] ^ c.s[c.s[c.i]+c.s[c.j]]
	}
}
