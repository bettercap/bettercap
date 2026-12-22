package wifi

import (
	"strings"

	"github.com/bettercap/bettercap/v2/core"
)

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
		mod.Warning("could not release %s from NetworkManager: %v", iface, err)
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
