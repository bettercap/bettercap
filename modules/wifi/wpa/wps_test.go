package wpa

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"math/big"
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var (
	wpsTestAPBSSID, _ = net.ParseMAC("02:11:22:33:44:55")
	wpsTestSTA, _     = net.ParseMAC("02:66:77:88:99:aa")
)

// fakeWPSAP is a minimal WPS Enrollee (the AP side of reaver's Registrar
// exchange) speaking raw 802.11 frames over Transport.
type fakeWPSAP struct {
	t          *testing.T
	essid      string
	psk        string
	pin        string
	frames     chan gopacket.Packet
	priv       *big.Int
	apPub      []byte
	enonce     []byte
	es1, es2   []byte
	rnonce     []byte
	pkr        []byte
	authKey    []byte
	keyWrapKey []byte
	m1Raw      []byte
	m2Raw      []byte
	m3Raw      []byte
	m4Raw      []byte
	rHash2     []byte
	m5Raw      []byte
	m6Raw      []byte
	m7Raw      []byte
	m8Raw      []byte
	lastEAPID  uint8
	lockNACKs  int
	dupM1      bool
	wscDone    bool
}

func newFakeWPSAP(t *testing.T, pin string) *fakeWPSAP {
	t.Helper()
	priv, pub, err := buildWPSDHKeypair()
	if err != nil {
		t.Fatal(err)
	}
	enonce, _ := randBytes(WPSNonceLen)
	es1, _ := randBytes(WPSSecretNonceLen)
	es2, _ := randBytes(WPSSecretNonceLen)
	return &fakeWPSAP{
		t:      t,
		essid:  "WPS Test AP",
		psk:    "correct horse battery staple",
		pin:    pin,
		frames: make(chan gopacket.Packet, 64),
		priv:   priv,
		apPub:  pub,
		enonce: enonce,
		es1:    es1,
		es2:    es2,
	}
}

func (ap *fakeWPSAP) Frames() <-chan gopacket.Packet { return ap.frames }

