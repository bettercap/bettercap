package wifi

import (
	"errors"
	"os/exec"
	"strings"

	"github.com/bettercap/bettercap/v2/core"
)

// expectedNetworkManagerExitCode reports whether an nmcli exit code only means
// NetworkManager is not running or does not know the interface (e.g. a
// monitor/shadow vif), so there is nothing to release.
func expectedNetworkManagerExitCode(code int) bool {
	switch code {
	case 8, 10: // NetworkManager not running, connection/device does not exist
		return true
	default:
		return false
	}
}

func expectedNetworkManagerFailure(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	return expectedNetworkManagerExitCode(exitErr.ExitCode())
}

// execLog runs a command whose failure is not fatal, logging it at debug
// level.
func (mod *WiFiModule) execLog(name string, args ...string) error {
	out, err := core.Exec(name, args)
	if err != nil {
		mod.Debug("%s %s failed: %v (out: %s)", name, strings.Join(args, " "), err, out)
	}
	return err
}

// unmanageNetworkManager asks NetworkManager to leave an interface alone,
// best effort: with no nmcli around it just logs a hint at debug level.
func (mod *WiFiModule) unmanageNetworkManager(iface string) {
	if !core.HasBinary("nmcli") {
		mod.Debug("nmcli not found, NetworkManager might interfere with %s", iface)
		return
	}
	if err := mod.execLog("nmcli", "device", "set", iface, "managed", "no"); err != nil {
		if expectedNetworkManagerFailure(err) {
			mod.Debug("could not release %s from NetworkManager: %v", iface, err)
		} else {
			mod.Warning("could not release %s from NetworkManager: %v", iface, err)
		}
	}
}

// remanageNetworkManager hands an interface back to NetworkManager, best
// effort. It is the counterpart of unmanageNetworkManager and is called on
// teardown so the card can reconnect normally instead of being left down and
// unmanaged until a reboot.
func (mod *WiFiModule) remanageNetworkManager(iface string) {
	if !core.HasBinary("nmcli") {
		return
	}
	if err := mod.execLog("nmcli", "device", "set", iface, "managed", "yes"); err != nil {
		mod.Debug("could not hand %s back to NetworkManager: %v", iface, err)
	}
}
