//go:build freebsd || openbsd || netbsd

package network

import (
	"errors"
	"net"
)

const kernelCanInject = false

func getInterfaceName(iface net.Interface) string { return iface.Name }

func ForceMonitorMode(string) error                 { return errors.ErrUnsupported }
func SetInterfaceChannel(string, int) error         { return errors.ErrUnsupported }
func GetSupportedFrequencies(string) ([]int, error) { return nil, errors.ErrUnsupported }
