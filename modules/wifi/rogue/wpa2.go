package rogue

import (
	"bytes"
	"crypto/rand"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/modules/wifi/wpa"
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

// keySuite selects the 4-way flavor of a link.
type keySuite int

const (
	suiteWPA2   keySuite = iota // SHA1 PRF, HMAC-SHA1 MIC, descriptor 2
	suiteSAE                    // SHA-256 KDF, AES-CMAC MIC, descriptor 0 (AKM-defined)
	suiteOWE                    // SHA-256 KDF, HMAC-SHA256 MIC, descriptor 0 (AKM-defined)
	suitePSK256                 // SHA-256 KDF, AES-CMAC MIC, descriptor 3 (PSK-SHA256 AKM)
)

// wpa2State holds the per-client key material and counters of the full WPA2
// authenticator (used when wifi.rogue.password is set).
type wpa2State struct {
	pmk       []byte
	suite     keySuite
	anonce    []byte
	replay    uint64
	ptk       *wpa.PTK
	pn        uint64 // pairwise packet number for TX
	m3        []byte // last sent M3 frame, re-sent verbatim on duplicate M2
	installed bool
}

// tdiKDE returns the Transition Disable KDE (WFA OUI 50:6F:9A type 0x20,
// bit 0: disable WPA2) optionally appended to message 3 of WPA3 handshakes:
// the client then permanently refuses WPA2 for this SSID.
func tdiKDE() []byte {
	return []byte{0xdd, 0x05, 0x50, 0x6f, 0x9a, 0x20, 0x01}
}

// igtkKDE returns the IGTK KDE (00-0F-AC:9, key id 4) for message 3 when the
// client negotiated 802.11w: without it a PMF client can not finish the
// handshake. We never send BIP-protected frames ourselves.
func (ap *RogueAP) igtkKDE() []byte {
	kde := []byte{0xdd, 0x1c, 0x00, 0x0f, 0xac, 0x09, 0x04, 0x00, 0, 0, 0, 0, 0, 0}
	return append(kde, ap.igtk...)
}

// gtkKDE returns the GTK key data encapsulation sent in message 3 (key id 1
// with the Tx bit set, as real APs do).
func (ap *RogueAP) gtkKDE() []byte {
	kde := []byte{0xdd, 0x16, 0x00, 0x0f, 0xac, 0x01, 0x05, 0x00}
	return append(kde, ap.gtk...)
}

// wpa2Start initializes the per-client key state and sends M1 of the 4-way
// handshake (called instead of the capture-only sendM1 when a password is
// configured).
func (ap *RogueAP) wpa2Start(cl *clientState) {
	pmk, err := wpa.PMK(ap.passwordFor(cl.ssid), cl.ssid)
	if err != nil {
		ap.debug("could not derive PMK: %v", err)
		return
	}
	suite := suiteWPA2
	if cl.akm == 6 {
		// the client selected PSK-SHA256 (00-0F-AC:6): it expects the
		// SHA-256 flavor of the 4-way handshake (iOS picks it whenever the
		// network's RSN IE offers both PSK and PSK-SHA256)
		suite = suitePSK256
	}
	ap.mu.RLock()
	inFlight := cl.w2 != nil && !cl.w2.installed && time.Since(cl.lastM1) < 2*time.Second
	ap.mu.RUnlock()
	if inFlight {
		// the client re-associated while its previous 4-way attempt is still
		// unanswered: do NOT roll a new anonce — the retransmitter is already
		// resending that M1, and a fresh anonce would invalidate the M2 the
		// client is about to send (this is the iOS double-assoc flap)
		ap.debug("4-way already in flight for %s, keeping the attempt", cl.mac)
		return
	}
	ap.wpa2Start4Way(cl, pmk, suite)
}

// wpa2StartWithPMK is wpa2Start with caller-provided key material (enterprise
// TLV bypass, where the PMK comes from the TLS tunnel).
func (ap *RogueAP) wpa2StartWithPMK(cl *clientState, pmk []byte) {
	ap.wpa2Start4Way(cl, pmk, suiteWPA2)
}

// wpa2Start4Way initializes the per-client key state and sends M1 of the
// 4-way handshake with the given PMK and key suite.
func (ap *RogueAP) wpa2Start4Way(cl *clientState, pmk []byte, suite keySuite) {
	anonce := make([]byte, 32)
	if _, err := rand.Read(anonce); err != nil {
		ap.debug("could not generate anonce: %v", err)
		return
	}

	ap.mu.Lock()
	cl.w2 = &wpa2State{pmk: pmk, anonce: anonce, replay: 1, suite: suite}
	cl.anonce = anonce
	cl.replay = 1
	cl.lastM1 = time.Now()
	ap.mu.Unlock()

	version := layers.EAPOLKeyDescriptorVersionAESHMACSHA1
	switch suite {
	case suitePSK256:
		// PSK-SHA256 uses descriptor version 3 (AES-128-CMAC)
		version = layers.EAPOLKeyDescriptorVersionAES128CMAC
	case suiteSAE, suiteOWE:
		// SAE/OWE AKMs use "AKM defined" (0)
		version = layers.EAPOLKeyDescriptorVersionOther
	}
	err, raw := packets.NewDot11EAPOLM1Ver(ap.cfg.BSSID, cl.mac, anonce, 1, version, ap.nextSeq())
	if err != nil {
		ap.debug("could not build M1: %v", err)
		return
	}
	cl.m1 = WithCaptureInfo(raw)
	ap.deliverToClient(cl.mac, raw)
	ap.m1Retransmit(cl, raw)
}

// wpa2HandleM2 verifies the M2 MIC with the configured password and, when
// valid, answers with M3 carrying the GTK.
func (ap *RogueAP) wpa2HandleM2(from net.HardwareAddr, packet gopacket.Packet, key *layers.EAPOLKey) {
	ap.mu.RLock()
	cl, found := ap.clients[from.String()]
	ap.mu.RUnlock()
	if !found || cl.w2 == nil {
		return
	}

	micVersion := wpa.MICVersionHMACSHA1
	switch cl.w2.suite {
	case suiteSAE:
		micVersion = wpa.MICVersionAKMDefined
		cl.w2.ptk = wpa.DerivePTKSHA256(cl.w2.pmk, ap.cfg.BSSID, from, cl.w2.anonce, key.Nonce, 16)
	case suiteOWE:
		micVersion = wpa.MICVersionHMACSHA256
		cl.w2.ptk = wpa.DerivePTKSHA256(cl.w2.pmk, ap.cfg.BSSID, from, cl.w2.anonce, key.Nonce, 16)
	case suitePSK256:
		micVersion = wpa.MICVersionAESCMAC
		cl.w2.ptk = wpa.DerivePTKSHA256(cl.w2.pmk, ap.cfg.BSSID, from, cl.w2.anonce, key.Nonce, 16)
	default:
		cl.w2.ptk = wpa.DerivePTK(cl.w2.pmk, ap.cfg.BSSID, from, cl.w2.anonce, key.Nonce)
	}
	if !wpa.VerifyEAPOLMIC(packet, key, micVersion, cl.w2.ptk.KCK) {
		ap.debug("M2 from %s has an invalid MIC (wrong password?)", from)
		return
	}

	// duplicate M2 (our M3 never reached the client): resend the same M3
	// unchanged — bumping the replay counter would desync the M4 we expect
	if cl.w2.m3 != nil {
		ap.debug("resending M3 to %s (duplicate M2)", from)
		ap.deliverToClient(from, cl.w2.m3)
		return
	}

	// build the key data: the RSN IE of the network this client associated to
	// + GTK KDE (+ IGTK KDE when PMF was negotiated), padded to 8 and wrapped
	keyData := append([]byte(nil), ap.rsnIEFor(cl.ssid)...)
	keyData = append(keyData, ap.gtkKDE()...)
	if cl.pmf && ap.igtk != nil {
		keyData = append(keyData, ap.igtkKDE()...)
	}
	if cl.w2.suite == suiteSAE && ap.cfg.WPA3TDI {
		// lock transition clients out of WPA2 for this SSID
		keyData = append(keyData, tdiKDE()...)
	}
	for len(keyData)%8 != 0 {
		keyData = append(keyData, 0xdd, 0x00)
	}
	wrapped, err := wpa.AESKeyWrap(cl.w2.ptk.KEK[:], keyData)
	if err != nil {
		ap.debug("could not wrap the GTK: %v", err)
		return
	}

	cl.w2.replay++
	m1 := &layers.EAPOLKey{
		KeyDescriptorType:    layers.EAPOLKeyDescriptorTypeDot11,
		KeyDescriptorVersion: layers.EAPOLKeyDescriptorVersion(micVersion),
		KeyLength:            16,
		Nonce:                cl.w2.anonce,
	}
	pdu, err := wpa.BuildEAPOLM3(m1, micVersion, cl.w2.replay, wrapped, cl.w2.ptk.KCK)
	if err != nil {
		ap.debug("could not build M3: %v", err)
		return
	}
	err, raw := packets.NewDot11EAPOLData(ap.cfg.BSSID, from, pdu, ap.nextSeq())
	if err != nil {
		ap.debug("could not wrap M3: %v", err)
		return
	}
	ap.debug("sending M3 to %s", from)
	cl.w2.m3 = raw
	ap.deliverToClient(from, raw)
}

// wpa2HandleM4 verifies M4 and marks the client's keys as installed: the
// 4-way handshake is complete and protected data can flow.
func (ap *RogueAP) wpa2HandleM4(from net.HardwareAddr, packet gopacket.Packet, key *layers.EAPOLKey) {
	ap.mu.RLock()
	cl, found := ap.clients[from.String()]
	ap.mu.RUnlock()
	if !found || cl.w2 == nil || cl.w2.ptk == nil {
		return
	}
	if key.ReplayCounter != cl.w2.replay {
		ap.debug("M4 from %s with unexpected replay counter %d", from, key.ReplayCounter)
		return
	}
	micVersion := wpa.MICVersionHMACSHA1
	switch cl.w2.suite {
	case suiteSAE:
		micVersion = wpa.MICVersionAKMDefined
	case suiteOWE:
		micVersion = wpa.MICVersionHMACSHA256
	case suitePSK256:
		micVersion = wpa.MICVersionAESCMAC
	}
	if !wpa.VerifyEAPOLMIC(packet, key, micVersion, cl.w2.ptk.KCK) {
		ap.debug("M4 from %s has an invalid MIC", from)
		return
	}

	ap.mu.Lock()
	cl.w2.installed = true
	ap.mu.Unlock()
	ap.debug("client %s completed the 4-way handshake", from)
}

// wpa2KeysInstalled returns true when the client completed the 4-way
// handshake and its data frames are protected with the pairwise key.
func (ap *RogueAP) wpa2KeysInstalled(mac net.HardwareAddr) bool {
	ap.mu.RLock()
	defer ap.mu.RUnlock()
	cl, found := ap.clients[mac.String()]
	return found && cl.w2 != nil && cl.w2.installed
}

// ccmpTK returns the 16 bytes temporal key for CCMP/AES-128: the PTK
// temporal key field is 32 bytes (TKIP layout), CCMP uses its first half.
func ccmpTK(ptk *wpa.PTK) []byte {
	if len(ptk.TK) > 16 {
		return ptk.TK[:16]
	}
	return ptk.TK
}

// wpa2Decrypt decrypts a protected data frame from a client, returning the
// plaintext (LLC/SNAP prefixed) payload.
func (ap *RogueAP) wpa2Decrypt(from net.HardwareAddr, dot11 *layers.Dot11) ([]byte, bool) {
	ap.mu.RLock()
	cl, found := ap.clients[from.String()]
	ap.mu.RUnlock()
	if !found || cl.w2 == nil || cl.w2.ptk == nil || !cl.w2.installed {
		if found {
			ap.debug("protected data from %s but its keys are not installed (lost M4?)", from)
		}
		return nil, false
	}

	// QoS control, when present, is in the clear before the CCMP header;
	// gopacket parses it into dot11.QOS, older decoders leave it in the payload
	qos := dot11.Type == layers.Dot11TypeDataQOSData
	priority := byte(0)
	payload := dot11.Payload
	if qos {
		if dot11.QOS != nil {
			priority = dot11.QOS.TID
		} else {
			if len(payload) < 2 {
				return nil, false
			}
			priority = payload[0] & 0x0f
			payload = payload[2:]
		}
	}

	pn, _, ok := wpa.CCMPParseHeader(payload)
	if !ok {
		return nil, false
	}
	// the header alone is not enough: an 8-byte MIC must follow (any shorter
	// payload would make the ciphertext/MIC slices below panic)
	if len(payload) < wpa.CCMPHeaderLen+8 {
		return nil, false
	}

	aad := wpa.CCMPBuildAAD(true, false, true, byte(dot11.Type)<<2, dot11.Address1, dot11.Address2, dot11.Address3, qos, priority)
	nonce := wpa.CCMPBuildNonce(priority, dot11.Address2, pn)

	plain, err := wpa.CCMPDecryptPayload(ccmpTK(cl.w2.ptk), nonce, aad, payload[wpa.CCMPHeaderLen:len(payload)-8], payload[len(payload)-8:])
	if err != nil {
		ap.debug("could not decrypt from %s: %v", from, err)
		return nil, false
	}
	return plain, true
}

// wpa2EncryptToClient encrypts an ethernet payload for a client with
// installed keys (pairwise for unicast, GTK for broadcast) and returns the
// protected FromDS data frame.
func (ap *RogueAP) wpa2EncryptToClient(client net.HardwareAddr, src net.HardwareAddr, etherType uint16, payload []byte) (error, []byte) {
	broadcast := bytes.Equal(client, network.BroadcastHw)

	body := append([]byte{
		0xaa, 0xaa, 0x03, // LLC SNAP
		0x00, 0x00, 0x00, // OUI
		byte(etherType >> 8), byte(etherType & 0xff),
	}, payload...)

	ap.mu.Lock()
	var key []byte
	var keyID byte
	var pn uint64
	if broadcast {
		key, keyID, pn = ap.gtk, 1, ap.gtkPN
		ap.gtkPN++
	} else {
		cl, found := ap.clients[client.String()]
		if !found || cl.w2 == nil || cl.w2.ptk == nil {
			ap.mu.Unlock()
			return nil, nil
		}
		key, keyID, pn = ccmpTK(cl.w2.ptk), 0, cl.w2.pn
		cl.w2.pn++
	}
	ap.mu.Unlock()

	aad := wpa.CCMPBuildAAD(true, true, false, 0x08, client, ap.cfg.BSSID, src, false, 0)
	nonce := wpa.CCMPBuildNonce(0, ap.cfg.BSSID, pn)
	ct, mic, err := wpa.CCMPEncryptPayload(key, nonce, aad, body)
	if err != nil {
		return err, nil
	}

	protected := append(append([]byte(nil), wpa.CCMPHeader(pn, keyID)...), ct...)
	protected = append(protected, mic...)
	return packets.NewDot11DataFromDSRaw(client, ap.cfg.BSSID, src, true, protected, ap.nextSeq())
}
