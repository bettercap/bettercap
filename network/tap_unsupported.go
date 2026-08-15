//go:build !linux

package network

import (
	"errors"
	"os"
)

func CreateTAP(name string) (*os.File, error) {
	return nil, errors.New("TAP interfaces are only supported on Linux")
}
