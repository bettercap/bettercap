package wpa

import (
	"context"
	"encoding/hex"
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
)

var (
	fakeAPBSSID, _ = net.ParseMAC("00:11:22:33:44:55")
	fakeSTA, _     = net.ParseMAC("66:77:88:99:aa:bb")
	fakeESSID      = "Coherer"
	fakeANonce     = mustHex2("e8e24d5f7e6f93d3c8f1c4a5e3c8d5d2e8e24d5f7e6f93d3c8f1c4a5e3c8d5d2")
	fakeRSNIE      = mustHex2("30140100000fac040100000fac040100000fac020000")
)

func mustHex2(s string) []byte {
	b, _ := hex.DecodeString(s)
	return b
}

// fakeAP simulates an access point answering a wpa.Client over raw frames.
type fakeAP struct {
	t        *testing.T
	password string // the password the AP actually accepts
	essid    string

	frames chan gopacket.Packet

	pmk          []byte
	snonce       []byte
	replay       uint64
	m1Retransmit int
	silent       bool // if true, never answer anything
}

func newFakeAP(t *testing.T, password string) *fakeAP {
	pmk, err := PMK(password, fakeESSID)
	if err != nil {
		t.Fatal(err)
	}
	return &fakeAP{
		t:        t,
		password: password,
		essid:    fakeESSID,
		frames:   make(chan gopacket.Packet, 32),
		pmk:      pmk,
		replay:   1,
	}
}

func (ap *fakeAP) Frames() <-chan gopacket.Packet { return ap.frames }

func emptyRadioTap() *layers.RadioTap {
	return &layers.RadioTap{
		Present:        []layers.RadioTapPresent{0},
		RadioTapValues: []layers.RadioTapNamespace{{}},
	}
}

