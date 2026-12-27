//go:build freebsd || openbsd || netbsd

package routing

import (
	"strings"

	"github.com/bettercap/bettercap/v2/core"
)

func update() ([]Route, error) {
	output, err := core.Exec("netstat", []string{"-rn"})
	if err != nil {
		table = nil
		return nil, err
	}
	table = parseBSDRoutes(output)
	return table, nil
}

func parseBSDRoutes(output string) []Route {
	var routes []Route
	var family RouteType
	device := -1
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) == 1 && strings.HasSuffix(fields[0], ":") {
			device = -1
			switch fields[0] {
			case "Internet:":
				family = IPv4
			case "Internet6:":
				family = IPv6
			default:
				family = ""
			}
			continue
		}
		if fields[0] == "Destination" {
			// FreeBSD has an optional Expire after Netif, OpenBSD puts
			// Iface after additional metric columns, NetBSD spells it Interface.
			device = -1
			for i, field := range fields {
				if field == "Netif" || field == "Iface" || field == "Interface" {
					device = i
					break
				}
			}
			continue
		}
		if family == "" || device < 3 || len(fields) <= device {
			continue
		}
		dest, gateway, flags := fields[0], fields[1], fields[2]
		isDefault := dest == "default" || dest == "0.0.0.0/0" || dest == "::/0"
		routes = append(routes, Route{
			Type:        family,
			Device:      fields[device],
			Destination: dest,
			Gateway:     gateway,
			Flags:       flags,
			Default:     isDefault && strings.Contains(flags, "G") && !strings.ContainsAny(flags, "RB"),
		})
	}
	return routes
}
