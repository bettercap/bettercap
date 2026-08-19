package wifi

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/modules/utils"
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"
	"github.com/bettercap/bettercap/v2/session"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"github.com/gopacket/gopacket/pcap"

	"github.com/evilsocket/islazy/fs"
	"github.com/evilsocket/islazy/ops"
	"github.com/evilsocket/islazy/str"
)

type WiFiModule struct {
	session.SessionModule

	iface               *network.Endpoint
	bruteforce          *bruteforceConfig
	handle              *pcap.Handle
	source              string
	region              string
	txPower             int
	minRSSI             int
	apTTL               int
	staTTL              int
	channel             int
	hopPeriod           time.Duration
	hopChanges          chan bool
	frequencies         []int
	ap                  *network.AccessPoint
	stickChan           int
	shakesFile          string
	shakesAggregate     bool
	skipBroken          bool
	pktSourceChan       chan gopacket.Packet
	pktSourceChanClosed bool
	deauthSkip          []net.HardwareAddr
	deauthSilent        bool
	deauthOpen          bool
	deauthAcquired      bool
	assocSkip           []net.HardwareAddr
	assocSilent         bool
	assocOpen           bool
	assocAcquired       bool
	csaSilent           bool
	fakeAuthSilent      bool
	filterProbeSTA      *regexp.Regexp
	filterProbeAP       *regexp.Regexp
	apRunning           bool
	showManuf           bool
	apConfig            packets.Dot11ApConfig
	probeMac            net.HardwareAddr
	rawRx               chan gopacket.Packet
	rawTransport        *rawTransport
	rxDrops             int
	pcapTimeout         time.Duration
	ibssShadow          bool
	ibssShadowChannel   int
	ibssShadowOrigMAC   net.HardwareAddr
	ibssShadowCellMAC   net.HardwareAddr
	apShadow            bool
	shadowSSID          string
	activeMon           bool
	noM1Streak          int
	hopErrors           int
	rogue               *rogueState
	rogueSubnet         string
	writes              *sync.WaitGroup
	reads               *sync.WaitGroup
	chanLock            *sync.Mutex
	selector            *utils.ViewSelector
}

