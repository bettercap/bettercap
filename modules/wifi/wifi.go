package wifi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bettercap/bettercap/v2/modules/utils"
	"github.com/bettercap/bettercap/v2/network"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/all" // and its chip drivers
	"github.com/bettercap/bettercap/v2/packets"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"

	"github.com/evilsocket/islazy/fs"
	"github.com/evilsocket/islazy/ops"
	"github.com/evilsocket/islazy/str"
)

// captureTimeoutSetter is implemented by radios whose capture read timeout can
// be tuned (the kernel radio). The raw bruteforce backend uses it to request a
// shorter block than the default.
type captureTimeoutSetter interface {
	SetCaptureTimeout(time.Duration)
}

type WiFiModule struct {
	session.SessionModule

	iface           *network.Endpoint
	radio           network.Radio
	bruteforce      *bruteforceConfig
	handle          network.Handle
	source          string
	region          string
	minRSSI         int
	apTTL           int
	staTTL          int
	channel         int
	hopPeriod       time.Duration
	hopChanges      chan bool
	frequencies     []int
	customChannels  bool
	ap              *network.AccessPoint
	stickChan       int
	shakesFile      string
	shakesAggregate bool
	shakesPPI       bool
	skipBroken      bool
	location        *wifiLocationTracker
	lifecycle       sync.Mutex
	stopCapture     context.CancelFunc
	// captureCtx ends when the capture is stopped, so a raw frame reader
	// waiting on it does not sit out its timeout after wifi.recon is turned off.
	captureCtx context.Context
	// rawTap feeds wifi.radio.read from the capture loop on kernel interfaces.
	rawTap         rawFrameTap
	usbMonitor     *usbMonitor
	deauthSkip     []net.HardwareAddr
	deauthSilent   bool
	deauthOpen     bool
	deauthAcquired bool
	assocSkip      []net.HardwareAddr
	assocSilent    bool
	assocOpen      bool
	assocAcquired  bool
	csaSilent      bool
	fakeAuthSilent bool
	filterProbeSTA *regexp.Regexp
	filterProbeAP  *regexp.Regexp
	apRunning      atomic.Bool
	showManuf      bool
	apConfig       packets.Dot11ApConfig
	probeMac       net.HardwareAddr
	writes         *sync.WaitGroup
	reads          *sync.WaitGroup
	chanLock       *sync.Mutex
	selector       *utils.ViewSelector

	// raw monitor-mode bruteforce backend (wifi_bruteforce_raw.go)
	rawRx             chan gopacket.Packet
	rawTransport      *rawTransport
	pcapTimeout       time.Duration
	ibssShadow        bool
	ibssShadowChannel int
	ibssShadowOrigMAC net.HardwareAddr
	activeMon         bool
	noM1Streak        int
	hopErrors         int

	rxDrops           int
	ibssShadowCellMAC net.HardwareAddr
	apShadow          bool
	shadowSSID        string
	rogue             *rogueState
	rogueSubnet       string

	saenguineLink   *saenguineLink
	saenguineCancel context.CancelFunc
	saenguineMu     sync.Mutex

	wpsMu     sync.Mutex
	wpsCancel context.CancelFunc
}

