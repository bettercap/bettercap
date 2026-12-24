package net_radio

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"

	"github.com/bettercap/bettercap/v2/session"
	"github.com/evilsocket/islazy/tui"
)

// NetRadio exposes raw Ethernet frame and IP packet capture and injection
// primitives on the active network interface.
type NetRadio struct {
	session.SessionModule
	openCapture captureOpener
}

func NewNetRadio(s *session.Session) *NetRadio {
	mod := &NetRadio{
		SessionModule: session.NewSessionModule("net.radio", s),
		openCapture:   networkCapture,
	}

	mod.AddParam(session.NewStringParameter("net.radio.interface",
		"",
		"",
		"Interface to use for raw Ethernet and IP capture and injection (defaults to the session interface)."))

	mod.AddHandler(session.NewModuleHandler("net.radio.show", "",
		"List network interfaces available for raw capture and injection.",
		func(args []string) error {
			return mod.showInterfaces()
		}))

	mod.AddHandler(session.NewModuleHandler("net.radio.info", "",
		"Show the active network interface details as JSON.",
		func(args []string) error {
			info, err := mod.interfaceInfo()
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(info)
		}))

	mod.AddHandler(session.NewModuleHandler("net.radio.read [TIMEOUT] [HEX_FILTER]",
		`(?i)^net\.radio\.read(?:\s+([0-9]+(?:\.[0-9]+)?))?(?:\s+([a-f0-9]+))?$`,
		"Read the next captured Ethernet frame as JSON: the raw frame bytes in hex, metadata and decoded header and payload fields. Optionally wait up to TIMEOUT seconds (default 5) and only for a frame containing the hexadecimal pattern HEX_FILTER.",
		func(args []string) error {
			timeout, err := rawReadTimeout("net.radio.read", args[0])
			if err != nil {
				return err
			}
			filter, err := parseRawFilter("net.radio.read", args[1])
			if err != nil {
				return err
			}
			report, err := mod.readEthernetFrame(timeout, filter)
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(report)
		}))

	mod.AddHandler(session.NewModuleHandler("net.radio.write HEX",
		`(?i)^net\.radio\.write\s+([a-f0-9]+)$`,
		"Write one raw Ethernet frame given as hexadecimal bytes (without an FCS) on the active interface and print a JSON acknowledgement.",
		func(args []string) error {
			report, err := mod.writeEthernetFrame(args[0])
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(report)
		}))

	mod.AddHandler(session.NewModuleHandler("net.radio.ip.read [TIMEOUT] [HEX_FILTER]",
		`(?i)^net\.radio\.ip\.read(?:\s+([0-9]+(?:\.[0-9]+)?))?(?:\s+([a-f0-9]+))?$`,
		"Read the next captured IPv4 or IPv6 packet as JSON: the raw IP packet bytes in hex, metadata and decoded header and transport fields. Optionally wait up to TIMEOUT seconds (default 5) and only for a packet containing the hexadecimal pattern HEX_FILTER.",
		func(args []string) error {
			timeout, err := rawReadTimeout("net.radio.ip.read", args[0])
			if err != nil {
				return err
			}
			filter, err := parseRawFilter("net.radio.ip.read", args[1])
			if err != nil {
				return err
			}
			report, err := mod.readIPPacket(timeout, filter)
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(report)
		}))

	mod.AddHandler(session.NewModuleHandler("net.radio.ip.write HEX [DST_MAC]",
		`(?i)^net\.radio\.ip\.write\s+([a-f0-9]+)(?:\s+([a-f0-9]{2}(?:[:\-][a-f0-9]{2}){5}))?$`,
		"Write one raw IPv4 or IPv6 packet given as hexadecimal bytes, wrapped in an Ethernet frame using the interface source MAC and either the optional DST_MAC, a multicast mapping or the ARP/LAN cache. Prints a JSON acknowledgement.",
		func(args []string) error {
			report, err := mod.writeIPPacket(args[0], args[1])
			if err != nil {
				return err
			}
			return json.NewEncoder(mod.Session.Events.Stdout).Encode(report)
		}))

	return mod
}

func (mod *NetRadio) Start() error {
	return nil
}

func (mod *NetRadio) Stop() error {
	return nil
}

func (mod NetRadio) Name() string {
	return "net.radio"
}

func (mod NetRadio) Description() string {
	return "Raw Ethernet and IP packet capture and injection."
}

func (mod NetRadio) Author() string {
	return "Simone Margaritelli <evilsocket@gmail.com>"
}

func (mod *NetRadio) interfaceName() (string, error) {
	if err, name := mod.StringParam("net.radio.interface"); err != nil {
		return "", err
	} else if name != "" {
		return name, nil
	}
	if mod.Session == nil || mod.Session.Interface == nil {
		return "", fmt.Errorf("no network interface selected")
	}
	name := mod.Session.Interface.Name()
	if name == "" {
		return "", fmt.Errorf("no network interface selected")
	}
	return name, nil
}

func interfaceFlagNames(flags net.Flags) []string {
	names := make([]string, 0, 5)
	if flags&net.FlagUp != 0 {
		names = append(names, "up")
	}
	if flags&net.FlagBroadcast != 0 {
		names = append(names, "broadcast")
	}
	if flags&net.FlagLoopback != 0 {
		names = append(names, "loopback")
	}
	if flags&net.FlagPointToPoint != 0 {
		names = append(names, "point_to_point")
	}
	if flags&net.FlagMulticast != 0 {
		names = append(names, "multicast")
	}
	if flags&net.FlagRunning != 0 {
		names = append(names, "running")
	}
	return names
}

func interfaceAddressStrings(ifc net.Interface) []string {
	addresses := make([]string, 0)
	if list, err := ifc.Addrs(); err == nil {
		for _, address := range list {
			addresses = append(addresses, address.String())
		}
	}
	return addresses
}

func (mod *NetRadio) showInterfaces() error {
	interfaces, err := net.Interfaces()
	if err != nil {
		return fmt.Errorf("listing network interfaces: %w", err)
	}

	rows := make([][]string, 0, len(interfaces))
	for _, ifc := range interfaces {
		rows = append(rows, []string{
			ifc.Name,
			ifc.HardwareAddr.String(),
			strings.Join(interfaceAddressStrings(ifc), ", "),
			fmt.Sprintf("%d", ifc.MTU),
			strings.Join(interfaceFlagNames(ifc.Flags), ","),
		})
	}
	tui.Table(mod.Session.Events.Stdout, []string{"Interface", "MAC", "Addresses", "MTU", "Flags"}, rows)
	return nil
}

func (mod *NetRadio) interfaceInfo() (map[string]any, error) {
	name, err := mod.interfaceName()
	if err != nil {
		return nil, err
	}
	ifc, err := net.InterfaceByName(name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return map[string]any{
		"interface":      ifc.Name,
		"index":          ifc.Index,
		"mac":            ifc.HardwareAddr.String(),
		"mtu":            ifc.MTU,
		"addresses":      interfaceAddressStrings(*ifc),
		"flags":          interfaceFlagNames(ifc.Flags),
		"up":             ifc.Flags&net.FlagUp != 0,
		"broadcast":      ifc.Flags&net.FlagBroadcast != 0,
		"loopback":       ifc.Flags&net.FlagLoopback != 0,
		"multicast":      ifc.Flags&net.FlagMulticast != 0,
		"point_to_point": ifc.Flags&net.FlagPointToPoint != 0,
	}, nil
}
