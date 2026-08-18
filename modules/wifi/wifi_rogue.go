package wifi

import (
	"io"
	"os"
	"sync/atomic"

	"github.com/bettercap/bettercap/v2/modules/wifi/rogue"
	"github.com/bettercap/bettercap/v2/network"
)

const rogueTapName = "bcap-tap"

// ibssShadowSSID is the default placeholder SSID of the acknowledgement
// shadow interfaces (see wifi.rogue.shadow_ssid).
const ibssShadowSSID = "shd-net"

type rogueState struct {
	running atomic.Bool
	ap      *rogue.RogueAP
	tap     *os.File
	nat     bool
	// captive-probe keeper (DNS+HTTP on the gateway), running when the rogue
	// has no upstream: io.Closer to keep this struct platform-neutral
	keeper io.Closer
	// upstream interface the NAT rules are bound to ("" = any), needed to
	// delete the exact rules on cleanup
	upstream string
	// the interface the active monitor vif replaced (wifi.interface value and
	// endpoint), restored by cleanup so a restart does not target the deleted
	// bcap-mon
	origIfaceName string
	origIface     *network.Endpoint
	// SSIDs whose real APs get their clients deauthenticated by the autosteer
	// loop (base SSID + pool), set at start time
	autosteerTargets map[string]bool
	// forward broadcast/multicast frames from the host stack to clients
	// (wifi.rogue.forward_mcast)
	forwardMcast bool
}

// RogueLeaseEvent is fired when the built-in DHCP server leases an address
// to a client.
type RogueLeaseEvent struct {
	Client string
	IP     string
	AP     string
}

// RogueCredEvent is fired when the rogue AP captures enterprise credentials.
type RogueCredEvent struct {
	Client   string
	Username string
	Password string
	Hash     string
	SSID     string
}

// RogueIdentityEvent is fired with the EAP identity of an enterprise client
// (the outer identity is sent in cleartext, before any trust decision).
type RogueIdentityEvent struct {
	Client   string
	Identity string
	Inner    bool
	SSID     string
}

// RogueBypassEvent is fired when an enterprise client accepts the PEAP TLV
// bypass (CVE-2023-52160) and is given a working connection.
type RogueBypassEvent struct {
	Client string
	SSID   string
}

// RogueWPA3Event is fired when an SAE client completes the exchange with a
// wordlist (or configured) password: the network password is known.
type RogueWPA3Event struct {
	Client   string
	Password string
}

// RoguePasspointEvent is fired when a client sends a pre-association
// GAS/ANQP query to the Passpoint rogue AP: the client's global
// (non-randomized) MAC address and the ANQP info IDs it asked for.
type RoguePasspointEvent struct {
	Client  string
	InfoIDs []uint16
}
