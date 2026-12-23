//go:build freebsd || openbsd

package network

import (
	"errors"
	"net"
)

func getInterfaceName(iface net.Interface) string { return iface.Name }

func ForceMonitorMode(string) error                 { return errors.ErrUnsupported }
func SetInterfaceChannel(string, int) error         { return errors.ErrUnsupported }
func GetSupportedFrequencies(string) ([]int, error) { return nil, errors.ErrUnsupported }
