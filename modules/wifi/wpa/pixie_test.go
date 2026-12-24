package wpa

import (
	"context"
	"testing"
	"time"
)

// makeSyntheticCapture builds the captured M1/M3 values for a known PIN and
// E-S1/E-S2 pair, exactly as a WPS Enrollee derives them.
func makeSyntheticCapture(t *testing.T, pin string, es1, es2, enonce []byte) PixieInput {
	t.Helper()
	pke := make([]byte, WPSPublicKeyLen)
	pkr := make([]byte, WPSPublicKeyLen)
	for i := range pke {
		pke[i] = byte(i + 1)
		pkr[i] = byte(255 - i)
	}
	authKey := make([]byte, WPSAuthKeyLen)
	for i := range authKey {
		authKey[i] = byte(0x80 + i)
	}
	var psk1, psk2 []byte
	if pin == "" {
		empty := hmacSHA256(authKey, nil)[:WPSPSKLen]
		psk1, psk2 = empty, empty
	} else {
		if err := ValidateWPSPIN(pin); err != nil {
			t.Fatal(err)
		}
		psk1 = hmacSHA256(authKey, []byte(pin[:4]))[:WPSPSKLen]
		psk2 = hmacSHA256(authKey, []byte(pin[4:]))[:WPSPSKLen]
	}
	hash := func(es, psk []byte) []byte {
		in := append(append(append(append([]byte{}, es...), psk...), pke...), pkr...)
		return hmacSHA256(authKey, in)
	}
	return PixieInput{
		PKE:     pke,
		PKR:     pkr,
		AuthKey: authKey,
		ENonce:  append([]byte{}, enonce...),
		EHash1:  hash(es1, psk1),
		EHash2:  hash(es2, psk2),
	}
}

func TestPixieRT(t *testing.T) {
	for _, forwardAlt := range []bool{false, true} {
		var prng ralinkRandState
		prng.sreg = 0x12345678
		next := func(n int) []byte {
			out := make([]byte, n)
			for i := range out {
				out[i] = prng.next()
			}
			return out
		}
		var enonce, es1, es2 []byte
		if forwardAlt {
			enonce = next(WPSNonceLen)
			es1 = next(WPSSecretNonceLen)
			es2 = next(WPSSecretNonceLen)
		} else {
			es1 = next(WPSSecretNonceLen)
			es2 = next(WPSSecretNonceLen)
			enonce = next(WPSNonceLen)
		}
		in := makeSyntheticCapture(t, "12345670", es1, es2, enonce)
		in.Mode = "rt"
		res, err := CrackPixieDust(context.Background(), in)
		if err != nil {
			t.Fatalf("alt=%v: %v", forwardAlt, err)
		}
		if res.PIN != "12345670" {
			t.Fatalf("alt=%v: got PIN %q", forwardAlt, res.PIN)
		}
	}
}

func TestPixieEcosSimple(t *testing.T) {
	// The simple eCos PRNG mode derives the top 7 bits of the seed from the
	// first nonce byte and brute forces the low 25 bits, consuming nonce
	// bytes 1..15 from the generator.
	seed0 := uint32(0x12345678)
	seed := seed0
	enonce := make([]byte, WPSNonceLen)
	enonce[0] = byte(seed0 >> 25)
	for i := 1; i < WPSNonceLen; i++ {
		enonce[i] = byte(ecosRandSimple(&seed) & 0xff)
	}
	es1 := make([]byte, WPSSecretNonceLen)
	for i := range es1 {
		es1[i] = byte(ecosRandSimple(&seed) & 0xff)
	}
	es2 := make([]byte, WPSSecretNonceLen)
	for i := range es2 {
		es2[i] = byte(ecosRandSimple(&seed) & 0xff)
	}
	in := makeSyntheticCapture(t, "12345670", es1, es2, enonce)
	in.Mode = "ecos-simple"
	res, err := CrackPixieDust(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if res.PIN != "12345670" {
		t.Fatalf("got PIN %q", res.PIN)
	}
	if res.Seed != seed0 {
		t.Fatalf("got seed %#x, want %#x", res.Seed, seed0)
	}
}

func TestPixieEcosSimplestAndKnuth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		knuth bool
	}{
		{"simplest", false},
		{"knuth", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gen := ecosRandSimplest
			if tc.knuth {
				gen = ecosRandKnuth
			}
			seed0 := uint32(12345)
			s := seed0
			enonce := make([]byte, WPSNonceLen)
			for i := range enonce {
				enonce[i] = byte(gen(&s) & 0xff)
			}
			es1 := make([]byte, WPSSecretNonceLen)
			for i := range es1 {
				es1[i] = byte(gen(&s) & 0xff)
			}
			es2 := make([]byte, WPSSecretNonceLen)
			for i := range es2 {
				es2[i] = byte(gen(&s) & 0xff)
			}
			in := makeSyntheticCapture(t, "00000000", es1, es2, enonce)
			in.Mode = tc.name
			// Run in a goroutine with a short deadline friendly context;
			// seed 12345 is reached in milliseconds.
			res, err := CrackPixieDust(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			if res.PIN != "00000000" {
				t.Fatalf("got PIN %q", res.PIN)
			}
		})
	}
}

