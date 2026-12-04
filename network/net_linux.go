package network

import (
	"bufio"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"

	"github.com/bettercap/bettercap/v2/core"
)

// see Windows version to understand why ....
func getInterfaceName(iface net.Interface) string {
	return iface.Name
}

// See https://github.com/bettercap/bettercap/issues/819
func ForceMonitorMode(iface string) error {
	_, _ = core.Exec("ip", []string{"link", "set", iface, "down"})

	out, err := core.Exec("iw", []string{"dev", iface, "set", "type", "monitor"})
	if err != nil {
		return fmt.Errorf("iw: out=%s err=%s", out, err)
	} else if out != "" {
		return fmt.Errorf("Unexpected output while setting interface %s into monitor mode: %s", iface, out)
	}

	_, _ = core.Exec("ip", []string{"link", "set", iface, "up"})

	return nil
}

func SetInterfaceChannel(iface string, channel int) error {
	// the interface is already on this channel; the live check also covers
	// the case of another virtual interface on the same phy pinning it
	// there (e.g. a monitor vif sibling owning the channel context), where
	// a redundant set would fail with EBUSY on some drivers (brcmfmac)
	if GetInterfaceChannel(iface) == channel || GetInterfaceLiveChannel(iface) == channel {
		return nil
	}

	// Direct nl80211 first -- same effect as the iw/iwconfig fallback
	// below, no process fork per hop (see net_netlink_linux.go). Falls
	// through to the process-based path on any failure, so an
	// unsupported kernel/driver combo behaves exactly as it did before
	// this existed, just with one extra (fast, already-failing) netlink
	// attempt ahead of it.
	if err := setInterfaceChannelNetlink(iface, Dot11Chan2Freq(channel)); err == nil {
		SetInterfaceCurrentChannel(iface, channel)
		return nil
	}

	if core.HasBinary("iw") {
		// out, err := core.Exec("iw", []string{"dev", iface, "set", "channel", fmt.Sprintf("%d", channel)})
		out, err := core.Exec("iw", []string{"dev", iface, "set", "freq", fmt.Sprintf("%d", Dot11Chan2Freq(channel))})

		if err != nil {
			return fmt.Errorf("iw: out=%s err=%s", out, err)
		} else if out != "" {
			return fmt.Errorf("Unexpected output while setting interface %s to channel %d: %s", iface, channel, out)
		}
	} else if core.HasBinary("iwconfig") {
		out, err := core.Exec("iwconfig", []string{iface, "channel", fmt.Sprintf("%d", channel)})
		if err != nil {
			return fmt.Errorf("iwconfig: out=%s err=%s", out, err)
		} else if out != "" {
			return fmt.Errorf("Unexpected output while setting interface %s to channel %d: %s", iface, channel, out)
		}
	} else {
		return fmt.Errorf("no iw or iwconfig binaries found in $PATH")
	}

	SetInterfaceCurrentChannel(iface, channel)
	return nil
}

var iwlistFreqParser = regexp.MustCompile(`^\s+Channel.([0-9]+)\s+:\s+([0-9\.]+)\s+GHz.*$`)

func iwlistSupportedFrequencies(iface string) ([]int, error) {
	out, err := core.Exec("iwlist", []string{iface, "freq"})
	if err != nil {
		return nil, err
	}

	freqs := make([]int, 0)
	if out != "" {
		scanner := bufio.NewScanner(strings.NewReader(out))
		for scanner.Scan() {
			line := scanner.Text()
			matches := iwlistFreqParser.FindStringSubmatch(line)
			if len(matches) == 3 {
				if freq, err := strconv.ParseFloat(matches[2], 64); err == nil {
					freqs = append(freqs, int(freq*1000))
				}
			}
		}
	}

	return freqs, nil
}

var iwPhyParser = regexp.MustCompile(`^\s*wiphy\s+(\d+)$`)

// Updated parser to handle decimals (e.g., 2412.0 MHz) and require 'dBm' to ignore '(disabled)' frequencies
var iwFreqParser = regexp.MustCompile(`^\s*\*\s*(\d+)(?:\.\d+)?\s+MHz.*dBm.*$`)

func iwSupportedFrequencies(iface string) ([]int, error) {
	// first determine phy index
	out, err := core.Exec("iw", []string{iface, "info"})
	if err != nil {
		return nil, fmt.Errorf("error getting %s phy index: %v", iface, err)
	}

	phy := int64(-1)
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		matches := iwPhyParser.FindStringSubmatch(line)
		if len(matches) == 2 {
			if phy, err = strconv.ParseInt(matches[1], 10, 32); err != nil {
				return nil, fmt.Errorf("error parsing %s phy index: %v (line: %s)", iface, err, line)
			}
		}
	}

	if phy == -1 {
		return nil, fmt.Errorf("could not find %s phy index", iface)
	}

	// then get phyN info which contains the full hardware capabilities
	phyName := fmt.Sprintf("phy%d", phy)
	out, err = core.Exec("iw", []string{phyName, "info"})
	if err != nil {
		return nil, fmt.Errorf("error getting %s (%s) info: %v", phyName, iface, err)
	}

	freqs := []int{}
	scanner = bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		matches := iwFreqParser.FindStringSubmatch(line)
		if len(matches) == 2 {
			if freq, err := strconv.ParseInt(matches[1], 10, 64); err != nil {
				return nil, fmt.Errorf("error parsing %s freq: %v (line: %s)", iface, err, line)
			} else {
				freqs = append(freqs, int(freq))
			}
		}
	}

	return freqs, nil
}

func GetSupportedFrequencies(iface string) ([]int, error) {
	var errs []string

	// Prioritize modern 'iw' (nl80211) over legacy 'iwlist' (WEXT).
	// See discussion: modern kernels/drivers often provide incomplete info via WEXT.
	if core.HasBinary("iw") {
		freqs, err := iwSupportedFrequencies(iface)
		if err == nil && len(freqs) > 0 {
			return freqs, nil
		}
		if err != nil {
			errs = append(errs, fmt.Sprintf("iw error: %v", err))
		} else {
			errs = append(errs, "iw returned 0 frequencies")
		}
	}

	// Fallback to iwlist (issue #1243 workaround for specific older/patched environments)
	if core.HasBinary("iwlist") {
		freqs, err := iwlistSupportedFrequencies(iface)
		if err == nil && len(freqs) > 0 {
			return freqs, nil
		}
		if err != nil {
			errs = append(errs, fmt.Sprintf("iwlist error: %v", err))
		} else {
			errs = append(errs, "iwlist returned 0 frequencies")
		}
	}

	if len(errs) > 0 {
		return nil, fmt.Errorf("could not get supported frequencies: %s", strings.Join(errs, " | "))
	}

	return nil, fmt.Errorf("neither iw nor iwlist binaries found in $PATH")
}
