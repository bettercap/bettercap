package syn_scan

import "testing"

func TestParsePorts(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		start, end int
	}{
		{"no ports", []string{"192.0.2.1"}, 1, 65535},
		{"single port", []string{"192.0.2.1", "80"}, 80, 80},
		{"range", []string{"192.0.2.1", "80", "443"}, 80, 443},
		{"last port", []string{"192.0.2.1", "65000", "65535"}, 65000, 65535},
		{"end port too high", []string{"192.0.2.1", "65000", "70000"}, 65000, 65535},
		{"both ports too high", []string{"192.0.2.1", "70000", "80000"}, 65535, 65535},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod := &SynScanner{}
			if err := mod.parsePorts(tt.args); err != nil {
				t.Fatal(err)
			}
			if mod.startPort != tt.start || mod.endPort != tt.end {
				t.Errorf("got ports %d-%d, want %d-%d", mod.startPort, mod.endPort, tt.start, tt.end)
			}
		})
	}
}