// pushFrame wraps a payload into an AP -> station frame of the given type.
func (ap *fakeAP) pushFrame(typ layers.Dot11Type, flags layers.Dot11Flags, payload ...gopacket.SerializableLayer) {
	stack := []gopacket.SerializableLayer{
		emptyRadioTap(),
		&layers.Dot11{
			Address1: fakeSTA,
			Address2: fakeAPBSSID,
			Address3: fakeAPBSSID,
			Type:     typ,
			Flags:    flags,
		},
	}
	stack = append(stack, payload...)
	buf := gopacket.NewSerializeBuffer()
	if err := gopacket.SerializeLayers(buf, gopacket.SerializeOptions{FixLengths: true, ComputeChecksums: true}, stack...); err != nil {
		ap.t.Fatal(err)
	}
	ap.frames <- gopacket.NewPacket(buf.Bytes(), layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
}

func (ap *fakeAP) sendM1() {
	pdu, err := eapolKeyPDU(&layers.EAPOLKey{
		KeyDescriptorType:    layers.EAPOLKeyDescriptorTypeDot11,
		KeyDescriptorVersion: layers.EAPOLKeyDescriptorVersionAESHMACSHA1,
		KeyType:              layers.EAPOLKeyTypePairwise,
		KeyACK:               true,
		KeyLength:            16,
		ReplayCounter:        ap.replay,
		Nonce:                fakeANonce,
		IV:                   make([]byte, 16),
	})
	if err != nil {
		ap.t.Fatal(err)
	}
	ap.pushEAPOL(pdu)
}

func (ap *fakeAP) sendM3(kck [16]byte) {
	key := &layers.EAPOLKey{
		KeyDescriptorType:    layers.EAPOLKeyDescriptorTypeDot11,
		KeyDescriptorVersion: layers.EAPOLKeyDescriptorVersionAESHMACSHA1,
		KeyType:              layers.EAPOLKeyTypePairwise,
		Install:              true,
		KeyACK:               true,
		KeyMIC:               true,
		KeyLength:            16,
		ReplayCounter:        ap.replay + 1,
		Nonce:                fakeANonce,
		IV:                   make([]byte, 16),
		MIC:                  make([]byte, 16),
	}
	pdu, err := eapolKeyPDU(key)
	if err != nil {
		ap.t.Fatal(err)
	}
	mic, err := EAPOLMIC(MICVersionHMACSHA1, kck, pdu)
	if err != nil {
		ap.t.Fatal(err)
	}
	copy(pdu[micOffset:micOffset+16], mic)
	ap.pushEAPOL(pdu)
}

func (ap *fakeAP) pushEAPOL(pdu []byte) {
	ap.pushFrame(layers.Dot11TypeData, layers.Dot11FlagsFromDS,
		&layers.LLC{DSAP: 0xaa, SSAP: 0xaa, Control: 0x03},
		&layers.SNAP{OrganizationalCode: []byte{0, 0, 0}, Type: layers.EthernetTypeEAPOL},
		gopacket.Payload(pdu))
}

// Send implements wpa.Transport: it parses the client frame and reacts like
// a WPA2 AP would.
func (ap *fakeAP) Send(raw []byte) error {
	if ap.silent {
		return nil
	}

	packet := gopacket.NewPacket(raw, layers.LayerTypeRadioTap, gopacket.DecodeOptions{Lazy: false, NoCopy: true})
	ok, _, dot11 := packets.Dot11Parse(packet)
	if !ok {
		return nil
	}

	switch dot11.Type {
	case layers.Dot11TypeMgmtAuthentication:
		// open system auth request -> accept
		ap.pushFrame(layers.Dot11TypeMgmtAuthentication, 0,
			&layers.Dot11MgmtAuthentication{
				Algorithm: layers.Dot11AlgorithmOpen,
				Sequence:  2,
				Status:    layers.Dot11StatusSuccess,
			})

	case layers.Dot11TypeMgmtAssociationReq:
		// assoc request -> accept, then start the handshake with M1
		ap.pushFrame(layers.Dot11TypeMgmtAssociationResp, 0,
			&layers.Dot11MgmtAssociationResp{
				CapabilityInfo: 0x0411,
				Status:         layers.Dot11StatusSuccess,
				AID:            0xc001,
			})
		ap.sendM1()

	case layers.Dot11TypeData, layers.Dot11TypeDataQOSData:
		// M2 from the client: verify the MIC with our password
		ok, key, _, _ := packets.Dot11ParseEAPOL(packet, dot11)
		if !ok || key.KeyMIC == false {
			return nil
		}
		ptk := DerivePTK(ap.pmk, fakeAPBSSID, fakeSTA, fakeANonce, key.Nonce)
		if VerifyEAPOLMIC(packet, key, MICVersionHMACSHA1, ptk.KCK) {
			ap.sendM3(ptk.KCK)
		} else {
			// bad MIC: the client used a wrong password, retransmit M1
			ap.m1Retransmit++
			if ap.m1Retransmit <= 3 {
				ap.sendM1()
			}
		}
	}
	return nil
}

func newTestClient(tx Transport) *Client {
	return &Client{STA: fakeSTA, Tx: tx}
}

func newTestTarget() *Target {
	return &Target{
		BSSID:      fakeAPBSSID,
		ESSID:      fakeESSID,
		Security:   SecurityWPA2,
		SecurityIE: fakeRSNIE,
	}
}

func TestAttemptWPA2Success(t *testing.T) {
	ap := newFakeAP(t, "Induction")
	client := newTestClient(ap)

	ok, err := client.Attempt(context.Background(), newTestTarget(), "Induction", 200*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected success with the correct password")
	}
}

func TestAttemptWPA2WrongPassword(t *testing.T) {
	ap := newFakeAP(t, "Induction")
	client := newTestClient(ap)

	ok, err := client.Attempt(context.Background(), newTestTarget(), "wrong-password", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected failure with a wrong password")
	}
	if ap.m1Retransmit == 0 {
		t.Fatal("expected the AP to retransmit M1")
	}
}

func TestAttemptWPA2Timeout(t *testing.T) {
	ap := newFakeAP(t, "Induction")
	ap.silent = true
	client := newTestClient(ap)

	ok, err := client.Attempt(context.Background(), newTestTarget(), "Induction", 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected failure on a silent AP")
	}
}

func TestAttemptDeauth(t *testing.T) {
	ap := newFakeAP(t, "Induction")
	ap.silent = true // never answer, just deauth the client
	client := newTestClient(ap)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ap.pushFrame(layers.Dot11TypeMgmtDeauthentication, 0,
			&layers.Dot11MgmtDeauthentication{Reason: layers.Dot11ReasonClass2FromNonAuth})
	}()

	ok, err := client.Attempt(context.Background(), newTestTarget(), "Induction", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected failure after deauth")
	}
}
