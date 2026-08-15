package wpa

import (
	"context"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// SAE (Simultaneous Authentication of Equals, IEEE 802.11-2016 12.4) client
// side, finite cyclic group 19 (NIST P-256), hunting-and-pecking PWE
// derivation. Hash-to-element (H2E) is not supported.

const (
	saeGroup             = 19
	saePrimeLen          = 32
	saeStatusAntiClog    = 76
	saeStatusH2ERequired = 126
	saeAntiClogTokenEID  = 93
	saeMaxPWELoop        = 200
)

var (
	errSAEH2E = errors.New("AP requires SAE hash-to-element (H2E), not supported")

	p256Curve = elliptic.P256()
	p256P     = p256Curve.Params().P
	p256N     = p256Curve.Params().N
	p256B     = p256Curve.Params().B
)

// saeState holds the ephemeral state of one SAE exchange.
type saeState struct {
	pweX, pweY *big.Int
	rand       *big.Int
	scalar     *big.Int
	elemX      *big.Int
	elemY      *big.Int

	peerScalar *big.Int
	peerElemX  *big.Int
	peerElemY  *big.Int

	kck []byte
	pmk []byte
}

// sha256PRF is the key derivation function of IEEE 802.11-2016 11.6.1.7.2.
func sha256PRF(key []byte, label string, context []byte, bits uint16) []byte {
	out := make([]byte, 0, bits/8+sha256.Size)
	var tmp [4]byte
	for counter := uint16(1); len(out) < int(bits+7)/8; counter++ {
		mac := hmac.New(sha256.New, key)
		binary.LittleEndian.PutUint16(tmp[0:2], counter)
		mac.Write(tmp[0:2])
		mac.Write([]byte(label))
		mac.Write(context)
		binary.LittleEndian.PutUint16(tmp[0:2], bits)
		mac.Write(tmp[0:2])
		out = mac.Sum(out)
	}
	return out[:(bits+7)/8]
}

func pad32(v *big.Int) []byte {
	return v.FillBytes(make([]byte, saePrimeLen))
}

// randomScalar returns a random value in [2, n).
func randomScalar(n *big.Int) (*big.Int, error) {
	for {
		v, err := rand.Int(rand.Reader, n)
		if err != nil {
			return nil, err
		}
		if v.Cmp(big.NewInt(1)) > 0 {
			return v, nil
		}
	}
}

// saeDerivePWE derives the password element with the hunting-and-pecking
// algorithm (IEEE 802.11-2016 12.4.4.2.2).
func saeDerivePWE(password string, sta, bssid net.HardwareAddr) (*big.Int, *big.Int, error) {
	addrs := make([]byte, 0, 12)
	addrs = append(addrs, max(sta, bssid)...)
	addrs = append(addrs, min(sta, bssid)...)

	pMinus3 := new(big.Int).Sub(p256P, big.NewInt(3))
	sqrtExp := new(big.Int).Add(p256P, big.NewInt(1))
	sqrtExp.Rsh(sqrtExp, 2) // (p+1)/4, valid since p = 3 mod 4
	legendreExp := new(big.Int).Sub(p256P, big.NewInt(1))
	legendreExp.Rsh(legendreExp, 1) // (p-1)/2

	primeBin := pad32(p256P)

	for counter := byte(1); ; counter++ {
		if counter > saeMaxPWELoop {
			return nil, nil, errors.New("could not derive SAE password element")
		}

		// pwd-seed = H(MAX(A1,A2) || MIN(A1,A2), base || counter)
		mac := hmac.New(sha256.New, addrs)
		mac.Write([]byte(password))
		mac.Write([]byte{counter})
		seed := mac.Sum(nil)

		// pwd-value = KDF-256(pwd-seed, "SAE Hunting and Pecking", p)
		pwdValue := new(big.Int).SetBytes(sha256PRF(seed, "SAE Hunting and Pecking", primeBin, 256))
		if pwdValue.Cmp(p256P) >= 0 {
			continue
		}

		// y^2 = x^3 - 3x + b (mod p), accept only quadratic residues
		x := pwdValue
		y2 := new(big.Int).Mul(x, x)
		y2.Mul(y2, x)
		t := new(big.Int).Mul(pMinus3, x)
		y2.Add(y2, t)
		y2.Add(y2, p256B)
		y2.Mod(y2, p256P)

		if new(big.Int).Exp(y2, legendreExp, p256P).Cmp(big.NewInt(1)) != 0 {
			continue
		}

		// y = sqrt(y^2), pick the root matching the seed parity
		y := new(big.Int).Exp(y2, sqrtExp, p256P)
		if int(seed[sha256.Size-1]&1) != int(y.Bit(0)) {
			y.Sub(p256P, y)
		}
		return x, y, nil
	}
}

// saeCommitFrom builds the commit state from explicit rand/mask values
// (kept separate from saePrepareCommit for deterministic testing).
func saeCommitFrom(pweX, pweY, randInt, maskInt *big.Int) (*saeState, error) {
	scalar := new(big.Int).Add(randInt, maskInt)
	scalar.Mod(scalar, p256N)
	if scalar.Cmp(big.NewInt(1)) <= 0 {
		return nil, errors.New("invalid commit scalar")
	}
	// COMMIT-ELEMENT = inverse(mask * PWE)
	elemX, elemY := p256Curve.ScalarMult(pweX, pweY, maskInt.Bytes())
	if elemX == nil {
		return nil, errors.New("invalid commit element")
	}
	elemY = elemY.Sub(p256P, elemY)
	elemY.Mod(elemY, p256P)
	return &saeState{
		pweX: pweX, pweY: pweY,
		rand: randInt, scalar: scalar,
		elemX: elemX, elemY: elemY,
	}, nil
}

// saePrepareCommit derives the PWE and the commit scalar/element for the
// given password (IEEE 802.11-2016 12.4.4.2.3).
func saePrepareCommit(password string, sta, bssid net.HardwareAddr) (*saeState, error) {
	pweX, pweY, err := saeDerivePWE(password, sta, bssid)
	if err != nil {
		return nil, err
	}

	for {
		randInt, err := randomScalar(p256N)
		if err != nil {
			return nil, err
		}
		maskInt, err := randomScalar(p256N)
		if err != nil {
			return nil, err
		}
		if s, err := saeCommitFrom(pweX, pweY, randInt, maskInt); err == nil {
			return s, nil
		}
	}
}

// commitBody serializes our commit payload: group || scalar || element.
func (s *saeState) commitBody(token []byte) []byte {
	body := make([]byte, 0, 2+len(token)+3*saePrimeLen)
	body = binary.LittleEndian.AppendUint16(body, saeGroup)
	body = append(body, token...)
	body = append(body, pad32(s.scalar)...)
	body = append(body, pad32(s.elemX)...)
	body = append(body, pad32(s.elemY)...)
	return body
}

// parsePeerCommit parses the AP commit payload: group || scalar || element,
// or group || anti-clogging token IE when status is 76.
func (s *saeState) parsePeerCommit(body []byte) (token []byte, err error) {
	if len(body) < 2 {
		return nil, errors.New("truncated SAE commit")
	}
	if group := binary.LittleEndian.Uint16(body[0:2]); group != saeGroup {
		return nil, fmt.Errorf("unsupported SAE group %d", group)
	}
	body = body[2:]

	if len(body) < 3*saePrimeLen {
		// anti-clogging token is carried in an extension IE (255/93)
		for len(body) >= 4 && body[0] == 255 && int(body[1]) <= len(body)-2 {
			if body[2] == saeAntiClogTokenEID {
				return body[3 : 2+int(body[1])], nil
			}
			body = body[2+int(body[1]):]
		}
		return nil, errors.New("truncated SAE commit payload")
	}

	s.peerScalar = new(big.Int).SetBytes(body[:saePrimeLen])
	s.peerElemX = new(big.Int).SetBytes(body[saePrimeLen : 2*saePrimeLen])
	s.peerElemY = new(big.Int).SetBytes(body[2*saePrimeLen : 3*saePrimeLen])

	// validate: 1 < scalar < r, element on the curve
	if s.peerScalar.Cmp(big.NewInt(1)) <= 0 || s.peerScalar.Cmp(p256N) >= 0 {
		return nil, errors.New("invalid peer commit scalar")
	}
	if !p256Curve.IsOnCurve(s.peerElemX, s.peerElemY) {
		return nil, errors.New("peer commit element is not on the curve")
	}
	return nil, nil
}

// deriveKeys computes K, the keyseed, KCK and PMK (IEEE 802.11-2016
// 12.4.4.2.3 and 12.4.4.2.4).
func (s *saeState) deriveKeys() error {
	// K = rand * (peer-scalar * PWE + PEER-COMMIT-ELEMENT)
	x, y := p256Curve.ScalarMult(s.pweX, s.pweY, s.peerScalar.Bytes())
	if x == nil {
		return errors.New("invalid SAE intermediate point")
	}
	x, y = p256Curve.Add(x, y, s.peerElemX, s.peerElemY)
	if x == nil {
		return errors.New("invalid SAE intermediate point")
	}
	kx, _ := p256Curve.ScalarMult(x, y, s.rand.Bytes())
	if kx == nil {
		return errors.New("SAE shared secret is the point at infinity")
	}
	k := pad32(kx)

	// keyseed = H(0, k)
	zero := make([]byte, sha256.Size)
	mac := hmac.New(sha256.New, zero)
	mac.Write(k)
	keyseed := mac.Sum(nil)

	// KCK || PMK = KDF-512(keyseed, "SAE KCK and PMK",
	//                      (commit-scalar + peer-commit-scalar) mod r)
	sum := new(big.Int).Add(s.scalar, s.peerScalar)
	sum.Mod(sum, p256N)
	keys := sha256PRF(keyseed, "SAE KCK and PMK", pad32(sum), 512)

	s.kck = keys[:sha256.Size]
	s.pmk = keys[sha256.Size:]
	return nil
}

// saeConfirmToken computes an SAE confirm token:
// CN(KCK, send-confirm, scalar1, element1, scalar2, element2).
func saeConfirmToken(kck []byte, sendConfirm uint16, scalar1, elem1, scalar2, elem2 []byte) []byte {
	mac := hmac.New(sha256.New, kck)
	var sc [2]byte
	binary.LittleEndian.PutUint16(sc[:], sendConfirm)
	mac.Write(sc[:])
	mac.Write(scalar1)
	mac.Write(elem1)
	mac.Write(scalar2)
	mac.Write(elem2)
	return mac.Sum(nil)
}

// confirmBody serializes our confirm payload: send-confirm || token. The
// first (and only) confirm we send has send-confirm 1.
func (s *saeState) confirmBody() []byte {
	token := saeConfirmToken(s.kck, 1,
		pad32(s.scalar), append(pad32(s.elemX), pad32(s.elemY)...),
		pad32(s.peerScalar), append(pad32(s.peerElemX), pad32(s.peerElemY)...))
	body := make([]byte, 0, 2+sha256.Size)
	body = binary.LittleEndian.AppendUint16(body, 1)
	body = append(body, token...)
	return body
}

// verifyPeerConfirm verifies the AP confirm token. peerSendConfirm is the
// counter received in the AP confirm frame.
func (s *saeState) verifyPeerConfirm(peerSendConfirm uint16, token []byte) bool {
	want := saeConfirmToken(s.kck, peerSendConfirm,
		pad32(s.peerScalar), append(pad32(s.peerElemX), pad32(s.peerElemY)...),
		pad32(s.scalar), append(pad32(s.elemX), pad32(s.elemY)...))
	return hmac.Equal(want, token)
}

// authenticateSAE performs the SAE authentication exchange and returns the
// resulting PMK. errWrongPass is returned if the AP confirm does not verify,
// which means the password (and therefore the PMK) differs.
func (c *Client) authenticateSAE(ctx context.Context, t *Target, password string, timeout time.Duration) ([]byte, error) {
	state, err := saePrepareCommit(password, c.STA, t.BSSID)
	if err != nil {
		return nil, err
	}

	// commit exchange, with anti-clogging token support
	var token []byte
	for retry := 0; retry < 2; retry++ {
		body := state.commitBody(token)
		if err := c.send(packets.NewDot11Authentication(c.STA, t.BSSID, packets.Dot11AlgorithmSAE, 1, body, c.nextSeq())); err != nil {
			return nil, err
		}

		gotCommit := false
		err = c.wait(ctx, t, timeout, func(pkt gopacket.Packet, dot11 *layers.Dot11) (bool, error) {
			ok, auth := packets.Dot11ParseAuthFrame(pkt, dot11, t.BSSID, c.STA)
			if !ok || auth.Algorithm != packets.Dot11AlgorithmSAE || auth.Transaction != 1 {
				return false, nil
			}
			switch auth.Status {
			case layers.Dot11StatusSuccess:
			case saeStatusAntiClog:
				// resend our commit with the token the AP gave us
				tok, perr := state.parsePeerCommit(auth.Body)
				if perr != nil || len(tok) == 0 {
					return true, errors.New("bad SAE anti-clogging token")
				}
				token = tok
				c.debug("AP requested anti-clogging token, resending commit")
				if err := c.send(packets.NewDot11Authentication(c.STA, t.BSSID, packets.Dot11AlgorithmSAE, 1, state.commitBody(token), c.nextSeq())); err != nil {
					return true, err
				}
				return false, nil
			case saeStatusH2ERequired:
				return true, errSAEH2E
			default:
				return true, fmt.Errorf("%w: SAE commit status %v", errRejected, auth.Status)
			}
			if _, err := state.parsePeerCommit(auth.Body); err != nil {
				return true, err
			}
			gotCommit = true
			return true, nil
		})
		if err != nil {
			if errors.Is(err, errTimeout) {
				continue
			}
			return nil, err
		}
		if gotCommit {
			break
		}
	}
	if state.peerScalar == nil {
		return nil, errTimeout
	}

	if err := state.deriveKeys(); err != nil {
		return nil, err
	}

	// confirm exchange, with one retry since frames get lost on noisy links
	for retry := 0; retry < 2; retry++ {
		if err := c.send(packets.NewDot11Authentication(c.STA, t.BSSID, packets.Dot11AlgorithmSAE, 2, state.confirmBody(), c.nextSeq())); err != nil {
			return nil, err
		}

		err = c.wait(ctx, t, timeout, func(pkt gopacket.Packet, dot11 *layers.Dot11) (bool, error) {
			ok, auth := packets.Dot11ParseAuthFrame(pkt, dot11, t.BSSID, c.STA)
			if !ok || auth.Algorithm != packets.Dot11AlgorithmSAE || auth.Transaction != 2 {
				return false, nil
			}
			if auth.Status != layers.Dot11StatusSuccess {
				return true, fmt.Errorf("%w: SAE confirm status %v", errRejected, auth.Status)
			}
			if len(auth.Body) < 2+sha256.Size {
				return true, errors.New("truncated SAE confirm")
			}
			peerSC := binary.LittleEndian.Uint16(auth.Body[0:2])
			if !state.verifyPeerConfirm(peerSC, auth.Body[2:2+sha256.Size]) {
				return true, errWrongPass
			}
			return true, nil
		})
		if err == nil {
			break
		} else if !errors.Is(err, errTimeout) {
			return nil, err
		}
	}
	if err != nil {
		return nil, err
	}

	c.debug("SAE authentication with %s completed", t.BSSID)
	return state.pmk, nil
}

// ---------------------------------------------------------------------------
// AP (authenticator) side, used by the rogue AP. The exchange is symmetric:
// the peer is the client.
// ---------------------------------------------------------------------------

// SAEServer is the authenticator side of one SAE exchange, driven frame by
// frame by the caller.
type SAEServer struct {
	state          *saeState
	peerSendConf   uint16
	peerConfirmTok []byte
	valid          bool
}

// NewSAEServer prepares our commit for the given password. The exchange is
// address-symmetric: client and bssid are the two MACs of the association.
func NewSAEServer(password string, client, bssid net.HardwareAddr) (*SAEServer, error) {
	state, err := saePrepareCommit(password, client, bssid)
	if err != nil {
		return nil, err
	}
	return &SAEServer{state: state}, nil
}

// CommitBody returns our commit payload (group || scalar || element), sent in
// an authentication frame with transaction sequence 1.
func (s *SAEServer) CommitBody() []byte {
	return s.state.commitBody(nil)
}

// ProcessClientCommit parses the client's commit and derives KCK/PMK.
func (s *SAEServer) ProcessClientCommit(body []byte) error {
	if _, err := s.state.parsePeerCommit(body); err != nil {
		return err
	}
	return s.state.deriveKeys()
}

// ProcessClientConfirm parses and verifies the client's confirm. With a
// mismatched password the verification fails: the caller decides whether to
// try another password on the client's next retry (online dictionary attack:
// the confirm proves knowledge of the PWE, one guess per exchange).
func (s *SAEServer) ProcessClientConfirm(body []byte) bool {
	if len(body) < 2+sha256.Size {
		return false
	}
	s.peerSendConf = binary.LittleEndian.Uint16(body[0:2])
	s.peerConfirmTok = body[2 : 2+sha256.Size]
	s.valid = s.state.verifyPeerConfirm(s.peerSendConf, s.peerConfirmTok)
	return s.valid
}

// ConfirmBody returns our confirm payload, sent in an authentication frame
// with transaction sequence 2.
func (s *SAEServer) ConfirmBody() []byte {
	return s.state.confirmBody()
}

// Valid reports whether the client's confirm verified: the passwords match.
func (s *SAEServer) Valid() bool { return s.valid }

// PMK returns the derived pairwise master key, or nil before the client's
// commit was processed.
func (s *SAEServer) PMK() []byte {
	if s.state.kck == nil {
		return nil
	}
	return s.state.pmk
}
