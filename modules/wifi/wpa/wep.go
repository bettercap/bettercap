package wpa

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// wepParseKey parses a WEP key from its textual form: 5 (WEP40) or 13
// (WEP104) ASCII characters, or 10/26 hex digits.
func wepParseKey(password string) ([]byte, error) {
	if raw, err := hex.DecodeString(password); err == nil && (len(raw) == 5 || len(raw) == 13) {
		return raw, nil
	}
	if len(password) == 5 || len(password) == 13 {
		return []byte(password), nil
	}
	return nil, fmt.Errorf("invalid WEP key %q: must be 5/13 ASCII chars or 10/26 hex digits", password)
}

// wepEncryptChallenge builds the WEP-encrypted body of authentication
// transaction 3: IV || RC4(IV || key, auth header || challenge IE || ICV).
func wepEncryptChallenge(key, challenge []byte) ([]byte, error) {
	// fixed authentication header: shared-key algorithm, transaction 3, success
	plain := make([]byte, 0, 6+2+len(challenge)+4)
	plain = binary.LittleEndian.AppendUint16(plain, uint16(layers.Dot11AlgorithmSharedKey))
	plain = binary.LittleEndian.AppendUint16(plain, 3)
	plain = binary.LittleEndian.AppendUint16(plain, 0)
	// challenge text IE
	plain = append(plain, byte(16), byte(len(challenge)))
	plain = append(plain, challenge...)
	// ICV
	plain = binary.LittleEndian.AppendUint32(plain, crc32.ChecksumIEEE(plain))

	var iv [3]byte
	if _, err := rand.Read(iv[:]); err != nil {
		return nil, err
	}

	rc4Key := append(append([]byte{}, iv[:]...), key...)
	cipher, err := newRC4(rc4Key)
	if err != nil {
		return nil, err
	}

	// body = IV(3) || keyid(1) || ciphertext
	body := make([]byte, 0, 4+len(plain))
	body = append(body, iv[:]...)
	body = append(body, 0x00) // key index 0
	crypted := make([]byte, len(plain))
	cipher.XORKeyStream(crypted, plain)
	body = append(body, crypted...)
	return body, nil
}

// attemptWEP verifies a WEP key by performing the shared-key authentication
// exchange: the AP accepts our encrypted challenge response only if the key
// is correct. A wrong key fails the ICV check on the AP side and is silently
// dropped, so a timeout means "wrong key".
func (c *Client) attemptWEP(ctx context.Context, t *Target, password string, timeout time.Duration) (bool, error) {
	key, err := wepParseKey(password)
	if err != nil {
		return false, err
	}

	// auth exchanges take milliseconds; a full timeout only means "wrong"
	if timeout > 1500*time.Millisecond {
		timeout = 1500 * time.Millisecond
	}

	// transaction 1: shared-key authentication request
	if err := c.send(packets.NewDot11Authentication(c.STA, t.BSSID, layers.Dot11AlgorithmSharedKey, 1, nil, c.nextSeq())); err != nil {
		return false, err
	}

	// transaction 2: challenge text from the AP
	var challenge []byte
	err = c.wait(ctx, t, timeout, func(pkt gopacket.Packet, dot11 *layers.Dot11) (bool, error) {
		ok, auth := packets.Dot11ParseAuthFrame(pkt, dot11, t.BSSID, c.STA)
		if !ok || auth.Algorithm != layers.Dot11AlgorithmSharedKey || auth.Transaction != 2 {
			return false, nil
		}
		if auth.Status != layers.Dot11StatusSuccess {
			return true, fmt.Errorf("%w: shared-key authentication status %v", errRejected, auth.Status)
		}
		if len(auth.Challenge) == 0 {
			return true, fmt.Errorf("%w: no challenge text in shared-key authentication", errRejected)
		}
		challenge = auth.Challenge
		return true, nil
	})
	if err != nil {
		return c.mapAuthError(err)
	}

	// transaction 3: encrypted challenge response
	body, err := wepEncryptChallenge(key, challenge)
	if err != nil {
		return false, err
	}
	if err := c.send(packets.NewDot11WEPAuthentication(c.STA, t.BSSID, body, c.nextSeq())); err != nil {
		return false, err
	}

	// transaction 4: the AP accepts only if we used the correct key
	err = c.wait(ctx, t, timeout, func(pkt gopacket.Packet, dot11 *layers.Dot11) (bool, error) {
		ok, auth := packets.Dot11ParseAuthFrame(pkt, dot11, t.BSSID, c.STA)
		if !ok || auth.Algorithm != layers.Dot11AlgorithmSharedKey || auth.Transaction != 4 {
			return false, nil
		}
		if auth.Status != layers.Dot11StatusSuccess {
			return true, errWrongPass
		}
		return true, nil
	})
	if err != nil {
		return c.mapAuthError(err)
	}

	c.debug("shared-key authentication with %s succeeded - key is correct", t.BSSID)
	return true, nil
}
