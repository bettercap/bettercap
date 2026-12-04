package usr

import (
	"bytes"
	"slices"
	"testing"
)

func TestBulkPipesInDescriptorOrder(t *testing.T) {
	iface := func(n, alt byte) []byte { return []byte{9, 4, n, alt, 4, 0xff, 0, 0, 0} }
	ep := func(addr, kind byte) []byte { return []byte{7, 5, addr, kind, 0, 2, 0} }
	desc := bytes.Join([][]byte{iface(1, 0), ep(1, 2), iface(0, 0), ep(8, 2), ep(5, 2), ep(0x89, 3), ep(7, 2), ep(0x86, 2), ep(0x82, 2), iface(0, 1), ep(1, 2)}, nil)
	in, out, err := bulkPipes(desc, 0, 0)
	if err != nil || !slices.Equal(in, []int{6, 2}) || !slices.Equal(out, []int{8, 5, 7}) {
		t.Fatal(in, out, err)
	}
	if _, _, err = bulkPipes(desc[:len(desc)-1], 0, 0); err == nil {
		t.Fatal("truncated descriptor")
	}
}