func TestPixieRTL(t *testing.T) {
	nonceSeed := uint32(time.Now().Unix() - 3600)
	es1Seed := nonceSeed + 17
	es2Seed := es1Seed + 3
	enonce := rtlNonceFill(nonceSeed)
	es1 := rtlNonceFill(es1Seed)
	es2 := rtlNonceFill(es2Seed)
	in := makeSyntheticCapture(t, "12345670", es1, es2, enonce)
	in.Mode = "rtl"
	in.Start = time.Unix(int64(nonceSeed-100), 0)
	in.End = time.Unix(int64(nonceSeed+100), 0)
	res, err := CrackPixieDust(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if res.PIN != "12345670" {
		t.Fatalf("got PIN %q", res.PIN)
	}
	if res.Seed != nonceSeed {
		t.Fatalf("got seed %d, want %d", res.Seed, nonceSeed)
	}
}

func TestPixieSpecialAndEmptyPIN(t *testing.T) {
	zero := make([]byte, WPSSecretNonceLen)
	enonce := make([]byte, WPSNonceLen)
	for i := range enonce {
		enonce[i] = byte(0x10 + i)
	}
	for _, tc := range []struct {
		name     string
		es1, es2 []byte
		wantMode string
	}{
		{"zero", zero, zero, "special-zero"},
		{"nonce", enonce, enonce, "special-nonce"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := makeSyntheticCapture(t, "", tc.es1, tc.es2, enonce)
			res, err := CrackPixieDust(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			if res.PIN != "" || res.Mode != tc.wantMode {
				t.Fatalf("got PIN %q mode %q, want empty/%q", res.PIN, res.Mode, tc.wantMode)
			}
		})
	}
	// Empty PIN with a regular Ralink nonce is also recovered through the
	// empty-PIN PSK halves.
	var prng ralinkRandState
	prng.sreg = 0x2468ace0
	next := func(n int) []byte {
		out := make([]byte, n)
		for i := range out {
			out[i] = prng.next()
		}
		return out
	}
	es1 := next(WPSSecretNonceLen)
	es2 := next(WPSSecretNonceLen)
	enonce = next(WPSNonceLen)
	in := makeSyntheticCapture(t, "", es1, es2, enonce)
	in.Mode = "rt"
	res, err := CrackPixieDust(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if res.PIN != "" {
		t.Fatalf("got PIN %q, want empty", res.PIN)
	}
}

func TestWPSPinChecksum(t *testing.T) {
	for pin, want := range map[uint32]uint32{
		1234567: 0,
		1234560: 1,
		0:       0,
		9999999: 5,
	} {
		if got := wpsPinChecksum(pin); got != want {
			t.Errorf("checksum(%d)=%d, want %d", pin, got, want)
		}
	}
	if !wpsPinValid(12345670) || wpsPinValid(12345671) {
		t.Fatal("wpsPinValid failed")
	}
}
