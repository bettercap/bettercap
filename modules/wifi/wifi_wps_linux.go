//go:build linux

package wifi

import (
	"fmt"
	"net"
	"time"

	"github.com/bettercap/bettercap/v2/core"
	"github.com/bettercap/bettercap/v2/network"
)

// setupWPSIBSSShadow creates an IBSS shadow with its own MAC and joins the
// target channel without changing the monitor interface's MAC address. The
// WPS Registrar then uses the shadow MAC as its station address so the
// hardware acknowledges the AP's replies while the monitor interface only
// injects and captures.
func (mod *WiFiModule) setupWPSIBSSShadow(channel int) (net.HardwareAddr, error) {
	phy := network.InterfacePhy(mod.iface.Name())
	if phy == "" {
		return nil, fmt.Errorf("could not determine the phy of %s", mod.iface.Name())
	}
	mod.Info("creating IBSS shadow interface to handle AP acknowledgements ...")
	mod.execLog("iw", "dev", ibssShadowName, "del")
	if out, err := core.Exec("iw", []string{"phy", phy, "interface", "add", ibssShadowName, "type", "ibss"}); err != nil {
		return nil, fmt.Errorf("could not create IBSS interface: iw: out=%s err=%v", out, err)
	}
	mod.unmanageNetworkManager(ibssShadowName)
	mod.ibssShadowOrigMAC = nil // do not rewrite the monitor interface MAC
	mod.Debug("waiting for NetworkManager to settle on %s ...", ibssShadowName)
	time.Sleep(1500 * time.Millisecond)
	mac := mod.stabilizeIBSSShadow()
	if mac == nil {
		mod.teardownIBSSShadow()
		return nil, fmt.Errorf("could not read %s MAC address", ibssShadowName)
	}
	mod.execLog("ip", "link", "set", ibssShadowName, "up")
	if err := mod.joinIBSSShadow(channel, nil); err != nil {
		mod.teardownIBSSShadow()
		return nil, err
	}
	return mac, nil
}
