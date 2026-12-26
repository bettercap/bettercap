package wifi

import (
	"errors"
	"testing"
)

func TestExpectedNetworkManagerFailure(t *testing.T) {
	if expectedNetworkManagerFailure(nil) {
		t.Fatal("nil error should not be treated as an expected nmcli failure")
	}
	if expectedNetworkManagerFailure(errors.New("boom")) {
		t.Fatal("non-exit error should not be treated as an expected nmcli failure")
	}
	for _, code := range []int{8, 10} {
		if !expectedNetworkManagerExitCode(code) {
			t.Errorf("exit code %d should be expected", code)
		}
	}
	for _, code := range []int{0, 1, 2, 4, 6, 65} {
		if expectedNetworkManagerExitCode(code) {
			t.Errorf("exit code %d should not be expected", code)
		}
	}
}