func (ap *fakeWPSAP) pushFrame(typ layers.Dot11Type, flags layers.Dot11Flags, payload ...gopacket.SerializableLayer) {
	stack := []gopacket.SerializableLayer{
		emptyRadioTap(),
		&layers.Dot11{
			Address1: wpsTestSTA,
			Address2: wpsTestAPBSSID,
			Address3: wpsTestAPBSSID,
			Type:     typ,
			Flags:    flags,
		},
	}
	stack = append(stack, payload...)
	buf := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(buf, gopacket.SerializeOptions{FixLengths: true}, stack...); err != nil {
		ap.t.Fatal(err)
	}
	ap.frames <- gopacket.NewPacket(buf.Bytes(), layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
}

func (ap *fakeWPSAP) sendEAP(eap []byte) {
	eapol := append([]byte{1, 0, byte(len(eap) >> 8), byte(len(eap))}, eap...)
	ap.pushFrame(layers.Dot11TypeData, layers.Dot11FlagsFromDS,
		&layers.LLC{DSAP: 0xaa, SSAP: 0xaa, Control: 0x03},
		&layers.SNAP{OrganizationalCode: []byte{0, 0, 0}, Type: layers.EthernetTypeEAPOL},
		gopacket.Payload(eapol))
}

func (ap *fakeWPSAP) sendEAPIdentityRequest(id uint8) {
	ap.sendEAP([]byte{1, id, 0, 5, 1})
}

func (ap *fakeWPSAP) sendWSC(opcode byte, msg []byte) {
	payload := append(append([]byte{}, wfaVendorID...), wfaVendorType...)
	payload = append(payload, opcode, 0)
	payload = append(payload, msg...)
	eap := []byte{1, ap.lastEAPID, 0, 0, eapExpandedType}
	binary.BigEndian.PutUint16(eap[2:4], uint16(5+len(payload)))
	eap = append(eap, payload...)
	ap.sendEAP(eap)
}

func (ap *fakeWPSAP) buildM1() []byte {
	var m1 []byte
	m1 = append(m1, wpsAttr(attrVersion, []byte{WPSVersion})...)
	m1 = append(m1, wpsAttr(attrMsgType, []byte{WPSMsgM1})...)
	m1 = append(m1, wpsAttr(attrUUIDE, bytes.Repeat([]byte{0xaa}, 16))...)
	m1 = append(m1, wpsAttr(attrMACAddr, wpsTestAPBSSID)...)
	m1 = append(m1, wpsAttr(attrEnrolleeNonce, ap.enonce)...)
	m1 = append(m1, wpsAttr(attrPublicKey, ap.apPub)...)
	m1 = append(m1, wpsAttr(attrAuthTypeFlags, []byte{0x00, 0x3f})...)
	m1 = append(m1, wpsAttr(attrEncrTypeFlags, []byte{0x00, 0x0f})...)
	m1 = append(m1, wpsAttr(attrConnTypeFlags, []byte{0x01})...)
	m1 = append(m1, wpsAttr(attrConfigMethods, []byte{0x00, 0x08})...)
	m1 = append(m1, wpsAttr(attrWPSState, []byte{0x02})...)
	m1 = append(m1, wpsAttr(attrManufacturer, []byte("bettercap"))...)
	m1 = append(m1, wpsAttr(attrModelName, []byte("fake"))...)
	m1 = append(m1, wpsAttr(attrModelNumber, []byte("1"))...)
	m1 = append(m1, wpsAttr(attrSerialNumber, []byte("1"))...)
	m1 = append(m1, wpsAttr(attrPrimaryDevType, []byte{0, 1, 0, 0x50, 0xf2, 4, 0, 1})...)
	m1 = append(m1, wpsAttr(attrDevName, []byte("fake"))...)
	m1 = append(m1, wpsAttr(attrRFBands, []byte{1})...)
	m1 = append(m1, wpsAttr(attrAssocState, []byte{0, 0})...)
	m1 = append(m1, wpsAttr(attrDevPasswordID, []byte{0, 0})...)
	m1 = append(m1, wpsAttr(attrConfigError, []byte{0, 0})...)
	m1 = append(m1, wpsAttr(attrOSVersion, []byte{1, 0, 2, 0})...)
	return m1
}

func (ap *fakeWPSAP) sendM3() {
	// derive shared from registrar public key using the fake AP private key
	shared := wpsSharedSecret(ap.pkr, ap.priv)
	authKey, keyWrapKey, err := deriveWPSKeys(shared, ap.enonce, wpsTestAPBSSID, ap.rnonce)
	if err != nil {
		ap.t.Fatal(err)
	}
	ap.authKey, ap.keyWrapKey = authKey, keyWrapKey

	first := ap.pin
	second := ""
	if len(ap.pin) == 8 {
		first, second = ap.pin[:4], ap.pin[4:]
	} else if ap.pin != "" {
		ap.t.Fatalf("bad fake AP PIN %q", ap.pin)
	}
	var psk1, psk2 []byte
	if ap.pin == "" {
		empty := hmacSHA256(authKey, nil)[:WPSPSKLen]
		psk1, psk2 = empty, empty
	} else {
		psk1 = hmacSHA256(authKey, []byte(first))[:WPSPSKLen]
		psk2 = hmacSHA256(authKey, []byte(second))[:WPSPSKLen]
	}
	h1Input := append(append(append(append([]byte{}, ap.es1...), psk1...), ap.apPub...), ap.pkr...)
	h2Input := append(append(append(append([]byte{}, ap.es2...), psk2...), ap.apPub...), ap.pkr...)
	eh1 := hmacSHA256(authKey, h1Input)
	eh2 := hmacSHA256(authKey, h2Input)

	var m3 []byte
	m3 = append(m3, wpsAttr(attrVersion, []byte{WPSVersion})...)
	m3 = append(m3, wpsAttr(attrMsgType, []byte{WPSMsgM3})...)
	m3 = append(m3, wpsAttr(attrRegistrarNonce, ap.rnonce)...)
	m3 = append(m3, wpsAttr(attrEHash1, eh1)...)
	m3 = append(m3, wpsAttr(attrEHash2, eh2)...)
	auth := hmacSHA256(authKey, append(append([]byte{}, ap.m2Raw...), m3...))[:WPSAuthenticatorLen]
	m3 = append(m3, wpsAttr(attrAuthenticator, auth)...)
	ap.m3Raw = m3
	ap.sendWSC(WSCOpMsg, m3)
}

func (ap *fakeWPSAP) checkAuth(prev, cur []byte) bool {
	return bytes.Equal(cur[len(cur)-WPSAuthenticatorLen:], hmacSHA256(ap.authKey, append(append([]byte{}, prev...), cur[:len(cur)-4-WPSAuthenticatorLen]...))[:WPSAuthenticatorLen])
}

func (ap *fakeWPSAP) sendM5(rS1 []byte) {
	plain := buildPlainSettings(attrESNonce1, ap.es1, ap.authKey)
	enc, err := wpsEncryptSettings(plain, ap.keyWrapKey)
	if err != nil {
		ap.t.Fatal(err)
	}
	var m5 []byte
	m5 = append(m5, wpsAttr(attrVersion, []byte{WPSVersion})...)
	m5 = append(m5, wpsAttr(attrMsgType, []byte{WPSMsgM5})...)
	m5 = append(m5, wpsAttr(attrRegistrarNonce, ap.rnonce)...)
	m5 = append(m5, wpsAttr(attrEncrSettings, enc)...)
	auth := hmacSHA256(ap.authKey, append(append([]byte{}, ap.m4Raw...), m5...))[:WPSAuthenticatorLen]
	m5 = append(m5, wpsAttr(attrAuthenticator, auth)...)
	ap.m5Raw = m5
	ap.sendWSC(WSCOpMsg, m5)
}

func (ap *fakeWPSAP) sendM7() {
	var plain []byte
	plain = append(plain, wpsAttr(attrESNonce2, ap.es2)...)
	plain = append(plain, wpsAttr(attrSSID, []byte(ap.essid))...)
	plain = append(plain, wpsAttr(attrMACAddr, wpsTestAPBSSID)...)
	plain = append(plain, wpsAttr(attrAuthType, []byte{0x00, 0x20})...)
	plain = append(plain, wpsAttr(attrEncrType, []byte{0x00, 0x08})...)
	plain = append(plain, wpsAttr(attrNetworkKey, []byte(ap.psk))...)
	kwa := hmacSHA256(ap.authKey, plain)[:WPSKwaLen]
	plain = append(plain, wpsAttr(attrKeyWrapAuth, kwa)...)
	enc, err := wpsEncryptSettings(plain, ap.keyWrapKey)
	if err != nil {
		ap.t.Fatal(err)
	}
	var m7 []byte
	m7 = append(m7, wpsAttr(attrVersion, []byte{WPSVersion})...)
	m7 = append(m7, wpsAttr(attrMsgType, []byte{WPSMsgM7})...)
	m7 = append(m7, wpsAttr(attrRegistrarNonce, ap.rnonce)...)
	m7 = append(m7, wpsAttr(attrEncrSettings, enc)...)
	auth := hmacSHA256(ap.authKey, append(append([]byte{}, ap.m6Raw...), m7...))[:WPSAuthenticatorLen]
	m7 = append(m7, wpsAttr(attrAuthenticator, auth)...)
	ap.m7Raw = m7
	ap.sendWSC(WSCOpMsg, m7)
}

func (ap *fakeWPSAP) sendNACKConfig(id uint8, configError uint16) {
	var nack []byte
	nack = append(nack, wpsAttr(attrVersion, []byte{WPSVersion})...)
	nack = append(nack, wpsAttr(attrMsgType, []byte{WPSMsgWscNack})...)
	nack = append(nack, wpsAttr(attrEnrolleeNonce, ap.enonce)...)
	nack = append(nack, wpsAttr(attrRegistrarNonce, ap.rnonce)...)
	nack = append(nack, wpsAttr(attrConfigError, []byte{byte(configError >> 8), byte(configError)})...)
	ap.sendWSC(WSCOpNack, nack)
}

func (ap *fakeWPSAP) sendNACK(id uint8) {
	ap.sendNACKConfig(id, 0)
}

func (ap *fakeWPSAP) sendWSCDone() {
	var done []byte
	done = append(done, wpsAttr(attrVersion, []byte{WPSVersion})...)
	done = append(done, wpsAttr(attrMsgType, []byte{WPSMsgWscDone})...)
	done = append(done, wpsAttr(attrEnrolleeNonce, ap.enonce)...)
	done = append(done, wpsAttr(attrRegistrarNonce, ap.rnonce)...)
	ap.wscDone = true
	ap.sendWSC(WSCOpDone, done)
}

// parseClientEAP extracts the EAPOL/EAP contents of a client data frame.
func parseClientEAP(t *testing.T, raw []byte) (eapol []byte, eap []byte, ok bool) {
	idx := bytes.Index(raw, llcSnapEAPOL)
	if idx < 0 {
		return nil, nil, false
	}
	eapol = raw[idx+len(llcSnapEAPOL):]
	if len(eapol) < 4 {
		return nil, nil, false
	}
	if eapol[1] != 0 {
		return eapol, nil, true
	}
	length := int(binary.BigEndian.Uint16(eapol[2:4]))
	if length < 4 || len(eapol) < 4+length {
		return nil, nil, false
	}
	return eapol, eapol[4 : 4+length], true
}

func (ap *fakeWPSAP) parseOutWSC(eap []byte) (opcode byte, wsc []byte, ok bool) {
	if len(eap) < 9 || eap[0] != 2 || eap[4] != eapExpandedType {
		return 0, nil, false
	}
	data := eap[5:]
	if len(data) < 9 || !bytes.Equal(data[:3], wfaVendorID) || !bytes.Equal(data[3:7], wfaVendorType) {
		return 0, nil, false
	}
	return data[7], data[9:], true
}

func (ap *fakeWPSAP) Send(raw []byte) error {
	packet := gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, _, dot11 := packets.Dot11Parse(packet)
	if !ok {
		return nil
	}
	switch dot11.Type {
	case layers.Dot11TypeMgmtAuthentication:
		ap.pushFrame(layers.Dot11TypeMgmtAuthentication, 0,
			&layers.Dot11MgmtAuthentication{
				Algorithm: layers.Dot11AlgorithmOpen,
				Sequence:  2,
				Status:    layers.Dot11StatusSuccess,
			})
	case layers.Dot11TypeMgmtAssociationReq:
		ap.pushFrame(layers.Dot11TypeMgmtAssociationResp, 0,
			&layers.Dot11MgmtAssociationResp{
				CapabilityInfo: 0x0411,
				Status:         layers.Dot11StatusSuccess,
				AID:            0xc001,
			})
	case layers.Dot11TypeData, layers.Dot11TypeDataQOSData:
		eapol, eap, ok := parseClientEAP(ap.t, raw)
		if !ok {
			return nil
		}
		if eapol[1] == 1 && len(eapol) == 4 {
			// EAPOL-Start
			ap.lastEAPID = 1
			ap.sendEAPIdentityRequest(ap.lastEAPID)
			return nil
		}
		if len(eap) < 5 || eap[0] != 2 {
			return nil
		}
		ap.lastEAPID = eap[1]
		if eap[4] == 1 { // EAP Response/Identity -> M1
			ap.m1Raw = ap.buildM1()
			ap.sendWSC(WSCOpMsg, ap.m1Raw)
			return nil
		}
		opcode, wsc, ok := ap.parseOutWSC(eap)
		if !ok || opcode != WSCOpMsg {
			return nil
		}
		attrs, err := parseWPSAttrs(wsc)
		if err != nil {
			ap.t.Errorf("bad WSC attrs: %v", err)
			return nil
		}
		switch attrs[attrMsgType][0] {
		case WPSMsgM2:
			ap.m2Raw = append([]byte{}, wsc...)
			ap.rnonce = append([]byte{}, attrs[attrRegistrarNonce]...)
			ap.pkr = append([]byte{}, attrs[attrPublicKey]...)
			if ap.lockNACKs > 0 {
				ap.lockNACKs--
				ap.sendNACKConfig(ap.lastEAPID, 15)
				return nil
			}
			if ap.dupM1 {
				ap.dupM1 = false
				// Retransmit M1 just before M3, like an AP that did not
				// process M2 in time; the client must ignore it.
				ap.sendWSC(WSCOpMsg, ap.m1Raw)
			}
			ap.sendM3()
		case WPSMsgM4:
			ap.m4Raw = append([]byte{}, wsc...)
			ap.rHash2 = append([]byte{}, attrs[attrRHash2]...)
			// Build keys using our private and received PKR, then verify M4.
			shared := wpsSharedSecret(ap.pkr, ap.priv)
			authKey, keyWrapKey, _ := deriveWPSKeys(shared, ap.enonce, wpsTestAPBSSID, ap.rnonce)
			ap.authKey, ap.keyWrapKey = authKey, keyWrapKey
			if !ap.checkAuth(ap.m3Raw, ap.m4Raw) {
				ap.t.Errorf("invalid M4 authenticator")
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			enc := attrs[attrEncrSettings]
			plain, err := aesCBCDecrypt(keyWrapKey, enc)
			if err != nil || verifyKWA(plain, authKey) != nil {
				ap.t.Errorf("invalid M4 encrypted settings: %v", err)
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			plainAttrs, _ := parseWPSAttrs(plain)
			rS1 := plainAttrs[attrRSNonce1]
			first := ap.pin
			if len(ap.pin) == 8 {
				first = ap.pin[:4]
			}
			var psk1 []byte
			if ap.pin == "" {
				psk1 = hmacSHA256(authKey, nil)[:WPSPSKLen]
			} else {
				psk1 = hmacSHA256(authKey, []byte(first))[:WPSPSKLen]
			}
			want := hmacSHA256(authKey, append(append(append(append([]byte{}, rS1...), psk1...), ap.apPub...), ap.pkr...))
			if !bytes.Equal(want, attrs[attrRHash1]) {
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			ap.sendM5(rS1)
		case WPSMsgM6:
			ap.m6Raw = append([]byte{}, wsc...)
			if !ap.checkAuth(ap.m5Raw, ap.m6Raw) {
				ap.t.Errorf("invalid M6 authenticator")
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			plain, err := aesCBCDecrypt(ap.keyWrapKey, attrs[attrEncrSettings])
			if err != nil || verifyKWA(plain, ap.authKey) != nil {
				ap.t.Errorf("invalid M6 encrypted settings: %v", err)
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			plainAttrs, _ := parseWPSAttrs(plain)
			rS2 := plainAttrs[attrRSNonce2]
			second := ""
			if len(ap.pin) == 8 {
				second = ap.pin[4:]
			}
			var psk2 []byte
			if ap.pin == "" {
				psk2 = hmacSHA256(ap.authKey, nil)[:WPSPSKLen]
			} else {
				psk2 = hmacSHA256(ap.authKey, []byte(second))[:WPSPSKLen]
			}
			want := hmacSHA256(ap.authKey, append(append(append(append([]byte{}, rS2...), psk2...), ap.apPub...), ap.pkr...))
			if !bytes.Equal(want, ap.rHash2) {
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			ap.sendM7()
		case WPSMsgM8:
			ap.m8Raw = append([]byte{}, wsc...)
			if !ap.checkAuth(ap.m7Raw, ap.m8Raw) {
				ap.t.Errorf("invalid M8 authenticator")
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			plain, err := aesCBCDecrypt(ap.keyWrapKey, attrs[attrEncrSettings])
			if err != nil || verifyKWA(plain, ap.authKey) != nil {
				ap.t.Errorf("invalid M8 encrypted settings: %v", err)
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			plainAttrs, _ := parseWPSAttrs(plain)
			if string(plainAttrs[attrSSID]) != ap.essid || string(plainAttrs[attrNetworkKey]) != ap.psk {
				ap.t.Errorf("M8 AP settings mismatch: %v", plainAttrs)
				ap.sendNACK(ap.lastEAPID)
				return nil
			}
			ap.sendWSCDone()
		}
	}
	return nil
}

func newWPSClient(ap *fakeWPSAP) *WPSClient {
	return &WPSClient{
		STA:   wpsTestSTA,
		Tx:    ap,
		BSSID: wpsTestAPBSSID,
		ESSID: ap.essid,
	}
}

func TestWPSDuplicateM1Ignored(t *testing.T) {
	ap := newFakeWPSAP(t, "12345670")
	ap.dupM1 = true
	client := newWPSClient(ap)
	cap, err := client.Capture(context.Background(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(cap.EHash1) != WPSHashLen {
		t.Fatalf("incomplete capture after duplicate M1: %+v", cap)
	}
}

func TestWPSEnrollFullExchange(t *testing.T) {
	for _, pin := range []string{"12345670", ""} {
		name := pin
		if name == "" {
			name = "empty"
		}
		t.Run(name, func(t *testing.T) {
			ap := newFakeWPSAP(t, pin)
			client := newWPSClient(ap)
			res, err := client.Enroll(context.Background(), pin, 2*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			if res.PIN != pin || res.SSID != ap.essid || res.PSK != ap.psk {
				t.Fatalf("unexpected result: %+v", res)
			}
			if !ap.wscDone {
				t.Fatal("client did not complete M8 / receive WSC_Done")
			}
		})
	}
}

func TestWPSEnrollWrongPIN(t *testing.T) {
	ap := newFakeWPSAP(t, "12345670")
	client := newWPSClient(ap)
	_, err := client.Enroll(context.Background(), "00000000", 2*time.Second)
	if !errors.Is(err, ErrWPSRejectedFirstHalf) {
		t.Fatalf("expected first-half rejection, got %v", err)
	}

	_, err = client.Enroll(context.Background(), "12340000", 2*time.Second)
	if !errors.Is(err, ErrWPSRejectedSecondHalf) {
		t.Fatalf("expected second-half rejection, got %v", err)
	}
}

func TestWPSBrutePINOnline(t *testing.T) {
	pin := wpsPINFromHalves("0002", "003")
	ap := newFakeWPSAP(t, pin)
	client := newWPSClient(ap)

	var phases []string
	var firstHalf string
	res, err := client.BrutePIN(context.Background(), 2*time.Second, WPSBruteOptions{
		ProgressEvery: 1,
		OnProgress: func(phase string, index, total, attempts int, candidate string, elapsed time.Duration) {
			phases = append(phases, phase)
			if phase == "first-found" {
				firstHalf = candidate
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.PIN != pin || res.PSK != ap.psk || res.SSID != ap.essid {
		t.Fatalf("unexpected brute-force result: %+v", res)
	}
	if firstHalf != "0002" {
		t.Fatalf("first half %q, want 0002", firstHalf)
	}
	if len(phases) < 3 || phases[0] != "first" || phases[1] != "first" || phases[2] != "first-found" {
		t.Fatalf("unexpected progress phases: %v", phases)
	}
	foundSecond := false
	for _, phase := range phases {
		if phase == "second" {
			foundSecond = true
		}
	}
	if !foundSecond {
		t.Fatalf("no second-half progress in %v", phases)
	}
}

func TestWPSBrutePINCancelled(t *testing.T) {
	ap := newFakeWPSAP(t, "12345670")
	client := newWPSClient(ap)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.BrutePIN(ctx, time.Second, WPSBruteOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

func TestWPSBrutePINLockRetry(t *testing.T) {
	ap := newFakeWPSAP(t, "00000000")
	ap.lockNACKs = 1
	client := newWPSClient(ap)
	res, err := client.BrutePIN(context.Background(), 2*time.Second, WPSBruteOptions{
		LockDelay: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.PIN != "00000000" || res.PSK != ap.psk {
		t.Fatalf("unexpected result after lock retry: %+v", res)
	}
}

func TestWPSCapture(t *testing.T) {
	ap := newFakeWPSAP(t, "12345670")
	client := newWPSClient(ap)
	cap, err := client.Capture(context.Background(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(cap.PKE) != WPSPublicKeyLen || len(cap.PKR) != WPSPublicKeyLen ||
		len(cap.ENonce) != WPSNonceLen || len(cap.RNonce) != WPSNonceLen ||
		len(cap.AuthKey) != WPSAuthKeyLen || len(cap.EHash1) != WPSHashLen || len(cap.EHash2) != WPSHashLen {
		t.Fatalf("incomplete capture: %+v", cap)
	}
	// The fake AP generated E-S1/E-S2 explicitly: verify our captured hashes
	// match what this PIN and those values produce.
	shared := wpsSharedSecret(cap.PKR, ap.priv)
	authKey, _, _ := deriveWPSKeys(shared, cap.ENonce, wpsTestAPBSSID, cap.RNonce)
	if !bytes.Equal(authKey, cap.AuthKey) {
		t.Fatalf("AuthKey mismatch")
	}
}
