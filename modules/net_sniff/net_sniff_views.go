package net_sniff

import (
	"fmt"
	"net"

	"github.com/bettercap/bettercap/v2/session"

	"github.com/evilsocket/islazy/tui"
	"github.com/gopacket/gopacket/layers"
)

func vIP(ip net.IP) string {
	return vIPFor(session.I, ip)
}

func vIPFor(sess *session.Session, ip net.IP) string {
	if sess == nil {
		return ip.String()
	}

	if sess.Interface != nil && sess.Interface.IP.Equal(ip) {
		return tui.Dim("local")
	} else if sess.Gateway != nil && sess.Gateway.IP.Equal(ip) {
		return "gateway"
	}

	address := ip.String()
	if sess.Lan != nil {
		if host := sess.Lan.GetByIp(address); host != nil {
			if host.Alias != "" {
				return fmt.Sprintf("%s (%s)", address, host.Alias)
			}
			if host.Hostname != "" {
				return host.Hostname
			}
		}
	}

	return address
}

func vPort(p interface{}) string {
	sp := fmt.Sprintf("%d", p)
	if tcp, ok := p.(layers.TCPPort); ok {
		if name, found := layers.TCPPortNames(tcp); found {
			sp = tui.Yellow(name)
		}
	} else if udp, ok := p.(layers.UDPPort); ok {
		if name, found := layers.UDPPortNames(udp); found {
			sp = tui.Yellow(name)
		}
	}

	return sp
}

var maxUrlSize = 80

func vURL(u string) string {
	ul := len(u)
	if ul > maxUrlSize {
		u = fmt.Sprintf("%s...", u[0:maxUrlSize-3])
	}
	return u
}
