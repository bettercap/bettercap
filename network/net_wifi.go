package network

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/bettercap/bettercap/v2/core"
)

const NO_CHANNEL = -1

var (
	currChannels    = make(map[string]int)
	currChannelLock = sync.Mutex{}
)

func GetInterfaceChannel(iface string) int {
	currChannelLock.Lock()
	defer currChannelLock.Unlock()
	if curr, found := currChannels[iface]; found {
		return curr
	}
	return NO_CHANNEL
}

func SetInterfaceCurrentChannel(iface string, channel int) {
	currChannelLock.Lock()
	defer currChannelLock.Unlock()
	currChannels[iface] = channel
}

var iwDevChannelParser = regexp.MustCompile(`channel ([0-9]+)`)

// getIwChannel returns the channel reported by `iw dev <iface> info`.
func getIwChannel(iface string) int {
	if !core.HasBinary("iw") {
		return NO_CHANNEL
	}
	out, err := core.Exec("iw", []string{"dev", iface, "info"})
	if err != nil {
		return NO_CHANNEL
	}
	if m := iwDevChannelParser.FindStringSubmatch(out); m != nil {
		if ch, err := strconv.Atoi(m[1]); err == nil {
			return ch
		}
	}
	return NO_CHANNEL
}

// phyNameOf returns the name of the phy (e.g. "phy0") the interface belongs
// to, or "" when it can't be determined (non-Linux systems).
func phyNameOf(iface string) string {
	link, err := os.Readlink(filepath.Join("/sys/class/net", iface, "phy80211"))
	if err != nil {
		return ""
	}
	return filepath.Base(link)
}

// InterfacePhy returns the name of the phy (e.g. "phy0") the interface
// belongs to, or "" when it can't be determined.
func InterfacePhy(iface string) string {
	return phyNameOf(iface)
}

// getPhyChannel returns the channel a phy is on by looking at other interfaces
// of the same phy (monitor interfaces don't report a channel, channel owning
// ones like managed/IBSS do). Returns NO_CHANNEL when undetermined or when
// sysfs is unavailable (non-Linux systems).
func getPhyChannel(iface string) int {
	phy := phyNameOf(iface)
	if phy == "" {
		return NO_CHANNEL
	}

	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return NO_CHANNEL
	}
	for _, entry := range entries {
		name := entry.Name()
		if name == iface || phyNameOf(name) != phy {
			continue
		}
		if ch := getIwChannel(name); ch != NO_CHANNEL {
			return ch
		}
	}
	return NO_CHANNEL
}

// SupportsActiveMonitor reports whether the phy supports active monitor mode
// (NL80211_FEATURE_ACTIVE_MONITOR), i.e. its hardware acknowledges incoming
// unicast frames while in monitor mode.
func SupportsActiveMonitor(phy string) bool {
	if phy == "" || !core.HasBinary("iw") {
		return false
	}
	out, err := core.Exec("iw", []string{"phy", phy, "info"})
	return err == nil && strings.Contains(out, "active monitor")
}

// GetInterfaceLiveChannel returns the channel the interface is currently on by
// querying the kernel, unlike GetInterfaceChannel which reports the last
// channel set through SetInterfaceChannel. This matters when another virtual
// interface on the same phy pins it to a channel. Falls back to the cached
// GetInterfaceChannel value when the live channel can't be determined.
func GetInterfaceLiveChannel(iface string) int {
	if ch := getIwChannel(iface); ch != NO_CHANNEL {
		return ch
	}
	if ch := getPhyChannel(iface); ch != NO_CHANNEL {
		return ch
	}
	return GetInterfaceChannel(iface)
}
