package wpa

import (
	"bytes"
	"math/big"
	"net"
	"testing"
)

// Reference vectors generated with an independent Python implementation of
// IEEE 802.11-2016 12.4.4 (see /tmp/wpa-vectors/sae_ref.py).
var (
	saeRefSTA, _   = net.ParseMAC("66:77:88:99:aa:bb")
	saeRefBSSID, _ = net.ParseMAC("00:11:22:33:44:55")
	saeRefPass     = "Induction"
)

func saeRefState(t *testing.T, randFirst, randLast byte) *saeState {
	t.Helper()

	randBytes := make([]byte, 32)
	for i := range randBytes {
		randBytes[i] = randFirst + byte(i)
	}
	maskBytes := make([]byte, 32)
	for i := range maskBytes {
		maskBytes[i] = randLast + byte(i)
	}

	pweX, pweY, err := saeDerivePWE(saeRefPass, saeRefSTA, saeRefBSSID)
	if err != nil {
		t.Fatal(err)
	}

	randInt := new(big.Int).SetBytes(randBytes)
	maskInt := new(big.Int).SetBytes(maskBytes)
	state, err := saeCommitFrom(pweX, pweY, randInt, maskInt)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func TestSAEDerivePWE(t *testing.T) {
	x, y, err := saeDerivePWE(saeRefPass, saeRefSTA, saeRefBSSID)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := pad32(x), mustHex(t, "d0ec14634621ed89a5b52322a4ba44b09ea264d76c7b6cb4b3680ef268a1d7d6"); !bytes.Equal(got, want) {
		t.Fatalf("pwe x: got %x, want %x", got, want)
	}
	if got, want := pad32(y), mustHex(t, "fdd5b600137142691694805387a034bea936a294d7980e9b7b4e4502240c9c5b"); !bytes.Equal(got, want) {
		t.Fatalf("pwe y: got %x, want %x", got, want)
	}
}

func TestSAECommit(t *testing.T) {
	state := saeRefState(t, 1, 33)

	if got, want := pad32(state.scalar), mustHex(t, "222426282a2c2e30323436383a3c3e40424446484a4c4e50525456585a5c5e60"); !bytes.Equal(got, want) {
		t.Fatalf("scalar: got %x, want %x", got, want)
	}
	if got, want := pad32(state.elemX), mustHex(t, "fdfd869c5e6a63f1560a93dc7c7cdd8afa3b3dacba9c8ac0ea57addac2622775"); !bytes.Equal(got, want) {
		t.Fatalf("element x: got %x, want %x", got, want)
	}
	if got, want := pad32(state.elemY), mustHex(t, "955a10278ab12be104df749a56dfcc6e66f2eda55c0d38c15af047391451918d"); !bytes.Equal(got, want) {
		t.Fatalf("element y: got %x, want %x", got, want)
	}

	// the commit body must be group(19 LE) || scalar || element
	body := state.commitBody(nil)
	if len(body) != 2+96 {
		t.Fatalf("bad commit body length %d", len(body))
	}
	if body[0] != 19 || body[1] != 0 {
		t.Fatalf("bad group in commit body: %x", body[:2])
	}
	if !bytes.Equal(body[2:34], pad32(state.scalar)) {
		t.Fatal("scalar mismatch in commit body")
	}
}

func TestSAEFullExchange(t *testing.T) {
	// client side: rand = 01..20, mask = 21..40
	client := saeRefState(t, 1, 33)
	// AP side: rand = 41..60, mask = 61..80
	ap := saeRefState(t, 65, 97)

	// each side parses the other's commit
	if _, err := client.parsePeerCommit(ap.commitBody(nil)); err != nil {
		t.Fatal(err)
	}
	if _, err := ap.parsePeerCommit(client.commitBody(nil)); err != nil {
		t.Fatal(err)
	}

	if err := client.deriveKeys(); err != nil {
		t.Fatal(err)
	}
	if err := ap.deriveKeys(); err != nil {
		t.Fatal(err)
	}

	// both sides must derive the same keys, matching the reference
	if !bytes.Equal(client.pmk, ap.pmk) {
		t.Fatal("PMK mismatch between the two sides")
	}
	if want := mustHex(t, "0ef37bdeccfcd47d53f28ed7fa225d15b110784105b9c071a05c093e33e92f14"); !bytes.Equal(client.pmk, want) {
		t.Fatalf("pmk: got %x, want %x", client.pmk, want)
	}
	if want := mustHex(t, "9ab6a8b821bcde81dc44228171bd4276c77c8250ac301177f943c749902438fe"); !bytes.Equal(client.kck, want) {
		t.Fatalf("kck: got %x, want %x", client.kck, want)
	}

	// our confirm body (send-confirm 1)
	body := client.confirmBody()
	if want := mustHex(t, "fb4a8b0ce66dd12bfd20b702cd31dd3f3a7a0800c32bdab6da07f0989434426e"); !bytes.Equal(body[2:], want) {
		t.Fatalf("confirm token: got %x, want %x", body[2:], want)
	}

	// the AP's confirm must verify on the client side
	apToken := saeConfirmToken(ap.kck, 1,
		pad32(ap.scalar), append(pad32(ap.elemX), pad32(ap.elemY)...),
		pad32(ap.peerScalar), append(pad32(ap.peerElemX), pad32(ap.peerElemY)...))
	if want := mustHex(t, "8f751e46ce4cbcac15c70032861ddae3e79a5c977f32e2f6aa11d4be6a72e565"); !bytes.Equal(apToken, want) {
		t.Fatalf("peer confirm token: got %x, want %x", apToken, want)
	}
	if !client.verifyPeerConfirm(1, apToken) {
		t.Fatal("peer confirm token did not verify")
	}

	// a token computed with a different password must not verify
	other, err := saePrepareCommit("wrong-password", saeRefSTA, saeRefBSSID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.parsePeerCommit(client.commitBody(nil)); err != nil {
		t.Fatal(err)
	}
	if err := other.deriveKeys(); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(other.pmk, client.pmk) {
		t.Fatal("different passwords derived the same PMK")
	}
	if other.verifyPeerConfirm(1, apToken) {
		t.Fatal("confirm token verified for the wrong password")
	}
}

// TestSAEServerRoundtrip drives a full commit/confirm exchange between the
// rogue-AP side (SAEServer) and the raw client-side state, both roles sharing
// the same password: the confirm must verify and the PMKs must match.
func TestSAEServerRoundtrip(t *testing.T) {
	server, err := NewSAEServer(saeRefPass, saeRefSTA, saeRefBSSID)
	if err != nil {
		t.Fatal(err)
	}
	client := saeRefState(t, 1, 33)

	if err := server.ProcessClientCommit(client.commitBody(nil)); err != nil {
		t.Fatal(err)
	}
	// the client processes ours
	if _, err := client.parsePeerCommit(server.CommitBody()); err != nil {
		t.Fatal(err)
	}
	if err := client.deriveKeys(); err != nil {
		t.Fatal(err)
	}

	if !server.ProcessClientConfirm(client.confirmBody()) {
		t.Fatal("server rejected the client confirm with matching passwords")
	}
	if !server.Valid() {
		t.Fatal("server exchange not marked valid")
	}
	if pmk := server.PMK(); pmk == nil || !bytes.Equal(pmk, client.pmk) {
		t.Fatalf("PMK mismatch:\nserver %x\nclient %x", pmk, client.pmk)
	}

	// and the client accepts our confirm
	if !client.verifyPeerConfirm(1, server.ConfirmBody()[2:]) {
		t.Fatal("client rejected the server confirm")
	}
}

// TestSAEServerOnlineGuess verifies the rogue-AP online dictionary attack
// primitive: a server commit built from a wrong guess makes the client
// confirm fail verification, the right password makes it succeed.
func TestSAEServerOnlineGuess(t *testing.T) {
	for _, password := range []string{"wrong-1", "wrong-2", saeRefPass} {
		server, err := NewSAEServer(password, saeRefSTA, saeRefBSSID)
		if err != nil {
			t.Fatal(err)
		}
		client := saeRefState(t, 1, 33) // password saeRefPass

		if err := server.ProcessClientCommit(client.commitBody(nil)); err != nil {
			t.Fatal(err)
		}
		if _, err := client.parsePeerCommit(server.CommitBody()); err != nil {
			t.Fatal(err)
		}
		if err := client.deriveKeys(); err != nil {
			t.Fatal(err)
		}

		got := server.ProcessClientConfirm(client.confirmBody())
		if want := password == saeRefPass; got != want {
			t.Fatalf("guess %q: valid=%v, want %v", password, got, want)
		}
		if got && !bytes.Equal(server.PMK(), client.pmk) {
			t.Fatalf("guess %q: PMK mismatch", password)
		}
	}
}
