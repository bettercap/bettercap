package rtw88

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
)

func TestRTL8822CUTableSelection(t *testing.T) {
	// wifit3 selected_writes, indexed by cut then factory RFE. Missing
	// programs contribute a zero digest, including unsupported RF front ends.
	expected := [...]string{"78013fbaa72e463874d4ba963dac3fa0e56bcbb30a594997f0bdeea861e7b8b4", "8f5bad8792149f23eca2d02cef06c51325bdde83890a0eaf1964536f7bb6b050", "44b2a0596fbd603b00171022d9daf868be6c5ba9f5041c0fce11212b9b091482", "05184a5e0e30d9c015780cf233fbeec140d7acc75ab2e812bc94c6ab13a53377", "9220504e02f3caeccc8e2b44f0dde6099cf982470aa111e20ee933fba0df62a8"}
	for i, name := range tableNames8822C {
		t.Run(name, func(t *testing.T) {
			table, err := phy8822C.ReadFile("tables/rtl8822c_" + name + ".bin")
			if err != nil {
				t.Fatal(err)
			}
			h := sha256.New()
			for cut := range 16 {
				for rfe := range 256 {
					rows, err := select8822C(table, byte(cut), byte(rfe))
					if err != nil {
						h.Write(make([]byte, sha256.Size))
						continue
					}
					packed := make([]byte, 8*len(rows))
					for k, row := range rows {
						binary.LittleEndian.PutUint32(packed[8*k:], row.addr)
						binary.LittleEndian.PutUint32(packed[8*k+4:], row.value)
					}
					digest := sha256.Sum256(packed)
					h.Write(digest[:])
				}
			}
			if got := fmt.Sprintf("%x", h.Sum(nil)); got != expected[i] {
				t.Fatalf("program selection digest %s", got)
			}
		})
	}
}
