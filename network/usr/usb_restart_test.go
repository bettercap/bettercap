package usr

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/gousb"
)

func TestSameUSBPort(t *testing.T) {
	original := gousb.DeviceDesc{Vendor: 0xcf3, Product: 0x9271, Bus: 1, Address: 27, Path: []int{2, 1}}
	tests := []struct {
		bus, addr int
		path      []int
		want      bool
	}{
		{1, 28, []int{2, 1}, true}, {1, 27, []int{4, 1}, false}, {2, 27, []int{2, 1}, false}, {1, 27, nil, false},
	}
	for _, tc := range tests {
		next := original
		next.Bus, next.Address, next.Path = tc.bus, tc.addr, tc.path
		if got := SameUSBPort(&original, &next); got != tc.want {
			t.Errorf("bus %d addr %d path %v: %v", tc.bus, tc.addr, tc.path, got)
		}
	}
	wrong := original
	wrong.Product = 0x7010
	if SameUSBPort(&original, &wrong) {
		t.Fatal("matched AR7010")
	}
	original.Path = nil
	next := original
	next.Address++
	if SameUSBPort(&original, &next) || !SameUSBPort(&original, &original) {
		t.Fatal("unstable match without a USB port path")
	}
}

type configRecorder struct {
	calls    []string
	fallback bool
}

func (r *configRecorder) Config(n int) (*gousb.Config, error) {
	if n == 1 {
		r.calls = append(r.calls, "config1")
		if r.fallback {
			return nil, errors.New("no configuration 1")
		}
	} else {
		r.calls = append(r.calls, "config0")
	}
	return &gousb.Config{}, nil
}

func (r *configRecorder) SetAutoDetach(bool) error {
	r.calls = append(r.calls, "detach")
	return nil
}

func TestWLANClaimOrderingAndTimeout(t *testing.T) {
	for _, tc := range []struct {
		fallback, detach bool
		want             []string
	}{
		{false, true, []string{"config1", "detach"}},
		{true, true, []string{"config1", "config0", "detach"}},
		{false, false, []string{"config1"}},
	} {
		r := &configRecorder{fallback: tc.fallback}
		if _, err := selectWLANConfig(r, tc.detach); err != nil || !slices.Equal(r.calls, tc.want) {
			t.Fatalf("claim steps %v, want %v: %v", r.calls, tc.want, err)
		}
	}
	dev := &gousb.Device{Desc: &gousb.DeviceDesc{}}
	if _, err := OpenWLANConfig(dev); err == nil || dev.ControlTimeout != time.Second {
		t.Fatalf("closed device: timeout %v, err %v", dev.ControlTimeout, err)
	}
}
