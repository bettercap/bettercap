package network

import (
	"runtime"
	"testing"
)

func TestIsUserlandSpec(t *testing.T) {
	for _, spec := range []string{"usb", "usb0", "usb12", "usb:148f:3070"} {
		if !IsUserlandSpec(spec) {
			t.Errorf("%q should be a userland spec", spec)
		}
	}

	for _, spec := range []string{"wlan0", "usb0x", "eth0", "mon0"} {
		if IsUserlandSpec(spec) {
			t.Errorf("%q should not be a userland spec", spec)
		}
	}
}

func TestParseUserlandSpec(t *testing.T) {
	if idx, vid, pid, err := ParseUserlandSpec("usb"); err != nil || idx != 0 || vid != 0 || pid != 0 {
		t.Errorf("usb: got %d %04x:%04x %v", idx, vid, pid, err)
	}

	if idx, _, _, err := ParseUserlandSpec("usb3"); err != nil || idx != 3 {
		t.Errorf("usb3: got %d %v", idx, err)
	}

	if _, vid, pid, err := ParseUserlandSpec("usb:148f:3070"); err != nil || vid != 0x148f || pid != 0x3070 {
		t.Errorf("usb:148f:3070: got %04x:%04x %v", vid, pid, err)
	}

	for _, spec := range []string{"wlan0", "usb:", "usb:zzzz", "usbx", "usb:148f:30700", "usb:0000:1234", "usb:148:3070", "usb:+148:3070", "usb:148f:3070:x", "usb-1", "usb1x"} {
		if _, _, _, err := ParseUserlandSpec(spec); err == nil {
			t.Errorf("%q should not parse", spec)
		}
	}
}

func TestKernelRadioCaps(t *testing.T) {
	r := newKernelRadioFromEndpoint("wlan0", NewEndpointNoResolve(MonitorModeAddress, "aa:bb:cc:dd:ee:ff", "wlan0", 0))

	caps := r.Caps()
	if runtime.GOOS == "freebsd" || runtime.GOOS == "openbsd" {
		if caps != (Caps{}) || KernelCanInject() {
			t.Errorf("unexpected BSD kernel radio capabilities: %v", caps)
		}
		return
	}
	if !caps.Hop {
		t.Error("a kernel radio should report hopping support")
	}

	if caps.Inject != kernelCanInject {
		t.Errorf("inject cap %v does not match platform support %v", caps.Inject, kernelCanInject)
	}
}
