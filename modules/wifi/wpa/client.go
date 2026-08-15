package wpa

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// Security identifies the authentication scheme of a target network.
type Security int

const (
	SecurityOpen Security = iota
	SecurityWEP
	SecurityWPA
	SecurityWPA2
	SecurityWPA3
)

func (s Security) String() string {
	switch s {
	case SecurityOpen:
		return "OPEN"
	case SecurityWEP:
		return "WEP"
	case SecurityWPA:
		return "WPA"
	case SecurityWPA2:
		return "WPA2"
	case SecurityWPA3:
		return "WPA3"
	}
	return "UNKNOWN"
}

// Target describes the network a password attempt is made against.
type Target struct {
	BSSID    net.HardwareAddr
	ESSID    string
	Security Security
	// SecurityIE is the raw serialized security information element (RSN for
	// WPA2/WPA3, vendor IE for WPA) as advertised by the AP in its beacon or
	// probe response. It is mirrored back in the association request and used
	// as key data in message 2 of the 4-way handshake. Nil for WEP/open.
	SecurityIE []byte
}

// Transport abstracts the raw frame channel the Client talks over.
type Transport interface {
	// Send transmits a single raw 802.11 frame (radiotap header included).
	Send([]byte) error
	// Frames returns the stream of inbound frames.
	Frames() <-chan gopacket.Packet
}

// Client is a minimal 802.11 supplicant speaking raw frames, able to verify
// a password against a target network.
type Client struct {
	STA net.HardwareAddr
	Tx  Transport
	// Log, if set, is used for debug messages.
	Log func(format string, args ...any)
	// NoDeauth, when true, skips the deauthentication sent at the end of an
	// attempt (used by tests and by callers keeping the association).
	NoDeauth bool

	// LastStage records how far the last attempt got: "auth", "assoc",
	// "m1" (answered at least one M1) or "m3".
	LastStage string

	seq uint16
}

var (
	errTimeout    = errors.New("timeout")
	errDeauth     = errors.New("deauthenticated by AP")
	errWrongPass  = errors.New("wrong password")
	errRejected   = errors.New("rejected by AP")
	errChanClosed = errors.New("frame channel closed")
)

const (
	// maxM1Replays is the number of distinct M1 replay counters we answer
	// without getting M3 before declaring the password wrong. On the success
	// path M3 arrives right after the first valid M2, so three replays are
	// already a generous margin for lossy links.
	maxM1Replays = 3
)

func (c *Client) debug(format string, args ...any) {
	if c.Log != nil {
		c.Log(format, args...)
	}
}

func (c *Client) nextSeq() uint16 {
	c.seq++
	return c.seq
}

// send transmits a frame built by one of the packets constructors, which
// return (error, []byte).
func (c *Client) send(err error, frame []byte) error {
	if err != nil {
		return err
	}
	return c.Tx.Send(frame)
}

// wait scans inbound frames until match reports completion or an error, the
// timeout fires or the AP tears down the attempt with a deauthentication or
// disassociation frame.
func (c *Client) wait(ctx context.Context, t *Target, timeout time.Duration, match func(gopacket.Packet, *layers.Dot11) (bool, error)) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return errTimeout
		case pkt, ok := <-c.Tx.Frames():
			if !ok {
				return errChanClosed
			}
			ok, _, dot11 := packets.Dot11Parse(pkt)
			if !ok {
				continue
			}
			// ignore frames not from our target AP or not for us
			if !bytes.Equal(dot11.Address2, t.BSSID) || !bytes.Equal(dot11.Address1, c.STA) {
				continue
			}
			c.debug("rx %s from AP", dot11.Type)
			if dot11.Type == layers.Dot11TypeMgmtDeauthentication || dot11.Type == layers.Dot11TypeMgmtDisassociation {
				return errDeauth
			}
			if done, err := match(pkt, dot11); done || err != nil {
				return err
			}
		}
	}
}

// drain drops frames left over by a previous attempt (retransmitted M1s,
// stale deauthentications, ...).
func (c *Client) drain() {
	for {
		select {
		case <-c.Tx.Frames():
		default:
			return
		}
	}
}

