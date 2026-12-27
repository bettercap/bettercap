//go:build !darwin && !freebsd && !openbsd && !netbsd

package network

// kernelCanInject is false on platforms where the OS wireless stack does not
// expose raw frame injection through libpcap (macOS, see issue #448). A
// userland radio (see network/usr) does not have this limit.
const kernelCanInject = true
