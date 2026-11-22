package main

import (
	"github.com/google/gousb"
	"testing"
)

func TestSameAR9271Port(t *testing.T) {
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
		if got := sameAR9271Port(&original, &next); got != tc.want {
			t.Errorf("bus %d addr %d path %v: %v", tc.bus, tc.addr, tc.path, got)
		}
	}
	wrong := original
	wrong.Product = 0x7010
	if sameAR9271Port(&original, &wrong) {
		t.Fatal("matched AR7010")
	}
	original.Path = nil
	next := original
	next.Address++
	if sameAR9271Port(&original, &next) || !sameAR9271Port(&original, &original) {
		t.Fatal("unstable match without a USB port path")
	}
}
