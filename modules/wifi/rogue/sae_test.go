package rogue

import (
	"net"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/modules/wifi/wpa"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket/layers"
)

// saeClientAttempt drives one client-side SAE exchange through the fake
// medium (the SAEServer type doubles as a client: the exchange is symmetric)
// and returns whether the exchange validated.
func saeClientAttempt(t *testing.T, m *fakeMedium, password string) bool {
	t.Helper()

	cli, err := wpa.NewSAEServer(password, testCliMAC, testAPMAC)
	if err != nil {
		t.Fatal(err)
	}

	// commit
	err, frame := packets.NewDot11Authentication(testCliMAC, testAPMAC, packets.Dot11AlgorithmSAE, 1, cli.CommitBody(), 1)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	resp := waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAuthentication)
	ok, _, dot11 := packets.Dot11Parse(resp)
	if !ok {
		t.Fatal("bad commit response frame")
	}
	ok, af := packets.Dot11ParseAuthFrame(resp, dot11, testAPMAC, testCliMAC)
	if !ok || af.Transaction != 1 {
		t.Fatalf("bad commit response: ok=%v transaction=%d", ok, af.Transaction)
	}
	if err := cli.ProcessClientCommit(af.Body); err != nil {
		t.Fatal(err)
	}

	// confirm
	err, frame = packets.NewDot11Authentication(testCliMAC, testAPMAC, packets.Dot11AlgorithmSAE, 2, cli.ConfirmBody(), 1)
	if err != nil {
		t.Fatal(err)
	}
	m.clientToAp <- toPacket(frame)

	resp = waitFrame(t, m.apToClient, layers.Dot11TypeMgmtAuthentication)
	ok, _, dot11 = packets.Dot11Parse(resp)
	if !ok {
		t.Fatal("bad confirm response frame")
	}
	ok, af = packets.Dot11ParseAuthFrame(resp, dot11, testAPMAC, testCliMAC)
	if !ok || af.Transaction != 2 {
		t.Fatalf("bad confirm response: ok=%v transaction=%d", ok, af.Transaction)
	}
	return cli.ProcessClientConfirm(af.Body)
}

// TestRogueSAEOnlineBruteforce walks the wordlist one exchange at a time
// until the client's password is found, and checks the event.
func TestRogueSAEOnlineBruteforce(t *testing.T) {
	m := newFakeMedium()
	cfg := testConfig(EncryptionWPA3Only)
	cfg.SAEPasswords = []string{"nope1", "nope2", "s3cret"}

	fired := make(chan string, 1)
	cfg.OnWPA3 = func(client net.HardwareAddr, password string) { fired <- password }

	ap := New(cfg, apTransport{m})
	ap.Start()
	defer ap.Stop()

	if saeClientAttempt(t, m, "s3cret") {
		t.Fatal("attempt with the wrong wordlist entry validated")
	}
	if saeClientAttempt(t, m, "s3cret") {
		t.Fatal("attempt with the wrong wordlist entry validated")
	}
	if !saeClientAttempt(t, m, "s3cret") {
		t.Fatal("attempt with the matching wordlist entry did not validate")
	}

	select {
	case password := <-fired:
		if password != "s3cret" {
			t.Fatalf("event password %q", password)
		}
	default:
		t.Fatal("OnWPA3 was not fired")
	}
}

// TestRogueSAEGarbage makes sure malformed SAE frames are dropped quietly.
func TestRogueSAEGarbage(t *testing.T) {
	m := newFakeMedium()
	ap := New(testConfig(EncryptionWPA3Only), apTransport{m})
	ap.Start()
	defer ap.Stop()

	for _, body := range [][]byte{{}, {0x13}, {0x13, 0x00, 1, 2, 3}} {
		err, frame := packets.NewDot11Authentication(testCliMAC, testAPMAC, packets.Dot11AlgorithmSAE, 1, body, 1)
		if err != nil {
			t.Fatal(err)
		}
		m.clientToAp <- toPacket(frame)
	}
	// no response, no crash: drain nothing for a moment
	select {
	case pkt := <-m.apToClient:
		if ok, _, dot11 := packets.Dot11Parse(pkt); ok && dot11.Type == layers.Dot11TypeMgmtAuthentication {
			t.Fatal("answered a malformed SAE commit")
		}
	case <-time.After(200 * time.Millisecond):
	}
}
