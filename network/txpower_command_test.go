//go:build !windows

package network

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestKernelPowerCommands(t *testing.T) {
	for _, tc := range []struct{ tool, fixed, auto string }{
		{"iw", "dev wlan-test set txpower fixed 1000", "dev wlan-test set txpower auto"},
		{"iwconfig", "wlan-test txpower 10", "wlan-test txpower auto"},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			dir := t.TempDir()
			logfile := filepath.Join(dir, "args")
			t.Setenv("PATH", dir)
			t.Setenv("POWER_TEST_LOG", logfile)
			// OpenBSD sh needs an external printf, which the isolated PATH hides.
			if err := os.WriteFile(filepath.Join(dir, tc.tool), []byte("#!/bin/sh\necho \"$*\" > \"$POWER_TEST_LOG\"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			r := &kernelRadio{name: "wlan-test"}
			check := func(err error, want string) {
				t.Helper()
				data, readErr := os.ReadFile(logfile)
				if err != nil || readErr != nil || string(data) != want+"\n" {
					t.Fatalf("%q, want %q: %v %v", data, want, err, readErr)
				}
			}
			check(r.SetTxPower(10), tc.fixed)
			check(r.SetTxPowerAuto(), tc.auto)
			if tc.tool == "iw" && r.SetTxPower(math.MaxInt) == nil {
				t.Fatal("accepted overflowing mBm")
			}
		})
	}
}
