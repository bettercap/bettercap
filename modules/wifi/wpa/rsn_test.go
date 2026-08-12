package wpa

import (
	"bytes"
	"testing"
)

func TestBuildRSNIE(t *testing.T) {
	// CCMP group/pairwise, PSK, no PMF
	ie := BuildRSNIE(CipherCCMP, CipherCCMP, AKMPSK, false)
	want := mustHex(t, "30140100000fac040100000fac040100000fac020000")
	if !bytes.Equal(ie, want) {
		t.Fatalf("got %x, want %x", ie, want)
	}

	// CCMP, SAE, PMF capable
	ie = BuildRSNIE(CipherCCMP, CipherCCMP, AKMSAE, true)
	want = mustHex(t, "30140100000fac040100000fac040100000fac088000")
	if !bytes.Equal(ie, want) {
		t.Fatalf("got %x, want %x", ie, want)
	}
}

func TestBuildWPAIE(t *testing.T) {
	ie := BuildWPAIE(CipherTKIP, CipherTKIP)
	want := mustHex(t, "dd160050f20101000050f20201000050f20201000050f202")
	if !bytes.Equal(ie, want) {
		t.Fatalf("got %x, want %x", ie, want)
	}
}