func NewWiFiModule(s *session.Session) *WiFiModule {
	mod := &WiFiModule{
		SessionModule:   session.NewSessionModule("wifi", s),
		iface:           s.Interface,
		location:        newWiFiLocationTracker(),
		bruteforce:      NewBruteForceConfig(),
		minRSSI:         -200,
		apTTL:           300,
		staTTL:          300,
		channel:         0,
		stickChan:       0,
		hopPeriod:       250 * time.Millisecond,
		hopChanges:      make(chan bool, 1),
		ap:              nil,
		skipBroken:      true,
		rogue:           &rogueState{},
		deauthSkip:      []net.HardwareAddr{},
		deauthSilent:    false,
		deauthOpen:      false,
		deauthAcquired:  false,
		assocSkip:       []net.HardwareAddr{},
		assocSilent:     false,
		assocOpen:       false,
		assocAcquired:   false,
		csaSilent:       false,
		fakeAuthSilent:  false,
		showManuf:       false,
		shakesAggregate: true,
		writes:          &sync.WaitGroup{},
		reads:           &sync.WaitGroup{},
		chanLock:        &sync.Mutex{},
	}

	mod.InitState("channels")
	mod.InitState("channel")

	mod.State.Store("channels", []int{})
	mod.State.Store("channel", 0)

	mod.AddParam(session.NewStringParameter("wifi.interface",
		"",
		"",
		"If filled, will use this interface name instead of the one provided by the -iface argument or detected automatically. Run wifi.radio.show to list connected USB radios, then select 'usbN' or 'usb:VID:PID'."))

	mod.registerRadioHandlers()

	mod.AddHandler(session.NewModuleHandler("wifi.recon on", "",
		"Start 802.11 wireless base stations discovery and channel hopping.",
		func(args []string) error {
			return mod.Start()
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.recon off", "",
		"Stop 802.11 wireless base stations discovery and channel hopping.",
		func(args []string) error {
			return mod.Stop()
		}))

	mod.AddParam(session.NewStringParameter("wifi.bruteforce.target",
		mod.bruteforce.target,
		"",
		"One or more comma separated targets to bruteforce as ESSID or BSSID. Leave empty to bruteforce all visibile access points."))

	mod.AddParam(session.NewStringParameter("wifi.bruteforce.wordlist",
		mod.bruteforce.wordlist,
		"",
		"Wordlist file to use for bruteforcing."))

	mod.AddParam(session.NewIntParameter("wifi.bruteforce.workers",
		fmt.Sprintf("%d", mod.bruteforce.workers),
		"How many parallel workers. WARNING: Some routers will ban multiple concurrent attempts."))

	mod.AddParam(session.NewBoolParameter("wifi.bruteforce.wide",
		fmt.Sprintf("%v", mod.bruteforce.wide),
		"Attempt a password for each access point before moving to the next one."))

	mod.AddParam(session.NewBoolParameter("wifi.bruteforce.stop_at_first",
		fmt.Sprintf("%v", mod.bruteforce.stop_at_first),
		"Stop bruteforcing after the first successful attempt."))

	mod.AddParam(session.NewIntParameter("wifi.bruteforce.timeout",
		fmt.Sprintf("%d", mod.bruteforce.timeout),
		"Timeout in seconds for each association attempt."))

	mod.AddParam(session.NewStringParameter("wifi.bruteforce.backend",
		mod.bruteforce.backend,
		"^(raw|wpa_supplicant)$",
		"Backend for bruteforce attempts: 'raw' performs pure Go 802.11 authentication (WEP, WPA, WPA2 and WPA3-SAE) from the monitor interface - an IBSS shadow or active-monitor interface is created automatically so that frames are ACKed at the PHY level; 'wpa_supplicant' spawns the system wpa_supplicant on a managed interface."))

	mod.AddHandler(session.NewModuleHandler("wifi.bruteforce on", "",
		"Attempts to bruteforce WiFi authentication.",
		func(args []string) error {
			return mod.startBruteforce()
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.bruteforce off", "",
		"Stop previously started bruteforcing.",
		func(args []string) error {
			return mod.stopBruteforce()
		}))

	mod.AddParam(session.NewStringParameter("wifi.rogue.ssid",
		"FreeWiFi",
		"",
		"Base SSID advertised by the rogue access point. May be empty: then there is no base identity and only the attraction set (karma/loud/pool/learned SSIDs) is served."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.encryption",
		"open",
		"^(open|wpa2|wpa3|wpa3-only|enterprise|owe)$",
		"Security advertised by the rogue AP: 'open' bridges client traffic (DHCP, NAT), 'wpa2' captures WPA2 half-handshakes, 'wpa3'/'wpa3-only' harvest SAE commit/confirm exchanges (offline dictionary material; full AP when the password is known), 'enterprise' captures EAP credentials (PEAP/MSCHAPv2, GTC), 'owe' runs Enhanced Open (encrypted, no password)."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.bssid",
		"",
		"",
		"BSSID of the rogue AP. Defaults to the interface MAC address."))

	mod.AddParam(session.NewIntParameter("wifi.rogue.channel",
		"0",
		"Channel to run the rogue AP on (0 = keep the current one)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.karma",
		"true",
		"Answer any directed probe request and learn per-client preferred network lists (KARMA/MANA)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.loud",
		"false",
		"Answer broadcast probes and beacon with the global learned SSID list (loud mode)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.hidden",
		"true",
		"Also emit a blank SSID beacon to trigger hidden network probing (iOS)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.dhcp",
		"true",
		"Run the built-in DHCP server for clients of the rogue AP."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.subnet",
		"10.0.0.0/24",
		"",
		"Subnet used for the rogue AP DHCP pool; the gateway takes the first address and clients get .100-.199 of it."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.upstream",
		"",
		"",
		"Upstream interface used for rogue client NAT (e.g. eth0). When empty, any interface with a route is used."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.route_overlap",
		"true",
		"Push the route overlap trick (0.0.0.0/1 + 128.0.0.0/1) via DHCP options 121/249."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.dhcp.routes",
		"",
		"",
		"Comma separated CIDRs pushed to rogue clients as classless static routes via us (DHCP options 121/249), e.g. public ranges to pull out of a client VPN tunnel (TunnelCrack LocalNet style)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.forward",
		"true",
		"Enable IP forwarding and NAT (masquerade) for rogue clients to the internet."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.forward_mcast",
		"true",
		"Forward broadcast/multicast frames from the host stack to rogue clients (mDNS, RAs, discovery chatter). Disable to keep the air clean of host junk."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.captive_portal",
		"",
		"",
		"Path to a directory served as a captive portal: connecting devices get the platform popup (its index.html answers the connectivity checks), every other page is served from it. Empty disables. Requires wifi.rogue.dhcp."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.captive_portal_api",
		"",
		"",
		"Optional RFC 8908 Captive Portal API URL advertised to clients via DHCP option 114 (max 255 bytes). Android may use this for the Captive Portal API and Custom Tabs login flow."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.password",
		"",
		"",
		"WPA2 password for the rogue AP. When set, clients complete the full 4-way handshake and get a working encrypted data path; when empty, only the half handshake is captured."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.enterprise.cert",
		"",
		"",
		"Optional PEM certificate path for the enterprise rogue AP PEAP server. Loaded if present, generated and persisted otherwise (with wifi.rogue.enterprise.key), so clients keep trusting it across restarts."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.enterprise.key",
		"",
		"",
		"Optional PEM private key path for the enterprise rogue AP PEAP server."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.enterprise.cn",
		"",
		"",
		"Common name for the generated enterprise PEAP server certificate (e.g. the target organization's RADIUS server name, for trust-prompt realism)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.enterprise.tlv_bypass",
		"false",
		"Acknowledge enterprise authentications right after the TLS handshake (CVE-2023-52160): vulnerable clients (wpa_supplicant <= 2.10, no certificate validation) get a working connection without sending credentials."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.wpa3.tdi",
		"false",
		"Include the Transition Disable KDE in completed WPA3 handshakes: clients then permanently refuse WPA2 for this SSID (locks them onto WPA3 personas / out of WPA2 real APs)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.soft_deauth",
		"true",
		"After capturing a client's M2, kick it off with a reason-5 (AP busy) deauth: Android excludes this from wrong-password marking, so the client keeps re-associating and offering fresh M2s without blocklist escalation."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.autosteer",
		"false",
		"Periodically deauthenticate clients of the real APs we impersonate (base and pool SSIDs) so they roam to the rogue."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.ack_shadow",
		"ibss",
		"^(ibss|ap|none)$",
		"How to generate hardware acknowledgements for client frames: 'ibss' (ad-hoc shadow, widest driver support), 'ap' (kernel AP shadow: infrastructure frames only, needed by iOS firmwares that reset on ad-hoc frames from their AP's MAC), 'none' (no ACKs, association may fail)."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.shadow_ssid",
		ibssShadowSSID,
		"",
		"SSID used by the acknowledgement shadow interface (its placeholder network name on the air)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.modern_phy",
		"true",
		"Clone the real APs' PHY capabilities (HT/VHT/HE) and advertise zero load: wins scan-selection tie-breaks against the real AP."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.wpa3.wordlist",
		"",
		"",
		"Wordlist for the online dictionary attack against SAE clients of the rogue AP (one password tested per client commit/confirm exchange; clients retry indefinitely)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.owe_transition",
		"false",
		"Advertise an OWE companion BSS on the open base SSID: OWE-capable clients (Android 12+) with the open network saved upgrade to an encrypted link we can still read."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.pool",
		"attwifi,xfinitywifi,Nintendo_Zone1,NZ@McD1,BTWiFi-with-FON,linksys,NETGEAR,FreeWifi",
		"",
		"Comma separated extra SSIDs to impersonate (beacon and answer to), on top of the learned ones. Defaults are known auto-join magnets (carrier offload, Nintendo Zone, legacy defaults)."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.pool.creds",
		"Tesla Guest:abcd123456,sonoffDiy:20170618sn",
		"",
		"Comma separated ssid:password pairs giving impersonated SSIDs a WPA2 persona clients can fully connect to (defaults are documented device auto-join credentials)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.essid_strip",
		"false",
		"Append a carriage return to impersonated SSIDs: renders identically but is a different profile to the client, defeating the 'security settings changed' auto-connect block (Windows)."))

	mod.AddParam(session.NewBoolParameter("wifi.rogue.passpoint",
		"false",
		"Advertise Passpoint/Hotspot 2.0 (802.11u interworking) on the enterprise persona and answer GAS/ANQP queries: clients with matching Passpoint profiles (OpenRoaming, eduroam, carrier offload) auto-join, the others leak their global MAC in pre-association queries."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.passpoint.ois",
		"5a03ba0000,001bc50460",
		"",
		"Comma separated hex roaming consortium OIs (3 or 5 bytes each) advertised by the Passpoint rogue AP. Defaults are OpenRoaming and eduroam."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.passpoint.realms",
		"",
		"",
		"Comma separated NAI realms advertised via ANQP (e.g. eduroam.org): clients with matching Passpoint credentials auto-join."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.passpoint.domains",
		"",
		"",
		"Comma separated domain names (home FQDNs) advertised via the ANQP Domain Name element."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.passpoint.mccmnc",
		"",
		"^([0-9]{5}|[0-9]{6})?$",
		"MCC+MNC (5 or 6 digits) for the 3GPP Cellular Network ANQP element (SIM/IMSI-based Passpoint bait, e.g. 00101). Empty = do not answer 3GPP queries."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.filter.ssid",
		"",
		"",
		"Comma separated SSIDs to include or exclude from impersonation (the base SSID is always served)."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.filter.ssid.mode",
		"allow",
		"^(allow|deny)$",
		"Filter mode for wifi.rogue.filter.ssid: 'allow' impersonates only the listed SSIDs, 'deny' impersonates all but them."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.filter.mac",
		"",
		"",
		"Comma separated client MAC addresses to include or exclude."))

	mod.AddParam(session.NewStringParameter("wifi.rogue.filter.mac.mode",
		"allow",
		"^(allow|deny)$",
		"Filter mode for wifi.rogue.filter.mac: 'allow' serves only the listed clients, 'deny' serves all but them."))

	mod.AddParam(session.NewIntParameter("wifi.rogue.deauth.reason",
		"3",
		"Reason code used by wifi.rogue.deauth (raw 802.11 value). 3 triggers a client rescan and auto-reconnects everywhere; avoid 4/6/7 (wpa_supplicant rejoins the same BSSID without scanning) and 8 (ESP32 stops auto-reconnecting)."))

	mod.AddParam(session.NewIntParameter("wifi.rogue.bait.timeout",
		"25",
		"Seconds wifi.rogue.bait keeps transmitting the bait probe response while waiting for a probe request from the target."))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue on", "",
		"Start the rogue access point (KARMA/MANA).",
		func(args []string) error {
			return mod.startRogue()
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue off", "",
		"Stop the rogue access point.",
		func(args []string) error {
			return mod.stopRogue()
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue show", "",
		"Show the rogue AP status: connected clients, their IPs and traffic.",
		func(args []string) error {
			return mod.showRogue()
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue.deauth MAC [AP_BSSID]", `^wifi\.rogue\.deauth\s+([0-9a-fA-F:]{17})\s*([0-9a-fA-F:]{17})?$`,
		"Deauthenticate a client off its access point (the AP is looked up in the collected stations when not given).",
		func(args []string) error {
			return mod.rogueDeauth(args[0], args[1])
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue.csa BSSID", `^wifi\.rogue\.csa\s+([0-9a-fA-F:]{17})$`,
		"Announce the given access point is moving to the rogue's channel (channel switch announcement flood, works on 802.11w/PMF links).",
		func(args []string) error {
			return mod.rogueCSA(args[0])
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue.btm MAC [AP_BSSID]", `^wifi\.rogue\.btm\s+([0-9a-fA-F:]{17})\s*([0-9a-fA-F:]{17})?$`,
		"Steer a client to the rogue AP with 802.11v BSS Transition Management requests, spoofed as its current AP (the AP is looked up in the collected stations when not given).",
		func(args []string) error {
			return mod.rogueBTM(args[0], args[1])
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue.raw HEX", `(?i)^wifi\.rogue\.raw\s+([a-f0-9]+)$`,
		"Transmit one raw 802.11 frame while the rogue AP is running (MPDU hex, no radiotap header or FCS) on its current channel.",
		func(args []string) error {
			return mod.rogueRaw(args[0])
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue.probe MAC SSID CHANNEL [IES_HEX]", `(?i)^wifi\.rogue\.probe\s+([0-9a-f:]{17})\s+(\S+)\s+(\d+)(?:\s+([a-f0-9]+))?$`,
		"Send a custom probe response from the rogue BSSID to MAC, with optional raw information elements (id+len+body hex) appended verbatim. Use '-' as SSID for a hidden SSID.",
		func(args []string) error {
			channel, err := strconv.Atoi(args[2])
			if err != nil {
				return err
			}
			return mod.rogueProbe(args[0], args[1], channel, args[3])
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue.move CHANNEL", `^wifi\.rogue\.move\s+(\d+)$`,
		"Send a CSA from the rogue AP and move the rogue radio/shadow to another channel without restarting it.",
		func(args []string) error {
			channel, err := strconv.Atoi(args[0])
			if err != nil {
				return err
			}
			return mod.rogueMove(channel)
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue.bait MAC CHANNEL", `(?i)^wifi\.rogue\.bait\s+([0-9a-f:]{17})\s+(\d+)$`,
		"Transmit a crafted EHT/RNR bait probe response for MAC on the current channel for up to wifi.rogue.bait.timeout seconds (ending early when MAC probes), announcing CHANNEL in the DS/RNR elements.",
		func(args []string) error {
			channel, err := strconv.Atoi(args[1])
			if err != nil {
				return err
			}
			return mod.rogueBait(args[0], channel)
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.rogue.chain MAC CHANNEL CHANNEL", `(?i)^wifi\.rogue\.chain\s+([0-9a-f:]{17})\s+(\d+)\s+(\d+)$`,
		"Run the two-stage bait/CSA chain for MAC: bait and move to the first channel, then bait and move to the second channel.",
		func(args []string) error {
			first, err := strconv.Atoi(args[1])
			if err != nil {
				return err
			}
			second, err := strconv.Atoi(args[2])
			if err != nil {
				return err
			}
			return mod.rogueChain(args[0], first, second)
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.clear", "",
		"Clear all access points collected by the WiFi discovery module.",
		func(args []string) error {
			mod.Session.WiFi.Clear()
			if mod.location != nil {
				mod.location.clear()
			}
			return nil
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.recon MAC", "wifi.recon ((?:[0-9A-Fa-f]{2}[:-]){5}(?:[0-9A-Fa-f]{2}))",
		"Set 802.11 base station address to filter for.",
		func(args []string) error {
			bssid, err := net.ParseMAC(args[0])
			if err != nil {
				return err
			} else if ap, found := mod.Session.WiFi.Get(bssid.String()); found {
				mod.chanLock.Lock()
				defer mod.chanLock.Unlock()
				mod.ap = ap
				mod.stickChan = ap.Snapshot().Channel
				mod.notifyHopper()
				return nil
			}
			return fmt.Errorf("could not find station with BSSID %s", args[0])
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.recon clear", "",
		"Remove the 802.11 base station filter.",
		func(args []string) (err error) {
			mod.lifecycle.Lock()
			defer mod.lifecycle.Unlock()
			mod.chanLock.Lock()
			defer mod.chanLock.Unlock()
			mod.ap = nil
			mod.stickChan = 0
			mod.customChannels = false
			// same nil-check wifi.recon.channel clear already has just above --
			// this handler can run before the module's own iface is set (e.g.
			// pwnagotchi calling it at the very start of a recon cycle, right
			// after (re)connecting, before wifi.recon on has actually started
			// the module) and mod.iface.Name() on a nil iface is a crash, not
			// a graceful error, without this check
			if mod.iface == nil {
				return fmt.Errorf("wifi.interface not set or not found")
			}
			freqs, err := mod.supportedFrequencies()
			if err == nil {
				mod.setFrequenciesLocked(freqs)
			}
			mod.notifyHopper()
			return err
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.client.probe.sta.filter FILTER", "wifi.client.probe.sta.filter (.+)",
		"Use this regular expression on the station address to filter client probes, 'clear' to reset the filter.",
		func(args []string) (err error) {
			filter := args[0]
			if filter == "clear" {
				mod.filterProbeSTA = nil
				return
			} else if mod.filterProbeSTA, err = regexp.Compile(filter); err != nil {
				return
			}
			return
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.client.probe.ap.filter FILTER", "wifi.client.probe.ap.filter (.+)",
		"Use this regular expression on the access point name to filter client probes, 'clear' to reset the filter.",
		func(args []string) (err error) {
			filter := args[0]
			if filter == "clear" {
				mod.filterProbeAP = nil
				return
			} else if mod.filterProbeAP, err = regexp.Compile(filter); err != nil {
				return
			}
			return
		}))

	minRSSI := session.NewIntParameter("wifi.rssi.min",
		"-200",
		"Minimum WiFi signal strength in dBm.")

	mod.AddObservableParam(minRSSI, func(v string) {
		if err, v := minRSSI.Get(s); err != nil {
			mod.Error("%v", err)
		} else if mod.minRSSI = v.(int); mod.Started {
			mod.Info("wifi.rssi.min set to %d", mod.minRSSI)
		}
	})

	deauth := session.NewModuleHandler("wifi.deauth BSSID", `^wifi\.deauth\s+(.+)$`,
		"Start an 802.11 deauth attack. The argument can be a client or AP BSSID, an exact ESSID, a case-sensitive ESSID wildcard expression such as 'Corp*', 'all', '*', or the broadcast BSSID. ESSID targets apply to every visible AP with a matching name.",
		func(args []string) error {
			return mod.startDeauth(args[0])
		})

	deauth.Complete("wifi.deauth", mod.deauthCompleter)

	mod.AddHandler(deauth)

	probe := session.NewModuleHandler("wifi.probe BSSID ESSID",
		`wifi\.probe\s+([a-fA-F0-9:]{11,})\s+([^\s].+)`,
		"Sends a fake client probe with the given station BSSID, searching for ESSID.",
		func(args []string) (err error) {
			if mod.probeMac, err = net.ParseMAC(args[0]); err != nil {
				return err
			}
			return mod.startProbing(mod.probeMac, args[1])
		})

	probe.Complete("wifi.probe", s.WiFiCompleterFull)

	mod.AddHandler(probe)

	channelSwitchAnnounce := session.NewModuleHandler("wifi.channel_switch_announce BSSID CHANNEL ", `wifi\.channel_switch_announce ((?:[a-fA-F0-9:]{11,}))\s+((?:[0-9]+))`,
		"Start a 802.11 channel hop attack, all client will be forced to change the channel lead to connection down.",
		func(args []string) error {
			bssid, err := net.ParseMAC(args[0])
			if err != nil {
				return err
			}
			channel, _ := strconv.Atoi(args[1])
			if channel > 180 || channel < 1 {
				return fmt.Errorf("%d is not a valid channel number", channel)
			}
			return mod.startCSA(bssid, int8(channel))
		})

	channelSwitchAnnounce.Complete("wifi.channel_switch_announce", s.WiFiCompleterFull)

	mod.AddHandler(channelSwitchAnnounce)

	fakeAuth := session.NewModuleHandler("wifi.fake_auth bssid client", `wifi\.fake_auth ((?:[a-fA-F0-9:]{11,}))\s+((?:[a-fA-F0-9:]{11,}))`,
		"send an fake authentication with client mac to ap lead to client disconnect",
		func(args []string) error {
			bssid, err := net.ParseMAC(args[0])
			if err != nil {
				return err
			}
			client, err := net.ParseMAC(args[1])
			if err != nil {
				return err
			}
			return mod.startFakeAuth(bssid, client)
		})

	fakeAuth.Complete("wifi.fake_auth", s.WiFiCompleterFull)

	mod.AddHandler(fakeAuth)

	mod.AddParam(session.NewBoolParameter("wifi.channel_switch_announce.silent",
		"false",
		"If true, messages from wifi.channel_switch_announce will be suppressed."))

	mod.AddParam(session.NewBoolParameter("wifi.fake_auth.silent",
		"false",
		"If true, messages from wifi.fake_auth will be suppressed."))

	mod.AddParam(session.NewStringParameter("wifi.deauth.skip",
		"",
		"",
		"Comma separated list of BSSID to skip while sending deauth packets."))

	mod.AddParam(session.NewBoolParameter("wifi.deauth.silent",
		"false",
		"If true, messages from wifi.deauth will be suppressed."))

	mod.AddParam(session.NewBoolParameter("wifi.deauth.open",
		"true",
		"Send wifi deauth packets to open networks."))

	mod.AddParam(session.NewBoolParameter("wifi.deauth.acquired",
		"false",
		"Send wifi deauth packets from AP's for which key material was already acquired."))

	assoc := session.NewModuleHandler("wifi.assoc BSSID", `^wifi\.assoc\s+(.+)$`,
		"Send an association request to receive an RSN PMKID key. The argument can be an AP BSSID, an exact ESSID, a case-sensitive ESSID wildcard expression such as 'Corp*', 'all', '*', or the broadcast BSSID. ESSID targets apply to every visible AP with a matching name.",
		func(args []string) error {
			return mod.startAssoc(args[0])
		})

	assoc.Complete("wifi.assoc", mod.assocCompleter)

	mod.AddHandler(assoc)

	apTTL := session.NewIntParameter("wifi.ap.ttl",
		"300",
		"Seconds of inactivity for an access points to be considered not in range anymore.")

	mod.AddObservableParam(apTTL, func(v string) {
		if err, v := apTTL.Get(s); err != nil {
			mod.Error("%v", err)
		} else if mod.apTTL = v.(int); mod.Started {
			mod.Info("wifi.ap.ttl set to %d", mod.apTTL)
		}
	})

	staTTL := session.NewIntParameter("wifi.sta.ttl",
		"300",
		"Seconds of inactivity for a client station to be considered not in range or not connected to its access point anymore.")

	mod.AddObservableParam(staTTL, func(v string) {
		if err, v := staTTL.Get(s); err != nil {
			mod.Error("%v", err)
		} else if mod.staTTL = v.(int); mod.Started {
			mod.Info("wifi.sta.ttl set to %d", mod.staTTL)
		}
	})

	mod.AddParam(session.NewStringParameter("wifi.region",
		"",
		"",
		"Set the WiFi region to this value before activating the interface."))

	mod.AddParam(session.NewStringParameter("wifi.txpower", "default", `^(default|auto|[+-]?[0-9]+(dBm)?)$`,
		"Startup TX power in dBm. The default uses factory power on USB and 30 dBm on kernel interfaces. Use 0 or auto for automatic power, or 0dBm for an explicit zero target."))

	mod.AddParam(session.NewStringParameter("wifi.assoc.skip",
		"",
		"",
		"Comma separated list of BSSID to skip while sending association requests."))

	mod.AddParam(session.NewBoolParameter("wifi.assoc.silent",
		"false",
		"If true, messages from wifi.assoc will be suppressed."))

	mod.AddParam(session.NewBoolParameter("wifi.assoc.open",
		"false",
		"Send association requests to open networks."))

	mod.AddParam(session.NewBoolParameter("wifi.assoc.acquired",
		"false",
		"Send association to AP's for which key material was already acquired."))

	mod.AddHandler(session.NewModuleHandler("wifi.ap", "",
		"Inject fake management beacons in order to create a rogue access point.",
		func(args []string) error {
			if err := mod.parseApConfig(); err != nil {
				return err
			} else {
				return mod.startAp()
			}
		}))

	mod.AddParam(session.NewStringParameter("wifi.handshakes.file",
		"~/bettercap-wifi-handshakes.pcap",
		"",
		"File path of the pcap file to save handshakes to."))

	mod.AddParam(session.NewBoolParameter("wifi.handshakes.aggregate",
		"true",
		"If true, all handshakes will be saved inside a single file, otherwise a folder with per-network pcap files will be created."))

	mod.AddParam(session.NewBoolParameter("wifi.handshakes.ppi",
		"false",
		"If true, handshake packets are saved in PPI format with the current GPS fix embedded as a PPI GPS field when available."))

	mod.AddParam(session.NewStringParameter("wifi.ap.ssid",
		"FreeWiFi",
		"",
		"SSID of the fake access point."))

	mod.AddParam(session.NewStringParameter("wifi.ap.bssid",
		session.ParamRandomMAC,
		"[a-fA-F0-9]{2}:[a-fA-F0-9]{2}:[a-fA-F0-9]{2}:[a-fA-F0-9]{2}:[a-fA-F0-9]{2}:[a-fA-F0-9]{2}",
		"BSSID of the fake access point."))

	mod.AddParam(session.NewIntParameter("wifi.ap.channel",
		"1",
		"Channel of the fake access point."))

	mod.AddParam(session.NewBoolParameter("wifi.ap.encryption",
		"true",
		"If true, the fake access point will use WPA2, otherwise it'll result as an open AP."))

	mod.AddHandler(session.NewModuleHandler("wifi.show.wps BSSID",
		`wifi\.show\.wps ((?:[a-fA-F0-9:]{11,})|all|\*)`,
		"Show WPS information about a given station (use 'all', '*' or a broadcast BSSID for all).",
		func(args []string) error {
			if args[0] == "all" || args[0] == "*" {
				args[0] = "ff:ff:ff:ff:ff:ff"
			}
			return mod.ShowWPS(args[0])
		}))

	mod.AddParam(session.NewStringParameter("wifi.wps.mode",
		"auto",
		"^(auto|rt|ecos|ecos-simple|rtl|simplest|knuth)$",
		"Pixie-Dust offline PIN recovery mode: auto tries the built-in weak PRNGs in order, or force rt (Ralink/MediaTek), ecos/ecos-simple (eCos LCG), rtl (RTL819x time seed), simplest or knuth."))
	mod.AddParam(session.NewIntParameter("wifi.wps.timeout",
		"5",
		"Timeout in seconds for each WPS authentication/EAP exchange step."))
	mod.AddParam(session.NewIntParameter("wifi.wps.brute.delay",
		"0",
		"Milliseconds to wait between online WPS PIN brute-force attempts. Increase this when an access point rate-limits or drops rapid attempts."))
	mod.AddParam(session.NewIntParameter("wifi.wps.brute.retries",
		"2",
		"Retries for the current WPS PIN candidate when an exchange fails with a transport error instead of an explicit WSC NACK."))
	mod.AddParam(session.NewIntParameter("wifi.wps.brute.lock_delay",
		"60",
		"Seconds to wait when the access point reports WPS setup locked before retrying the same candidate. Set to 0 to abort on lockout."))
	mod.AddParam(session.NewIntParameter("wifi.wps.brute.progress",
		"100",
		"Log online WPS PIN brute-force progress every N candidates (0 disables periodic progress logs)."))
	mod.AddHandler(session.NewModuleHandler("wifi.wps BSSID [PIN|empty|capture|brute]",
		`^wifi\.wps(?:\s+(.*))?$`,
		"Run the built-in WPS attack (reaver/Pixie-Dust functionality) against a WPS access point: 'wifi.wps BSSID' associates as a WPS Registrar, captures M1-M3, recovers the PIN offline via Pixie-Dust and completes WPS enrollment (M4-M8) to recover the SSID and WPA PSK; 'wifi.wps BSSID PIN' uses a known 8-digit (or 'empty') PIN; 'wifi.wps BSSID brute' runs the online exhaustive PIN search (10,000 first halves + 1,000 second halves); 'wifi.wps BSSID capture' only prints the captured Pixie-Dust parameters; 'wifi.wps stop' stops the running attack.",
		func(args []string) error {
			cmd := ""
			if len(args) > 0 {
				cmd = args[0]
			}
			return mod.handleWPSCommand(cmd)
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.show", "",
		"Show current wireless stations list (default sorting by essid).",
		func(args []string) error {
			return mod.Show()
		}))

	mod.selector = utils.ViewSelectorFor(&mod.SessionModule, "wifi.show",
		[]string{"rssi", "bssid", "essid", "channel", "encryption", "clients", "seen", "sent", "rcvd"}, "rssi asc")

	mod.AddParam(session.NewBoolParameter("wifi.show.manufacturer",
		"false",
		"If true, wifi.show will also show the devices manufacturers."))

	mod.AddHandler(session.NewModuleHandler("wifi.recon.channel CHANNEL", `wifi\.recon\.channel[\s]+([0-9]+(?:[, ]+[0-9]+)*|clear)`,
		"WiFi channels (comma separated) or 'clear' for channel hopping.",
		func(args []string) (err error) {
			mod.lifecycle.Lock()
			defer mod.lifecycle.Unlock()
			mod.chanLock.Lock()
			defer mod.chanLock.Unlock()
			freqs := []int{}

			if args[0] != "clear" {
				mod.Debug("setting hopping channels to %s", args[0])
				var supported []int
				_, usb := mod.radio.(diagnosticRadio)
				if usb {
					if supported, err = mod.radio.Channels(); err != nil {
						return err
					}
				}
				for _, s := range str.Comma(args[0]) {
					ch, err := strconv.Atoi(s)
					if err != nil {
						return err
					}
					f := network.Dot11Chan2Freq(ch)
					if usb {
						f = advertisedFrequency(supported, ch)
					}
					if ch <= 0 || f == 0 {
						return fmt.Errorf("%d is not an available wifi channel", ch)
					}
					freqs = append(freqs, f)
				}
				mod.customChannels = true
			} else {
				mod.customChannels = false
				mod.Debug("resetting hopping channels")
				if mod.iface == nil {
					return fmt.Errorf("wifi.interface not set or not found")
				} else if freqs, err = mod.supportedFrequencies(); err != nil {
					return err
				}
			}

			mod.setFrequenciesLocked(freqs)
			mod.notifyHopper()
			return nil
		}))

	mod.AddParam(session.NewStringParameter("wifi.source.file",
		"",
		"",
		"If set, the wifi module will read from this pcap file instead of the hardware interface."))

	mod.AddParam(session.NewIntParameter("wifi.hop.period",
		"250",
		"If channel hopping is enabled (empty wifi.recon.channel), this is the time in milliseconds the algorithm will hop on every channel (it'll be doubled if both 2.4 and 5.0 bands are available)."))

	mod.AddParam(session.NewBoolParameter("wifi.skip-broken",
		"true",
		"If true, dot11 packets with an invalid checksum will be skipped."))

	mod.registerLocationHandlers()
	mod.registerSaenguineHandlers()

	return mod
}

func (mod *WiFiModule) Name() string {
	return "wifi"
}

func (mod *WiFiModule) Description() string {
	return "A module to monitor and perform wireless attacks on 802.11."
}

func (mod *WiFiModule) Author() string {
	return "Simone Margaritelli <evilsocket@gmail.com> && Gianluca Braga <matrix86@gmail.com>"
}

const (
	// errNoRadioInjection is returned when a command needs to transmit raw
	// 802.11 frames but the configured radio cannot (for example the macOS
	// kernel driver, see issue #448).
	errNoRadioInjection = "the configured radio cannot inject 802.11 frames (%s), use a supported USB adapter as wifi.interface (e.g. 'usb0') or a monitor mode interface with injection support"
)

// supportedFrequencies returns the frequencies the configured radio supports,
// or the legacy interface lookup when reading from a pcap file (no radio).
func (mod *WiFiModule) supportedFrequencies() ([]int, error) {
	if mod.radio != nil {
		return mod.radio.Channels()
	} else if mod.iface == nil {
		return nil, fmt.Errorf("wifi.interface not set or not found")
	}

	return network.GetSupportedFrequencies(mod.iface.Name())
}

// requiresInjection fails when the configured radio cannot transmit, instead
// of accepting the command and then logging an error for every frame.
func (mod *WiFiModule) requiresInjection(what string) error {
	if mod.source != "" || mod.radio == nil {
		return fmt.Errorf("%s requires a live Wi-Fi radio: %w", what, errors.ErrUnsupported)
	}
	if caps := mod.radio.Caps(); !caps.Inject {
		return fmt.Errorf("%s: "+errNoRadioInjection+": %w", what, caps, errors.ErrUnsupported)
	}

	return nil
}

func (mod *WiFiModule) setFrequenciesLocked(freqs []int) {
	mod.Debug("new frequencies: %v", freqs)

	_, usb := mod.radio.(diagnosticRadio)
	validFreqs := []int{}
	channels := []int{}
	for _, freq := range freqs {
		// Some devices support frequencies that don't correspond to valid WiFi channels.
		// While interesting, they are unlikely to be useful to us.
		channel := network.Dot11Freq2Chan(freq)
		if channel <= 0 || (!usb && freq != network.Dot11Chan2Freq(channel)) {
			continue
		}

		if !slices.Contains(channels, channel) {
			validFreqs = append(validFreqs, freq)
			channels = append(channels, channel)
		}
	}

	if len(validFreqs) < len(freqs) {
		mod.Debug("valid frequencies: %v", validFreqs)
	}
	mod.frequencies = validFreqs

	sort.Ints(channels)

	mod.State.Store("channels", channels)

	mod.Info("channels: %v", channels)
}

type powerMode uint8

const (
	leavePower powerMode = iota
	autoPower
	fixedPower
)

func startupTxPower(value string, usb bool) (int, powerMode, error) {
	if value == "default" {
		if usb {
			return 0, leavePower, nil
		}
		return 30, fixedPower, nil
	}
	if value == "auto" {
		return 0, autoPower, nil
	}
	dbm, err := strconv.Atoi(strings.TrimSuffix(value, "dBm"))
	if err != nil {
		return 0, leavePower, err
	}
	if dbm == 0 && !strings.HasSuffix(value, "dBm") {
		return 0, autoPower, nil
	}
	return dbm, fixedPower, nil
}

type powerFailure uint8

const (
	powerQuiet powerFailure = iota
	powerWarn
	powerFatal
)

var iwErrnoPattern = regexp.MustCompile(`\((-\d+)\)`)

// iwErrorCode extracts the negative errno iw reports as "(-N)".
func iwErrorCode(err error) (int, bool) {
	if err == nil {
		return 0, false
	}
	match := iwErrnoPattern.FindStringSubmatch(err.Error())
	if len(match) != 2 {
		return 0, false
	}
	code, perr := strconv.Atoi(match[1])
	if perr != nil {
		return 0, false
	}
	return code, true
}

// expectedKernelTxPowerError reports whether a kernel TX power failure is a
// known driver/platform limitation rather than an unexpected error. EIO (-5)
// is what brcmfmac firmware returns for any txpower request, EOPNOTSUPP (-95)
// is a driver without txpower control, and errors.ErrUnsupported means the
// platform has no iw/iwconfig.
func expectedKernelTxPowerError(err error) bool {
	if errors.Is(err, errors.ErrUnsupported) {
		return true
	}
	code, ok := iwErrorCode(err)
	return ok && (code == -5 || code == -95)
}

// startupTxPowerFailure decides what a failed startup TX power setting means.
// A USB driver reports precisely what it cannot do, so its failures stop the
// module. A kernel interface never did: some drivers reject the request, and
// macOS and Windows have no iw or iwconfig to make it with. Expected
// limitations stay at debug level for default/automatic settings; anything
// else, or an explicit power that could not be applied, is a warning.
func startupTxPowerFailure(usb bool, setting string, mode powerMode, err error) powerFailure {
	if usb {
		return powerFatal
	}
	if expectedKernelTxPowerError(err) && (setting == "default" || mode == autoPower) {
		return powerQuiet
	}
	return powerWarn
}

func (mod *WiFiModule) Configure() error {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	if mod.Running() {
		return session.ErrAlreadyStarted(mod.Name())
	}
	return mod.configureLocked()
}

func (mod *WiFiModule) configureLocked() (err error) {
	var ifName string
	var hopPeriod int

	if err, mod.apTTL = mod.IntParam("wifi.ap.ttl"); err != nil {
		return err
	} else if err, mod.staTTL = mod.IntParam("wifi.sta.ttl"); err != nil {
		return err
	}

	if err, mod.region = mod.StringParam("wifi.region"); err != nil {
		return err
	} else if err, mod.source = mod.StringParam("wifi.source.file"); err != nil {
		return err
	} else if err, mod.minRSSI = mod.IntParam("wifi.rssi.min"); err != nil {
		return err
	}

	if err, mod.shakesAggregate = mod.BoolParam("wifi.handshakes.aggregate"); err != nil {
		return err
	} else if err, mod.shakesPPI = mod.BoolParam("wifi.handshakes.ppi"); err != nil {
		return err
	} else if err, mod.shakesFile = mod.StringParam("wifi.handshakes.file"); err != nil {
		return err
	} else if mod.shakesFile != "" {
		if mod.shakesFile, err = fs.Expand(mod.shakesFile); err != nil {
			return err
		}
	}

	if err, ifName = mod.StringParam("wifi.interface"); err != nil {
		return err
	} else if ifName == "" {
		ifName = mod.Session.Interface.Name()
	}

	err, setting := mod.StringParam("wifi.txpower")
	if err != nil {
		return err
	}
	dbm, mode, err := startupTxPower(setting, network.IsUserlandSpec(ifName))
	if err != nil {
		return err
	}

	mod.closeCaptureLocked()
	defer func() {
		if err != nil {
			mod.closeCaptureLocked()
		}
	}()

	if mod.source == "" {
		if mod.radio, err = network.NewRadio(ifName); err != nil {
			return err
		} else if err = mod.radio.Prepare(); err != nil {
			return err
		}

		mod.iface = mod.radio.Endpoint()
		ifName = mod.radio.Name()
	} else if ifName == mod.Session.Interface.Name() {
		mod.iface = mod.Session.Interface
	} else if mod.iface, err = network.FindInterface(ifName); err != nil {
		return fmt.Errorf("could not find interface %s: %v", ifName, err)
	} else if mod.iface == nil {
		return fmt.Errorf("could not find interface %s", ifName)
	}

	if mod.radio != nil {
		mod.Info("using interface %s (%s, %s)", ifName, mod.iface.HwAddress, mod.radio.Caps())
	} else {
		mod.Info("using interface %s (%s)", ifName, mod.iface.HwAddress)
	}

	if mod.source != "" {
		handle, err := pcap.OpenOffline(mod.source)
		if err != nil {
			return fmt.Errorf("error while opening file %s: %w", mod.source, err)
		}
		mod.handle = handle
	} else {
		// NetworkManager fights monitor mode usage with scans and MAC
		// changes: release the interface, best effort
		mod.unmanageNetworkManager(ifName)

		if mod.region != "" {
			if err := mod.radio.SetRegion(mod.region); err != nil {
				return err
			} else {
				mod.Debug("WiFi region set to '%s'", mod.region)
			}
		}

		var powerErr error
		switch mode {
		case autoPower:
			// A newly prepared USB driver starts with factory power, including
			// drivers that have no programmable TX power control.
			if !network.IsUserlandSpec(ifName) {
				powerErr = mod.radio.SetTxPowerAuto()
			}
		case fixedPower:
			powerErr = mod.radio.SetTxPower(dbm)
		}
		if powerErr != nil {
			switch startupTxPowerFailure(network.IsUserlandSpec(ifName), setting, mode, powerErr) {
			case powerFatal:
				return fmt.Errorf("%s: applying startup TX power %s: %w", ifName, setting, powerErr)
			case powerWarn:
				mod.Warning("could not set interface %s txpower to %s: %v", ifName, setting, powerErr)
			default:
				mod.Debug("interface %s txpower left unchanged: %v", ifName, powerErr)
			}
		}

		// the raw bruteforce backend wants snappy frame delivery (short
		// capture read timeout) to beat the AP's EAPOL retransmission
		// timers; let the radio honor it when it can.
		if mod.pcapTimeout > 0 {
			if tunable, ok := mod.radio.(captureTimeoutSetter); ok {
				tunable.SetCaptureTimeout(mod.pcapTimeout)
			}
		}
		if mod.handle, err = mod.radio.Open(); err != nil {
			return fmt.Errorf("error while opening radio %s: %s", ifName, err)
		}
	}

	if err, mod.skipBroken = mod.BoolParam("wifi.skip-broken"); err != nil {
		return err
	} else if err, hopPeriod = mod.IntParam("wifi.hop.period"); err != nil {
		return err
	}

	mod.chanLock.Lock()
	defer mod.chanLock.Unlock()
	mod.hopPeriod = time.Duration(hopPeriod) * time.Millisecond

	if mod.source == "" {
		_, usb := mod.radio.(diagnosticRadio)
		if usb || !mod.customChannels {
			freqs, err := mod.radio.Channels()
			if err != nil {
				return fmt.Errorf("error while getting supported frequencies of %s: %w", ifName, err)
			}
			if mod.customChannels {
				// Channel preferences may have been entered before opening the USB radio.
				resolved := make([]int, 0, len(mod.frequencies))
				for _, f := range mod.frequencies {
					ch := network.Dot11Freq2Chan(f)
					freq := advertisedFrequency(freqs, ch)
					if freq == 0 {
						return fmt.Errorf("%s: channel %d is not supported", ifName, ch)
					}
					resolved = append(resolved, freq)
				}
				freqs = resolved
			}
			mod.setFrequenciesLocked(freqs)
		}

		// we need to start somewhere, this is just to check if
		// this OS supports switching channel programmatically.
		initialChannel := 1
		if len(mod.frequencies) > 0 && !slices.Contains(mod.frequencies, 2412) {
			initialChannel = network.Dot11Freq2Chan(mod.frequencies[0])
		}
		if err = mod.radio.SetChannel(initialChannel); err != nil {
			return fmt.Errorf("error while initializing %s to channel %d: %w", ifName, initialChannel, err)
		}
		mod.State.Store("channel", initialChannel)

		mod.Info("started (min rssi: %d dBm)", mod.minRSSI)
	}

	return nil
}

func (mod *WiFiModule) updateInfo(dot11 *layers.Dot11, packet gopacket.Packet) {
	// avoid parsing info from frames we're sending
	staMac := ops.Ternary(dot11.Flags.FromDS(), dot11.Address1, dot11.Address2).(net.HardwareAddr)
	if !bytes.Equal(staMac, mod.iface.HW) {
		if ok, enc, cipher, auth := packets.Dot11ParseEncryption(packet, dot11); ok {
			// Sometimes we get incomplete info about encryption, which
			// makes stations with encryption enabled switch to OPEN.
			// Prevent this behaviour by not downgrading the encryption.
			bssid := dot11.Address3.String()
			if station, found := mod.Session.WiFi.Get(bssid); found {
				station.SetEncryptionIfOpen(enc, cipher, auth)
			}
		}

		if ok, bssid, info := packets.Dot11ParseWPS(packet, dot11); ok {
			if station, found := mod.Session.WiFi.Get(bssid.String()); found {
				for name, value := range info {
					station.SetWPS(name, value)
				}
			}
		}
	}
}

func (mod *WiFiModule) updateStats(dot11 *layers.Dot11, packet gopacket.Packet) {
	// collect stats from data frames
	if dot11.Type.MainType() == layers.Dot11TypeData {
		bytes := uint64(len(packet.Data()))

		dst := dot11.Address1.String()
		if ap, found := mod.Session.WiFi.Get(dst); found {
			ap.AddTraffic(0, bytes)
		} else if sta, found := mod.Session.WiFi.GetClient(dst); found {
			sta.AddTraffic(0, bytes)
		}

		src := dot11.Address2.String()
		if ap, found := mod.Session.WiFi.Get(src); found {
			ap.AddTraffic(bytes, 0)
		} else if sta, found := mod.Session.WiFi.GetClient(src); found {
			sta.AddTraffic(bytes, 0)
		}
	}
}

const wifiPrompt = "{by}{fb}{env.iface.name} {reset} {bold}» {reset}"

func (mod *WiFiModule) Start() error {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	if mod.Running() {
		return session.ErrAlreadyStarted(mod.Name())
	} else if mod.bruteforce.running.Load() {
		return errors.New("stop wifi.bruteforce first")
	} else if mod.rogue.running.Load() {
		// the phy is pinned to the rogue's channel: recon would fight it
		return errors.New("stop wifi.rogue first")
	} else if err := mod.configureLocked(); err != nil {
		return err
	}

	return mod.startCaptureLocked()
}

func (mod *WiFiModule) startCaptureLocked() error {
	mod.SetPrompt(wifiPrompt)
	ctx, cancel := context.WithCancel(context.Background())
	mod.stopCapture = cancel
	mod.captureCtx = ctx
	if mod.source == "" {
		mod.usbMonitor = newUSBMonitor(ctx, mod.radio, mod.handle)
	}
	liveUSB := mod.usbMonitor != nil
	src := gopacket.NewPacketSource(mod.handle, mod.handle.LinkType())

	mod.reads.Add(1)
	err := mod.SetRunning(true, func() {
		defer mod.reads.Done()
		// start channel hopper if needed
		if mod.channel == 0 && mod.source == "" {
			mod.reads.Go(func() { mod.channelHopper(ctx) })
		}

		// start the pruner
		mod.reads.Go(mod.stationPruner)

		capture := src.PacketsCtx(ctx)
		for {
			var packet gopacket.Packet
			select {
			case <-ctx.Done():
				return
			case p, ok := <-capture:
				if !ok {
					if liveUSB {
						go mod.stopCaptureSession(ctx)
					}
					return
				}
				packet = p
			}

			// Offer every frame to a waiting wifi.radio.read, before the
			// checksum filter: a reader wants the air as it was captured.
			if mod.rawTap.waiting() {
				mod.rawTap.offer(rawFrameFromPacket(packet))
			}

			if mod.iface == mod.Session.Interface || mod.radio != nil {
				mod.Session.Queue.TrackPacket(uint64(len(packet.Data())))
			}

			// perform initial dot11 parsing and layers validation
			if ok, radiotap, dot11 := packets.Dot11Parse(packet); ok {
				// check FCS checksum
				if mod.skipBroken && (radioTapValues(radiotap).Flags.BadFCS() || !dot11.ChecksumValid()) {
					mod.Debug("skipping dot11 packet with invalid checksum.")
					continue
				}

				mod.discoverProbes(radiotap, dot11, packet)
				mod.discoverAccessPoints(radiotap, dot11, packet)
				mod.discoverClients(radiotap, dot11, packet)
				mod.discoverHandshakes(radiotap, dot11, packet)
				mod.discoverDeauths(radiotap, dot11, packet)
				mod.updateInfo(dot11, packet)
				mod.updateStats(dot11, packet)
			}
		}
	})
	if err != nil {
		mod.reads.Done()
		cancel()
		mod.usbMonitor = nil
		mod.closeCaptureLocked()
	}
	return err
}

func (mod *WiFiModule) Stop() error {
	mod.lifecycle.Lock()
	defer mod.lifecycle.Unlock()
	return mod.stopLocked()
}

func (mod *WiFiModule) stopLocked() error {
	mod.SetPrompt(session.DefaultPromptMonitor)
	mod.usbMonitor = nil
	// make sure a running bruteforce and its interface artifacts (IBSS shadow,
	// active monitor, swapped MAC, NetworkManager state) are torn down on any
	// module stop, including the SIGINT/SIGTERM path through session.Close().
	// stopRawBruteforce is a no-op when the raw backend was never set up.
	if mod.rogue.running.Load() {
		mod.rogueCleanup()
	}
	mod.bruteforce.running.Store(false)
	mod.stopRawBruteforce()
	mod.stopSaenguine()
	mod.stopWPS()
	if err := mod.SetRunning(false, nil); err != nil {
		mod.closeCaptureLocked()
		return err
	}
	if mod.stopCapture != nil {
		mod.stopCapture()
	}
	// Keep ownership of this monitor through cleanup, even if draining takes
	// longer than the generic SetRunning callback timeout.
	mod.writes.Wait()
	mod.reads.Wait()
	mod.closeCaptureLocked()
	return nil
}

func (mod *WiFiModule) closeCaptureLocked() {
	mod.captureCtx = nil
	if mod.handle != nil {
		mod.handle.Close()
		mod.handle = nil
	}
	if mod.radio != nil {
		if err := mod.radio.Close(); err != nil {
			mod.Warning("error while closing the radio: %v", err)
		}
		mod.radio = nil
	}
}