// Attempt tries to authenticate and complete the key handshake of the target
// network with the given password. It returns true if the password was
// accepted by the AP. A false return with a nil error means the AP rejected
// the password (or did not answer), while a non-nil error indicates a local
// or transport problem.
func (c *Client) Attempt(ctx context.Context, t *Target, password string, timeout time.Duration) (bool, error) {
	c.debug("attempting %s (%s) with password %q", t.ESSID, t.BSSID, password)

	// let stale traffic from a previous attempt arrive and drop it
	c.drain()
	time.Sleep(75 * time.Millisecond)
	c.drain()

	var pmk []byte
	var err error

	switch t.Security {
	case SecurityWEP:
		return c.attemptWEP(ctx, t, password, timeout)
	case SecurityWPA3:
		if pmk, err = c.authenticateSAE(ctx, t, password, timeout); err != nil {
			// errSAEH2E and transport errors are hard errors, everything
			// else is just a negative verdict
			if _, herr := c.mapAuthError(err); herr != nil {
				return false, herr
			}
			return false, nil
		}
	case SecurityWPA, SecurityWPA2:
		if err = c.authenticateOpen(ctx, t, timeout); err != nil {
			return c.mapAuthError(err)
		}
		if pmk, err = PMK(password, t.ESSID); err != nil {
			return false, err
		}
	default:
		return false, fmt.Errorf("unsupported security %s", t.Security)
	}

	c.LastStage = "auth"
	if err = c.associate(ctx, t, timeout); err != nil {
		return c.mapAuthError(err)
	}
	c.LastStage = "assoc"
	// leave the AP in a clean state whatever the verdict is
	if !c.NoDeauth {
		defer c.deauthenticate(t)
	}

	return c.handshake(ctx, t, pmk, timeout)
}

// mapAuthError maps AP-side rejections to a simple negative verdict and keeps
// local/transport failures as errors.
func (c *Client) mapAuthError(err error) (bool, error) {
	if err == nil {
		return true, nil
	}
	if errors.Is(err, errTimeout) || errors.Is(err, errDeauth) || errors.Is(err, errWrongPass) ||
		errors.Is(err, errRejected) || errors.Is(err, errChanClosed) {
		c.debug("attempt failed: %v", err)
		return false, nil
	}
	return false, err
}

// authenticateOpen performs an open-system authentication exchange.
func (c *Client) authenticateOpen(ctx context.Context, t *Target, timeout time.Duration) error {
	for retry := 0; retry < 2; retry++ {
		if err := c.send(packets.NewDot11Authentication(c.STA, t.BSSID, layers.Dot11AlgorithmOpen, 1, nil, c.nextSeq())); err != nil {
			return err
		}

		err := c.wait(ctx, t, timeout, func(pkt gopacket.Packet, dot11 *layers.Dot11) (bool, error) {
			ok, auth := packets.Dot11ParseAuthFrame(pkt, dot11, t.BSSID, c.STA)
			if !ok || auth.Algorithm != layers.Dot11AlgorithmOpen || auth.Transaction != 2 {
				return false, nil
			}
			if auth.Status != layers.Dot11StatusSuccess {
				return true, fmt.Errorf("%w: open authentication status %v", errRejected, auth.Status)
			}
			return true, nil
		})
		if err == nil {
			return nil
		} else if !errors.Is(err, errTimeout) && !errors.Is(err, errDeauth) {
			return err
		}
	}
	return errTimeout
}

// associate sends an association request mirroring the target security IE and
// waits for a successful association response.
func (c *Client) associate(ctx context.Context, t *Target, timeout time.Duration) error {
	for retry := 0; retry < 2; retry++ {
		if err := c.send(packets.NewDot11AssociationRequestEx(c.STA, t.BSSID, t.ESSID, c.nextSeq(), t.SecurityIE)); err != nil {
			return err
		}

		err := c.wait(ctx, t, timeout, func(pkt gopacket.Packet, dot11 *layers.Dot11) (bool, error) {
			ok, status, aid := packets.Dot11ParseAssocResp(pkt, dot11, t.BSSID, c.STA)
			if !ok {
				return false, nil
			}
			if status != layers.Dot11StatusSuccess {
				return true, fmt.Errorf("%w: association status %v", errRejected, status)
			}
			c.debug("associated to %s (aid 0x%x)", t.BSSID, aid)
			return true, nil
		})
		if err == nil {
			return nil
		} else if !errors.Is(err, errTimeout) && !errors.Is(err, errDeauth) {
			return err
		}
	}
	return errTimeout
}

