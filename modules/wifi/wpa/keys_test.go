package wpa

import (
	"bytes"
	"encoding/hex"
	"net"
	"testing"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("bad hex %q: %v", s, err)
	}
	return b
}

// RFC 4493 AES-CMAC test vectors.
func TestAESCMAC(t *testing.T) {
	key := mustHex(t, "2b7e151628aed2a6abf7158809cf4f3c")

	msg40 := mustHex(t, "6bc1bee22e409f96e93d7e117393172aae2d8a571e03ac9c9eb76fac45af8e5130c81c46a35ce411")
	msg64 := mustHex(t, "6bc1bee22e409f96e93d7e117393172aae2d8a571e03ac9c9eb76fac45af8e5130c81c46a35ce411e5fbc1191a0a52eff69f2445df4f9b17ad2b417be66c3710")

	for _, tv := range []struct {
		name string
		msg  []byte
		want string
	}{
		{"empty", nil, "bb1d6929e95937287fa37d129b756746"},
		{"16", msg40[:16], "070a16b46b4d4144f79bdd9dd04a287c"},
		{"40", msg40, "dfa66747de9ae63030ca32611497c827"},
		{"64", msg64, "51f0bebf7e3b9d92fc49741779363cfe"},
	} {
		t.Run(tv.name, func(t *testing.T) {
			got, err := aesCMAC(key, tv.msg)
			if err != nil {
				t.Fatal(err)
			}
			if want := mustHex(t, tv.want); !bytes.Equal(got[:], want) {
				t.Fatalf("got %x, want %x", got, want)
			}
		})
	}
}

// Well-known IEEE 802.11i PMK example (passphrase "password", SSID "IEEE").
func TestPMK(t *testing.T) {
	pmk, err := PMK("password", "IEEE")
	if err != nil {
		t.Fatal(err)
	}
	want := mustHex(t, "f42c6fc52df0ebef9ebb4b90b38a5f902e83fe1b135a70e23aed762e9710a12e")
	if !bytes.Equal(pmk, want) {
		t.Fatalf("got %x, want %x", pmk, want)
	}
}

// Reference values generated with an independent Python implementation of
// IEEE 802.11-2016 12.7.1 (see /tmp/wpa-vectors/gen.py).
var (
	refESSID  = "Coherer"
	refPSK    = "Induction"
	refPMK    = "a288fcf0caaacda9a9f58633ff35e8992a01d9c10ba5e02efdf8cb5d730ce7bc"
	refPTK    = "284aa2dddf7c9e1977018142c11c8ba18cefb8c9be40e4a261a754277ed200bf2b70879c15b95b302a8b1e1ffe376cca7bcd94eedeccb9cfc3b3fbb1cdf271d6"
	refAP     = "001122334455"
	refSTA    = "66778899aabb"
	refANonce = "e8e24d5f7e6f93d3c8f1c4a5e3c8d5d2e8e24d5f7e6f93d3c8f1c4a5e3c8d5d2"
	refSNonce = "4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d"
	// M2 EAPOL PDU with zeroed MIC, built from the values above.
	refM2Zeroed = "0103007502010a001000000000000000014d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d4d000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001630140100000fac040100000fac040100000fac020000"
	refMICv2    = "922d6d76e4e090a7026b7a6d8178dd2d"
	refMICv1    = "b5af64ca5c56fe6efbeb65c41ed83479"
	// AES-CMAC reference produced with openssl dgst -mac cmac.
	refMICv3 = "7bafc9e353bfc7f6b9edb6c105dc734a"
)

func TestPMKReference(t *testing.T) {
	pmk, err := PMK(refPSK, refESSID)
	if err != nil {
		t.Fatal(err)
	}
	if want := mustHex(t, refPMK); !bytes.Equal(pmk, want) {
		t.Fatalf("got %x, want %x", pmk, want)
	}
}

func TestDerivePTK(t *testing.T) {
	ptk := DerivePTK(
		mustHex(t, refPMK),
		net.HardwareAddr(mustHex(t, refAP)),
		net.HardwareAddr(mustHex(t, refSTA)),
		mustHex(t, refANonce),
		mustHex(t, refSNonce),
	)

	want := mustHex(t, refPTK)
	got := append(append(append([]byte{}, ptk.KCK[:]...), ptk.KEK[:]...), ptk.TK...)
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestEAPOLMIC(t *testing.T) {
	ptk := DerivePTK(
		mustHex(t, refPMK),
		net.HardwareAddr(mustHex(t, refAP)),
		net.HardwareAddr(mustHex(t, refSTA)),
		mustHex(t, refANonce),
		mustHex(t, refSNonce),
	)
	frame := mustHex(t, refM2Zeroed)

	for _, tv := range []struct {
		version int
		want    string
	}{
		{MICVersionHMACMD5, refMICv1},
		{MICVersionHMACSHA1, refMICv2},
		{MICVersionAESCMAC, refMICv3},
	} {
		got, err := EAPOLMIC(tv.version, ptk.KCK, frame)
		if err != nil {
			t.Fatal(err)
		}
		if want := mustHex(t, tv.want); !bytes.Equal(got, want) {
			t.Fatalf("version %d: got %x, want %x", tv.version, got, want)
		}
	}

	if _, err := EAPOLMIC(42, ptk.KCK, frame); err == nil {
		t.Fatal("expected error for unsupported version")
	}
}

// Reference generated with an independent Python implementation of the
// KDF-HMAC-SHA256 of IEEE 802.11-2016 11.6.1.7.2. The KCK part was also
// verified against hostapd's own derivation on a live SAE 4-way handshake.
func TestDerivePTKSHA256(t *testing.T) {
	ptk := DerivePTKSHA256(
		mustHex(t, "de31df10cc29ffd4f0a2a4bfe8dcd17ee1329ad4c62787526121a03c3e6915f7"),
		net.HardwareAddr(mustHex(t, "00c0ca916886")),
		net.HardwareAddr(mustHex(t, "8045dd70609d")),
		mustHex(t, "33abc84d1da3bc2e8a9bf35277e46d170f3a2154e6742e7631e7f2247c3798e9"),
		mustHex(t, "e9e2788e388b4c881ef9784bfe2eefb196f660638c6ec026795831e46b48e4be"),
		16,
	)
	want := mustHex(t, "57edcc9bc426a039c29d5130950f16cbb847fa4a0514a9b3f449e642651334d7bb60e8aa76f2acfa6f3cae2b97864cf2")
	got := append(append(append([]byte{}, ptk.KCK[:]...), ptk.KEK[:]...), ptk.TK...)
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}
