package wpa

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/pbkdf2"
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"net"
)

// EAPOL key MIC algorithms, indexed by the key descriptor version
// used in the 4-way handshake (IEEE 802.11-2016 12.7.2).
const (
	// MICVersionAKMDefined is descriptor version 0: the algorithm is defined
	// by the negotiated AKM - for SAE this is AES-128-CMAC.
	MICVersionAKMDefined = 0
	// MICVersionHMACMD5 is descriptor version 1 (WPA / TKIP).
	MICVersionHMACMD5 = 1
	// MICVersionHMACSHA1 is descriptor version 2 (WPA2 / CCMP, HMAC-SHA1-128).
	MICVersionHMACSHA1 = 2
	// MICVersionAESCMAC is descriptor version 3 (WPA2 with 802.11w / WPA3-SAE).
	MICVersionAESCMAC = 3
	// MICVersionHMACSHA256 is the OWE AKM's choice on descriptor version 0:
	// HMAC-SHA256 truncated to 16 bytes. Never serialized as-is.
	MICVersionHMACSHA256 = 4
)

const (
	// pmkLength is the length in bytes of a pairwise master key.
	pmkLength = 32
	// ptkLength is the length in bytes of the derived pairwise transient key
	// material (KCK || KEK || TK) for CCMP/TKIP.
	ptkLength = 64
	// kckLength is the length in bytes of the key confirmation key.
	kckLength = 16
	// kekLength is the length in bytes of the key encryption key.
	kekLength = 16
)

// PTK holds the pairwise transient key material derived during the 4-way
// handshake: the key confirmation key (used for the EAPOL MIC), the key
// encryption key and the temporal key.
type PTK struct {
	KCK [kckLength]byte
	KEK [kekLength]byte
	TK  []byte
}

// PMK derives the pairwise master key from a passphrase and ESSID
// (PBKDF2-HMAC-SHA1, 4096 iterations, IEEE 802.11-2016 H.4.2).
func PMK(password, essid string) ([]byte, error) {
	return pbkdf2.Key(sha1.New, password, []byte(essid), 4096, pmkLength)
}

// prf is the pseudo-random function defined in IEEE 802.11-2016 12.7.1.2,
// generating bits of key material from the given key, label and data.
func prf(key, label, data []byte, bits int) []byte {
	out := make([]byte, 0, bits/8+20)
	for i := 0; len(out)*8 < bits; i++ {
		mac := hmac.New(sha1.New, key)
		mac.Write(label)
		mac.Write([]byte{0x00})
		mac.Write(data)
		mac.Write([]byte{byte(i)})
		out = mac.Sum(out)
	}
	return out[:bits/8]
}

// DerivePTK computes the pairwise transient key for the given PMK,
// authenticator/supplicant addresses and nonces (IEEE 802.11-2016 12.7.1.3).
func DerivePTK(pmk []byte, apAddr, staAddr net.HardwareAddr, anonce, snonce []byte) *PTK {
	data := make([]byte, 0, 76)
	data = append(data, min(apAddr, staAddr)...)
	data = append(data, max(apAddr, staAddr)...)
	data = append(data, min(anonce, snonce)...)
	data = append(data, max(anonce, snonce)...)

	raw := prf(pmk, []byte("Pairwise key expansion"), data, ptkLength*8)

	ptk := &PTK{TK: make([]byte, ptkLength-kckLength-kekLength)}
	copy(ptk.KCK[:], raw[:kckLength])
	copy(ptk.KEK[:], raw[kckLength:kckLength+kekLength])
	copy(ptk.TK, raw[kckLength+kekLength:])
	return ptk
}

// DerivePTKSHA256 is like DerivePTK but uses the KDF-HMAC-SHA256 of IEEE
// 802.11-2016 11.6.1.7.2, as required with SHA256-based AKMs (SAE). Unlike
// the SHA1 PRF, the requested key length is part of the KDF input, so tkLen
// must match the negotiated cipher's temporal key length (16 for CCMP).
func DerivePTKSHA256(pmk []byte, apAddr, staAddr net.HardwareAddr, anonce, snonce []byte, tkLen int) *PTK {
	data := make([]byte, 0, 76)
	data = append(data, min(apAddr, staAddr)...)
	data = append(data, max(apAddr, staAddr)...)
	data = append(data, min(anonce, snonce)...)
	data = append(data, max(anonce, snonce)...)

	bits := (kckLength + kekLength + tkLen) * 8
	raw := sha256PRF(pmk, "Pairwise key expansion", data, uint16(bits))

	ptk := &PTK{TK: make([]byte, tkLen)}
	copy(ptk.KCK[:], raw[:kckLength])
	copy(ptk.KEK[:], raw[kckLength:kckLength+kekLength])
	copy(ptk.TK, raw[kckLength+kekLength:kckLength+kekLength+tkLen])
	return ptk
}

// EAPOLMIC computes the key MIC for an EAPOL-Key frame (with the MIC field
// already zeroed) using the algorithm implied by the key descriptor version.
func EAPOLMIC(version int, kck [kckLength]byte, eapolFrame []byte) ([]byte, error) {
	switch version {
	case MICVersionAKMDefined, MICVersionAESCMAC:
		// version 0 means "AKM defined", which for SAE is AES-128-CMAC
		mic, err := aesCMAC(kck[:], eapolFrame)
		if err != nil {
			return nil, err
		}
		return mic[:], nil
	case MICVersionHMACSHA256:
		// the OWE AKM uses HMAC-SHA256 truncated to 16 bytes on version 0
		mac := hmac.New(sha256.New, kck[:])
		mac.Write(eapolFrame)
		return mac.Sum(nil)[:16], nil
	case MICVersionHMACMD5:
		mac := hmac.New(md5.New, kck[:])
		mac.Write(eapolFrame)
		return mac.Sum(nil), nil
	case MICVersionHMACSHA1:
		mac := hmac.New(sha1.New, kck[:])
		mac.Write(eapolFrame)
		return mac.Sum(nil)[:16], nil
	}
	return nil, fmt.Errorf("unsupported key descriptor version %d", version)
}

func min(a, b []byte) []byte {
	if bytes.Compare(a, b) <= 0 {
		return a
	}
	return b
}

func max(a, b []byte) []byte {
	if bytes.Compare(a, b) > 0 {
		return a
	}
	return b
}
