package wpa

import (
	"crypto/aes"
	"crypto/subtle"
)

// aesCMAC computes the AES-128-CMAC of msg as per RFC 4493.
func aesCMAC(key, msg []byte) ([16]byte, error) {
	var out [16]byte

	block, err := aes.NewCipher(key)
	if err != nil {
		return out, err
	}

	// generate subkeys K1 and K2
	var zero [16]byte
	var l [16]byte
	block.Encrypt(l[:], zero[:])
	k1 := cmacDouble(l)
	k2 := cmacDouble(k1)

	n := (len(msg) + 15) / 16
	if n == 0 {
		n = 1
	}
	complete := len(msg) > 0 && len(msg)%16 == 0

	// last block, padded and XORed with K2 if incomplete, K1 otherwise
	var last [16]byte
	if complete {
		subtle.XORBytes(last[:], msg[(n-1)*16:], k1[:])
	} else {
		var padded [16]byte
		copy(padded[:], msg[(n-1)*16:])
		padded[len(msg)%16] = 0x80
		subtle.XORBytes(last[:], padded[:], k2[:])
	}

	var x [16]byte
	var y [16]byte
	for i := 0; i < n-1; i++ {
		subtle.XORBytes(y[:], x[:], msg[i*16:])
		block.Encrypt(x[:], y[:])
	}
	subtle.XORBytes(y[:], x[:], last[:])
	block.Encrypt(out[:], y[:])

	return out, nil
}

// cmacDouble doubles a value in GF(2^128) with the irreducible
// polynomial x^128 + x^7 + x^2 + x + 1 (Rb = 0x87).
func cmacDouble(in [16]byte) [16]byte {
	var out [16]byte
	carry := byte(0)
	for i := 15; i >= 0; i-- {
		out[i] = in[i]<<1 | carry
		carry = in[i] >> 7
	}
	if carry != 0 {
		out[15] ^= 0x87
	}
	return out
}
