package wpa

import "encoding/binary"

// Suite type identifiers (OUI 00:0F:AC for RSN, 00:50:F2 for WPA).
const (
	CipherTKIP = 2
	CipherCCMP = 4
	AKMPSK     = 2
	AKMSAE     = 8
)

var (
	rsnOUI = []byte{0x00, 0x0f, 0xac}
	wpaOUI = []byte{0x00, 0x50, 0xf2}
)

// BuildRSNIE builds a client-side RSN information element advertising a
// single pairwise cipher and a single key management suite, as sent in our
// association request and echoed as key data in message 2 of the handshake.
// pmfCapable sets the MFPC bit in the RSN capabilities (required for SAE).
func BuildRSNIE(groupCipher, pairwiseCipher, akm byte, pmfCapable bool) []byte {
	body := make([]byte, 0, 20)
	body = binary.LittleEndian.AppendUint16(body, 1) // version
	body = append(body, rsnOUI...)
	body = append(body, groupCipher)
	body = binary.LittleEndian.AppendUint16(body, 1) // 1 pairwise cipher
	body = append(body, rsnOUI...)
	body = append(body, pairwiseCipher)
	body = binary.LittleEndian.AppendUint16(body, 1) // 1 AKM
	body = append(body, rsnOUI...)
	body = append(body, akm)
	caps := uint16(0)
	if pmfCapable {
		caps = 0x0080 // MFPC
	}
	body = binary.LittleEndian.AppendUint16(body, caps)

	ie := []byte{0x30, byte(len(body))}
	return append(ie, body...)
}

// BuildWPAIE builds a client-side WPA vendor information element advertising
// a single pairwise cipher and PSK key management.
func BuildWPAIE(groupCipher, pairwiseCipher byte) []byte {
	body := make([]byte, 0, 22)
	body = append(body, wpaOUI...)
	body = append(body, 0x01)                        // vendor IE type: WPA
	body = binary.LittleEndian.AppendUint16(body, 1) // version
	body = append(body, wpaOUI...)
	body = append(body, groupCipher)
	body = binary.LittleEndian.AppendUint16(body, 1) // 1 pairwise cipher
	body = append(body, wpaOUI...)
	body = append(body, pairwiseCipher)
	body = binary.LittleEndian.AppendUint16(body, 1) // 1 AKM
	body = append(body, wpaOUI...)
	body = append(body, AKMPSK)

	ie := []byte{0xdd, byte(len(body))}
	return append(ie, body...)
}
