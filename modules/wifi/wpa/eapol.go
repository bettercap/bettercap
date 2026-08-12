package wpa

import (
	"bytes"
	"crypto/rand"
	"fmt"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

const (
	// eapolVersion is the EAPOL protocol version we advertise.
	eapolVersion = 1
	// eapolKeyFrameLen is the length of the EAPOL-Key descriptor body,
	// without the key data (same as gopacket's internal constant).
	eapolKeyFrameLen = 95
	// micOffset is the offset of the MIC field inside a serialized EAPOL PDU.
	micOffset = 4 + 77
	// nonceLength is the length in bytes of ANonce/SNonce.
	nonceLength = 32
)

// IsEAPOLM1 returns true if the key frame is message 1 of the 4-way
// handshake (ANonce from the AP).
func IsEAPOLM1(key *layers.EAPOLKey) bool {
	return key.KeyType == layers.EAPOLKeyTypePairwise && key.KeyACK && !key.KeyMIC && !key.Install
}

// IsEAPOLM3 returns true if the key frame is message 3 of the 4-way
// handshake (install + ACK + MIC from the AP).
func IsEAPOLM3(key *layers.EAPOLKey) bool {
	return key.KeyType == layers.EAPOLKeyTypePairwise && key.KeyACK && key.KeyMIC && key.Install
}

// NewSNonce generates a random supplicant nonce.
func NewSNonce() ([]byte, error) {
	snonce := make([]byte, nonceLength)
	if _, err := rand.Read(snonce); err != nil {
		return nil, fmt.Errorf("could not generate snonce: %v", err)
	}
	return snonce, nil
}

// eapolKeyPDU serializes an EAPOL + EAPOL-Key pair into a raw PDU.
func eapolKeyPDU(key *layers.EAPOLKey) ([]byte, error) {
	eap := &layers.EAPOL{
		Version: eapolVersion,
		Type:    layers.EAPOLTypeKey,
		Length:  uint16(eapolKeyFrameLen + len(key.EncryptedKeyData)),
	}
	key.KeyDataLength = uint16(len(key.EncryptedKeyData))

	buf := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(buf, gopacket.SerializeOptions{}, eap, key); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// BuildEAPOLM2 builds message 2 of the 4-way handshake answering the given M1.
// micVersion is the key descriptor version to use (and therefore the MIC
// algorithm), keyData is the security IE (RSN or WPA) we sent in the
// association request.
func BuildEAPOLM2(m1 *layers.EAPOLKey, micVersion int, snonce, keyData []byte, kck [16]byte) ([]byte, error) {
	m2 := &layers.EAPOLKey{
		KeyDescriptorType:    m1.KeyDescriptorType,
		KeyDescriptorVersion: layers.EAPOLKeyDescriptorVersion(micVersion),
		KeyType:              layers.EAPOLKeyTypePairwise,
		KeyMIC:               true,
		KeyLength:            m1.KeyLength,
		ReplayCounter:        m1.ReplayCounter,
		Nonce:                snonce,
		IV:                   make([]byte, 16),
		MIC:                  make([]byte, 16),
		EncryptedKeyData:     keyData,
	}

	// serialize with a zeroed MIC, compute the MIC, fill it in
	pdu, err := eapolKeyPDU(m2)
	if err != nil {
		return nil, err
	}
	mic, err := EAPOLMIC(micVersion, kck, pdu)
	if err != nil {
		return nil, err
	}
	copy(pdu[micOffset:micOffset+16], mic)

	return pdu, nil
}

// rawEAPOLPDU rebuilds the raw EAPOL PDU bytes of a received packet (the MIC
// field included), so that it can be verified.
func rawEAPOLPDU(packet gopacket.Packet) []byte {
	eapolLayer := packet.Layer(layers.LayerTypeEAPOL)
	if eapolLayer == nil {
		return nil
	}
	eapol := eapolLayer.(*layers.EAPOL)
	raw := make([]byte, 0, len(eapol.Contents)+len(eapol.Payload))
	raw = append(raw, eapol.Contents...)
	raw = append(raw, eapol.Payload...)
	return raw
}

// VerifyEAPOLMIC verifies the MIC of a received EAPOL-Key frame.
func VerifyEAPOLMIC(packet gopacket.Packet, key *layers.EAPOLKey, micVersion int, kck [16]byte) bool {
	raw := rawEAPOLPDU(packet)
	if len(raw) < micOffset+16 {
		return false
	}

	// zero the MIC field and recompute
	zeroed := make([]byte, len(raw))
	copy(zeroed, raw)
	for i := micOffset; i < micOffset+16; i++ {
		zeroed[i] = 0
	}

	mic, err := EAPOLMIC(micVersion, kck, zeroed)
	if err != nil {
		return false
	}
	return bytes.Equal(mic, raw[micOffset:micOffset+16])
}
