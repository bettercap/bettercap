//go:build darwin

package network

// kernelCanInject is false on macOS: Apple's wireless driver does not expose a
// raw transmit path to libpcap, see issue #448. A userland USB radio bypasses
// the OS driver entirely and can inject.
const kernelCanInject = false