func NewWiFiModule(s *session.Session) *WiFiModule {
	mod := &WiFiModule{
		SessionModule:   session.NewSessionModule("wifi", s),
		iface:           s.Interface,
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
		apRunning:       false,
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
		"If filled, will use this interface name instead of the one provided by the -iface argument or detected automatically."))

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

	mod.AddHandler(session.NewModuleHandler("wifi.clear", "",
		"Clear all access points collected by the WiFi discovery module.",
		func(args []string) error {
			mod.Session.WiFi.Clear()
			return nil
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.recon MAC", "wifi.recon ((?:[0-9A-Fa-f]{2}[:-]){5}(?:[0-9A-Fa-f]{2}))",
		"Set 802.11 base station address to filter for.",
		func(args []string) error {
			bssid, err := net.ParseMAC(args[0])
			if err != nil {
				return err
			} else if ap, found := mod.Session.WiFi.Get(bssid.String()); found {
				mod.ap = ap
				mod.stickChan = ap.Snapshot().Channel
				return nil
			}
			return fmt.Errorf("could not find station with BSSID %s", args[0])
		}))

	mod.AddHandler(session.NewModuleHandler("wifi.recon clear", "",
		"Remove the 802.11 base station filter.",
		func(args []string) (err error) {
			mod.ap = nil
			mod.stickChan = 0
			// same nil-check wifi.recon.channel clear already has just above --
			// this handler can run before the module's own iface is set (e.g.
			// pwnagotchi calling it at the very start of a recon cycle, right
			// after (re)connecting, before wifi.recon on has actually started
			// the module) and mod.iface.Name() on a nil iface is a crash, not
			// a graceful error, without this check
			if mod.iface == nil {
				return fmt.Errorf("wifi.interface not set or not found")
			}
			freqs, err := network.GetSupportedFrequencies(mod.iface.Name())
			mod.setFrequencies(freqs)
			// hopChanges is a "recompute now instead of waiting for your next
			// per-channel timeout" nudge to channelHopper(). A plain blocking
			// send here deadlocks forever (taking the whole session's
			// command-execution lock down with it, since this handler runs
			// under Session.Run()'s mutex) whenever the hopper goroutine
			// isn't in its select case at this exact instant -- confirmed
			// live: reliably within 1-2 epochs of a caller (e.g. pwnagotchi)
			// that calls wifi.recon clear on every single cycle. The
			// non-blocking send keeps that safe; the buffer of 1 (rather
			// than unbuffered) means a nudge that arrives while the hopper
			// is transiently busy elsewhere still gets queued and picked up
			// as soon as it re-enters the select, instead of being silently
			// dropped and relying solely on the hopper's own
			// time.After(delay) fallback to notice the change up to one hop
			// period later.
			select {
			case mod.hopChanges <- true:
			default:
			}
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

	mod.AddParam(session.NewIntParameter("wifi.txpower",
		"30",
		"Set WiFi transmission power to this value before activating the interface."))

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
			freqs := []int{}

			if args[0] != "clear" {
				mod.Debug("setting hopping channels to %s", args[0])
				for _, s := range str.Comma(args[0]) {
					if ch, err := strconv.Atoi(s); err != nil {
						return err
					} else {
						if f := network.Dot11Chan2Freq(ch); f == 0 {
							return fmt.Errorf("%d is not a valid wifi channel", ch)
						} else {
							freqs = append(freqs, f)
						}
					}
				}
			}

			if len(freqs) == 0 {
				mod.Debug("resetting hopping channels")
				if mod.iface == nil {
					return fmt.Errorf("wifi.interface not set or not found")
				} else if freqs, err = network.GetSupportedFrequencies(mod.iface.Name()); err != nil {
					return err
				}
			}

			mod.setFrequencies(freqs)

			// mod.Running() guards the "recon never started" case, but not
			// the hopper goroutine being transiently busy elsewhere (e.g.
			// mid channel-change) while genuinely running -- same deadlock
			// risk as wifi.recon clear above, same fix: non-blocking send
			// into a buffer-of-1 channel (see that comment for the full
			// writeup).
			if mod.Running() {
				select {
				case mod.hopChanges <- true:
				default:
				}
			}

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

	return mod
}

func (mod WiFiModule) Name() string {
	return "wifi"
}

func (mod WiFiModule) Description() string {
	return "A module to monitor and perform wireless attacks on 802.11."
}

func (mod WiFiModule) Author() string {
	return "Simone Margaritelli <evilsocket@gmail.com> && Gianluca Braga <matrix86@gmail.com>"
}

const (
	// Ugly, but gopacket folks are not exporting pcap errors, so ...
	// ref. https://github.com/google/gopacket/blob/96986c90e3e5c7e01deed713ff8058e357c0c047/pcap/pcap.go#L281
	ErrIfaceNotUp = "Interface Not Up"
)

func (mod *WiFiModule) setFrequencies(freqs []int) {
	mod.Debug("new frequencies: %v", freqs)

	valid_freqs := []int{}
	channels := []int{}
	for _, freq := range freqs {
		// Some devices support frequencies that don't correspond to valid WiFi channels.
		// While interesting, they are unlikely to be useful to us.
		channel := network.Dot11Freq2Chan(freq)
		if channel == 0 || freq != network.Dot11Chan2Freq(channel) {
			continue
		}

		if !slices.Contains(channels, channel) {
			valid_freqs = append(valid_freqs, freq)
			channels = append(channels, channel)
		}
	}

	if len(valid_freqs) < len(freqs) {
		mod.Debug("valid frequencies: %v", valid_freqs)
	}
	mod.frequencies = valid_freqs

	sort.Ints(channels)

	mod.State.Store("channels", channels)

	mod.Info("channels: %v", channels)
}

func (mod *WiFiModule) Configure() error {
	var ifName string
	var hopPeriod int
	var err error

	if err, mod.apTTL = mod.IntParam("wifi.ap.ttl"); err != nil {
		return err
	} else if err, mod.staTTL = mod.IntParam("wifi.sta.ttl"); err != nil {
		return err
	}

	if err, mod.region = mod.StringParam("wifi.region"); err != nil {
		return err
	} else if err, mod.txPower = mod.IntParam("wifi.txpower"); err != nil {
		return err
	} else if err, mod.source = mod.StringParam("wifi.source.file"); err != nil {
		return err
	} else if err, mod.minRSSI = mod.IntParam("wifi.rssi.min"); err != nil {
		return err
	}

	if err, mod.shakesAggregate = mod.BoolParam("wifi.handshakes.aggregate"); err != nil {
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
		mod.iface = mod.Session.Interface
		ifName = mod.iface.Name()
	} else if mod.iface, err = network.FindInterface(ifName); err != nil {
		return fmt.Errorf("could not find interface %s: %v", ifName, err)
	} else if mod.iface == nil {
		return fmt.Errorf("could not find interface %s", ifName)
	}

	mod.Info("using interface %s (%s)", ifName, mod.iface.HwAddress)

	if mod.source != "" {
		if mod.handle, err = pcap.OpenOffline(mod.source); err != nil {
			return fmt.Errorf("error while opening file %s: %s", mod.source, err)
		}
	} else {
		// NetworkManager fights monitor mode usage with scans and MAC
		// changes: release the interface, best effort
		mod.unmanageNetworkManager(ifName)

		if mod.region != "" {
			if err := network.SetWiFiRegion(mod.region); err != nil {
				return err
			} else {
				mod.Debug("WiFi region set to '%s'", mod.region)
			}
		}

		if mod.txPower > 0 {
			if err := network.SetInterfaceTxPower(ifName, mod.txPower); err != nil {
				mod.Warning("could not set interface %s txpower to %d, 'Set Tx Power' requests not supported: %v", ifName, mod.txPower, err)
			} else {
				mod.Debug("interface %s txpower set to %d", ifName, mod.txPower)
			}
		}

		/*
		 * We don't want to pcap.BlockForever otherwise pcap_close(handle)
		 * could hang waiting for a timeout to expire ...
		 */
		opts := network.CAPTURE_DEFAULTS
		opts.Timeout = 500 * time.Millisecond
		if mod.pcapTimeout > 0 {
			// the raw bruteforce backend needs snappy frame delivery to
			// beat the AP's EAPOL retransmission timers
			opts.Timeout = mod.pcapTimeout
		}
		opts.Monitor = true

		for retry := 0; ; retry++ {
			if mod.handle, err = network.CaptureWithOptions(ifName, opts); err == nil {
				// we're done
				break
			} else if retry == 0 && err.Error() == ErrIfaceNotUp {
				// try to bring interface up and try again
				mod.Info("interface %s is down, bringing it up ...", ifName)
				if err := network.ActivateInterface(ifName); err != nil {
					return err
				}
				continue
			} else if !opts.Monitor {
				// second fatal error, just bail
				return fmt.Errorf("error while activating handle: %s", err)
			} else {
				// first fatal error, forcing monitor mode
				// https://github.com/bettercap/bettercap/issues/819
				opts.Monitor = false
				if err := network.ForceMonitorMode(ifName); err != nil {
					return err
				}
			}
		}
	}

	if err, mod.skipBroken = mod.BoolParam("wifi.skip-broken"); err != nil {
		return err
	} else if err, hopPeriod = mod.IntParam("wifi.hop.period"); err != nil {
		return err
	}

	mod.hopPeriod = time.Duration(hopPeriod) * time.Millisecond

	if mod.source == "" {
		if len(mod.frequencies) == 0 {
			if freqs, err := network.GetSupportedFrequencies(ifName); err != nil {
				return fmt.Errorf("error while getting supported frequencies of %s: %s", ifName, err)
			} else {
				mod.setFrequencies(freqs)
			}

			mod.Debug("wifi supported frequencies: %v", mod.frequencies)
		}

		// we need to start somewhere, this is just to check if
		// this OS supports switching channel programmatically.
		// If the interface already is on a channel (e.g. pinned there by
		// another virtual interface on the same phy), start from it.
		if live := network.GetInterfaceLiveChannel(ifName); live > 0 {
			mod.State.Store("channel", live)
		} else {
			if err = network.SetInterfaceChannel(ifName, 1); err != nil {
				// a managed interface that is up holds the channel context
				// and refuses changes (EBUSY): bring it down and retry
				mod.Debug("could not set %s to channel 1 (%v), deactivating it and retrying", ifName, err)
				if derr := network.DeactivateInterface(ifName); derr == nil {
					err = network.SetInterfaceChannel(ifName, 1)
				}
				if err != nil {
					// last resort: force monitor mode and retry
					mod.Debug("still failing (%v), forcing monitor mode on %s", err, ifName)
					if ferr := network.ForceMonitorMode(ifName); ferr == nil {
						err = network.SetInterfaceChannel(ifName, 1)
					}
				}
			}
			if err != nil {
				return fmt.Errorf("error while initializing %s to channel 1: %s", ifName, err)
			}
			mod.State.Store("channel", 1)
		}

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
	if mod.bruteforce.running.Load() {
		return errors.New("stop wifi.bruteforce first")
	} else if mod.rogue.running.Load() {
		// the phy is pinned to the rogue's channel: recon would fight it
		return errors.New("stop wifi.rogue first")
	} else if err := mod.Configure(); err != nil {
		return err
	}

	mod.SetPrompt(wifiPrompt)

	mod.SetRunning(true, func() {
		// start channel hopper if needed
		if mod.channel == 0 && mod.source == "" {
			go mod.channelHopper()
		}

		// start the pruner
		go mod.stationPruner()

		mod.reads.Add(1)
		defer mod.reads.Done()

		src := gopacket.NewPacketSource(mod.handle, mod.handle.LinkType())
		mod.pktSourceChan = src.Packets()
		for packet := range mod.pktSourceChan {
			if !mod.Running() {
				break
			} else if packet == nil {
				continue
			}

			if mod.iface == mod.Session.Interface {
				mod.Session.Queue.TrackPacket(uint64(len(packet.Data())))
			}

			// perform initial dot11 parsing and layers validation
			if ok, radiotap, dot11 := packets.Dot11Parse(packet); ok {
				// check FCS checksum
				if mod.skipBroken && !dot11.ChecksumValid() {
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

		mod.pktSourceChanClosed = true
	})

	return nil
}

func (mod *WiFiModule) forcedStop() error {
	mod.SetPrompt(session.DefaultPromptMonitor)

	return mod.SetRunning(false, func() {
		// signal the main for loop we want to exit
		if !mod.pktSourceChanClosed {
			mod.pktSourceChan <- nil
		}
		// close the pcap handle to make the main for exit
		mod.handle.Close()
	})
}

func (mod *WiFiModule) Stop() error {
	mod.SetPrompt(session.DefaultPromptMonitor)

	// make sure sub-commands don't leak their virtual interfaces
	if mod.bruteforce.running.Load() {
		mod.stopBruteforce()
	}
	if mod.rogue.running.Load() {
		mod.stopRogue()
	}

	return mod.SetRunning(false, func() {
		// wait any pending write operation
		mod.writes.Wait()
		// signal the main for loop we want to exit
		if !mod.pktSourceChanClosed {
			mod.pktSourceChan <- nil
		}
		mod.reads.Wait()
		// close the pcap handle to make the main for exit
		mod.handle.Close()
	})
}