// handshake runs the 4-way handshake far enough to know whether the PMK is
// correct: we answer message 1 with a MICed message 2 and wait for message 3.
//
// Since our frames are not ACKed at the PHY level in monitor mode, APs
// retransmit M1 aggressively (often with the same replay counter). We resend
// M2 for every M1 copy; distinct replay counters are counted and the password
// is declared wrong after maxM1Replays of them without receiving M3.
func (c *Client) handshake(ctx context.Context, t *Target, pmk []byte, timeout time.Duration) (bool, error) {
	snonce, err := NewSNonce()
	if err != nil {
		return false, err
	}

	// nudge APs that wait for an EAPOL-Start before sending message 1
	eapolStart := []byte{0x02, 0x01, 0x00, 0x00} // EAPOL v2, type start, len 0
	if err := c.send(packets.NewDot11EAPOLFrame(c.STA, t.BSSID, c.nextSeq(), eapolStart)); err != nil {
		return false, err
	}

	var ptk *PTK
	micVersion := MICVersionHMACSHA1

	sendM2 := func(m1 *layers.EAPOLKey) error {
		micVersion = int(m1.KeyDescriptorVersion)
		if t.Security == SecurityWPA3 {
			// SAE is a SHA256-based AKM: KDF-HMAC-SHA256 for the PTK
			// (16 bytes temporal key: WPA3 mandates CCMP-128)
			ptk = DerivePTKSHA256(pmk, t.BSSID, c.STA, m1.Nonce, snonce, 16)
		} else {
			ptk = DerivePTK(pmk, t.BSSID, c.STA, m1.Nonce, snonce)
		}
		c.debug("answering M1 from %s (anonce:%x replay:%d version:%d)", t.BSSID, m1.Nonce, m1.ReplayCounter, micVersion)
		m2, err := BuildEAPOLM2(m1, micVersion, snonce, t.SecurityIE, ptk.KCK)
		if err != nil {
			return err
		}
		return c.send(packets.NewDot11EAPOLFrame(c.STA, t.BSSID, c.nextSeq(), m2))
	}

	lastReplay := uint64(0)
	distinctReplays := 0
	err = c.wait(ctx, t, timeout, func(pkt gopacket.Packet, dot11 *layers.Dot11) (bool, error) {
		ok, key, _, _ := packets.Dot11ParseEAPOL(pkt, dot11)
		if !ok {
			return false, nil
		}
		if IsEAPOLM1(key) {
			c.LastStage = "m1"
			if key.ReplayCounter != lastReplay {
				lastReplay = key.ReplayCounter
				distinctReplays++
				if distinctReplays > maxM1Replays {
					return true, errWrongPass
				}
			}
			if err := sendM2(key); err != nil {
				return true, err
			}
			return false, nil
		}
		if IsEAPOLM3(key) {
			if ptk == nil || !VerifyEAPOLMIC(pkt, key, micVersion, ptk.KCK) {
				return true, errWrongPass
			}
			return true, nil
		}
		return false, nil
	})
	if err != nil {
		return c.mapAuthError(err)
	}

	c.LastStage = "m3"
	c.debug("got valid M3 from %s - password is correct", t.BSSID)
	return true, nil
}

// deauthenticate sends a deauthentication frame to the AP, best effort.
func (c *Client) deauthenticate(t *Target) {
	if err, frame := packets.NewDot11Deauth(t.BSSID, c.STA, t.BSSID, c.nextSeq()); err == nil {
		_ = c.Tx.Send(frame)
	}
}
