package network

import (
	"encoding/binary"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	iffTap    = 0x0002
	iffNoPI   = 0x1000
	tunSetIFF = 0x400454ca
	ifReqSize = 40 // sizeof(struct ifreq)
)

// CreateTAP creates a TAP interface with the given name and returns its file
// descriptor as an *os.File ready for reading/writing ethernet frames.
func CreateTAP(name string) (*os.File, error) {
	fd, err := syscall.Open("/dev/net/tun", syscall.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("could not open /dev/net/tun: %v", err)
	}

	var ifr [ifReqSize]byte
	copy(ifr[:15], name)
	binary.NativeEndian.PutUint16(ifr[16:18], iffTap|iffNoPI)

	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), tunSetIFF, uintptr(unsafe.Pointer(&ifr[0])))
	if errno != 0 {
		syscall.Close(fd)
		return nil, fmt.Errorf("could not create TAP %s: %v", name, errno)
	}

	return os.NewFile(uintptr(fd), name), nil
}
