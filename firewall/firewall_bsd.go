//go:build freebsd || openbsd || netbsd

package firewall

import (
	"errors"

	"github.com/bettercap/bettercap/v2/network"
)

// No firewall rules or forwarding settings are managed on these platforms.
type unsupportedFirewall struct{}

func Make(_ *network.Endpoint) FirewallManager { return unsupportedFirewall{} }

func (unsupportedFirewall) IsForwardingEnabled() bool                  { return false }
func (unsupportedFirewall) EnableForwarding(bool) error                { return errors.ErrUnsupported }
func (unsupportedFirewall) EnableRedirection(*Redirection, bool) error { return errors.ErrUnsupported }
func (unsupportedFirewall) Restore()                                   {}
