//go:build linux

package wifi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/bettercap/bettercap/v2/core"
	"github.com/bettercap/bettercap/v2/modules/wifi/wpa"
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/packets"

	"github.com/gopacket/gopacket"
	"github.com/gopacket/gopacket/layers"
	"golang.org/x/sys/unix"
)

type saenguineTarget struct {
	name    string
	bssid   net.HardwareAddr
	ssid    string
	channel int
	mode    string
}

type saenguineRx struct {
	at    time.Time
	frame []byte
}

type saenguineBeaconInfo struct {
	at  time.Time
	tsf uint64
}

type saenguineLink struct {
	mod          *WiFiModule
	ctx          context.Context
	cancel       context.CancelFunc
	rx           chan saenguineRx
	readerWg     sync.WaitGroup
	origParam    string
	ifName       string
	bssid        net.HardwareAddr
	shadow       bool
	origHW       net.HardwareAddr
	origHwString string
	txFD         int
	closeOnce    sync.Once

	mu      sync.Mutex
	beacons map[[6]byte]saenguineBeaconInfo
	deauths map[[6]byte]uint64
}

func macKey(mac []byte) [6]byte {
	var k [6]byte
	copy(k[:], mac)
	return k
}

func (mod *WiFiModule) resolveSaenguineTarget(name string) (*saenguineTarget, error) {
	var ap *network.AccessPoint
	if mac, err := net.ParseMAC(name); err == nil {
		if found, ok := mod.Session.WiFi.Get(mac.String()); ok {
			ap = found
		}
	}
	if ap == nil {
		mod.Session.WiFi.EachAccessPoint(func(_ string, candidate *network.AccessPoint) {
			if ap != nil {
				return
			}
			if candidate.ESSID() == name {
				ap = candidate
			}
		})
	}
	if ap == nil {
		return nil, fmt.Errorf("%q is not a known access point, run wifi.recon first", name)
	}
	snapshot := ap.Snapshot()
	channel := snapshot.Channel
	if channel <= 0 && snapshot.Frequency > 0 {
		channel = network.Dot11Freq2Chan(snapshot.Frequency)
	}
	if channel <= 0 {
		return nil, fmt.Errorf("could not determine the channel of %s", name)
	}
	target := &saenguineTarget{
		name:    name,
		bssid:   append(net.HardwareAddr(nil), snapshot.HW...),
		ssid:    snapshot.Hostname,
		channel: channel,
		mode:    "sae",
	}
	if target.ssid == "" || target.ssid == "<hidden>" {
		if _, err := net.ParseMAC(name); err != nil {
			target.ssid = name
		}
	}
	if beacon := ap.Handshake().Beacon(); beacon != nil {
		hasPSK, hasSAE := false, false
		for _, layer := range beacon.Layers() {
			ie, ok := layer.(*layers.Dot11InformationElement)
			if !ok || ie.ID != layers.Dot11InformationElementIDRSNInfo {
				continue
			}
			rsn, err := packets.Dot11InformationElementRSNInfoDecode(ie.Info)
			if err != nil {
				continue
			}
			for i := uint16(0); i < rsn.AuthKey.Count; i++ {
				switch rsn.AuthKey.Suites[i].Type {
				case wpa.AKMPSK:
					hasPSK = true
				case wpa.AKMSAE:
					hasSAE = true
				}
			}
		}
		switch {
		case hasPSK && hasSAE:
			target.mode = "mixed"
		case hasPSK && !hasSAE:
			target.mode = "wpa2"
		case hasSAE:
			target.mode = "sae"
		}
	} else {
		auth := snapshot.Authentication
		enc := snapshot.Encryption
		switch {
		case strings.Contains(auth, "SAE") && strings.Contains(auth, "PSK"):
			target.mode = "mixed"
		case strings.Contains(auth, "SAE") || strings.Contains(enc, "WPA3"):
			target.mode = "sae"
		case strings.Contains(auth, "PSK") || strings.Contains(enc, "WPA2") || strings.Contains(enc, "WPA"):
			target.mode = "wpa2"
		}
	}
	return target, nil
}

func (mod *WiFiModule) openSaenguineLink(parent context.Context, target *saenguineTarget) (*saenguineLink, error) {
	select {
	case <-parent.Done():
		return nil, parent.Err()
	default:
	}
	if mod.bruteforce.running.Load() {
		return nil, errors.New("stop wifi.bruteforce first")
	}
	if mod.Running() {
		return nil, errRecon
	}
	mod.pcapTimeout = 50 * time.Millisecond

	err, origParam := mod.StringParam("wifi.interface")
	if err != nil {
		return nil, err
	}
	ifName := origParam
	if ifName == "" {
		ifName = mod.Session.Interface.Name()
	}
	phy := network.InterfacePhy(ifName)
	if phy != "" && network.SupportsActiveMonitor(phy) {
		mod.Info("creating active monitor interface ...")
		if vif, err := mod.setupActiveMonitor(phy); err != nil {
			mod.Warning("could not create an active monitor interface: %v", err)
		} else {
			mod.Debug("using active monitor interface %s", vif)
			mod.Session.Env.Set("wifi.interface", vif)
			mod.activeMon = true
		}
	} else if phy != "" {
		if err := network.ForceMonitorMode(ifName); err != nil {
			mod.Warning("could not force %s into monitor mode: %v", ifName, err)
		}
	}
	restoreEnv := func() { mod.Session.Env.Set("wifi.interface", origParam) }
	if err := mod.Configure(); err != nil {
		if mod.activeMon {
			mod.teardownActiveMonitor()
			mod.activeMon = false
		}
		restoreEnv()
		return nil, err
	}
	if err := mod.requiresInjection("wifi.saenguine"); err != nil {
		mod.closeCaptureLocked()
		if mod.activeMon {
			mod.teardownActiveMonitor()
			mod.activeMon = false
		}
		restoreEnv()
		return nil, err
	}
	mod.unmanageNetworkManager(mod.iface.Name())
	origHW := append(net.HardwareAddr(nil), mod.iface.HW...)
	origHwString := mod.iface.HwAddress
	shadow := false
	useShadow := true
	if err, v := mod.BoolParam("wifi.saenguine.shadow"); err == nil {
		useShadow = v
	}
	if !mod.activeMon && network.GetInterfaceLiveChannel(mod.iface.Name()) != target.channel {
		if err := network.SetInterfaceChannel(mod.iface.Name(), target.channel); err != nil {
			mod.Warning("could not tune %s to channel %d: %v", mod.iface.Name(), target.channel, err)
		}
	}
	if !mod.activeMon && useShadow {
		if shadowMAC, ok := mod.setupSaenguineShadow(target); ok {
			shadow = true
			mod.iface.HW = append(net.HardwareAddr(nil), shadowMAC...)
			mod.iface.HwAddress = network.NormalizeMac(shadowMAC.String())
		} else {
			mod.Warning("could not create a usable IBSS shadow interface; continuing with unacknowledged monitor injection")
		}
	}
	if !shadow && network.GetInterfaceLiveChannel(mod.iface.Name()) != target.channel {
		if err := network.SetInterfaceChannel(mod.iface.Name(), target.channel); err != nil {
			mod.Warning("could not tune %s to channel %d: %v", mod.iface.Name(), target.channel, err)
		}
	}
	mod.State.Store("channel", target.channel)

	ctx, cancel := context.WithCancel(parent)
	link := &saenguineLink{
		mod:          mod,
		ctx:          ctx,
		cancel:       cancel,
		rx:           make(chan saenguineRx, 4096),
		origParam:    origParam,
		ifName:       mod.iface.Name(),
		bssid:        append(net.HardwareAddr(nil), target.bssid...),
		shadow:       shadow,
		txFD:         -1,
		origHW:       origHW,
		origHwString: origHwString,
		beacons:      make(map[[6]byte]saenguineBeaconInfo),
		deauths:      make(map[[6]byte]uint64),
	}
	txFD, err := openSaenguineTxSocket(mod.iface.Name())
	if err != nil {
		if shadow {
			mod.teardownSaenguineShadow()
		}
		if mod.activeMon {
			mod.teardownActiveMonitor()
			mod.activeMon = false
		}
		mod.closeCaptureLocked()
		restoreEnv()
		return nil, fmt.Errorf("could not open raw injection socket on %s: %w", mod.iface.Name(), err)
	}
	link.txFD = txFD
	mod.saenguineLink = link
	if out, err := core.Exec("ip", []string{"-brief", "link", "show", mod.iface.Name()}); err == nil {
		mod.Debug("saenguine monitor interface state: %s", strings.TrimSpace(out))
	}
	if out, err := core.Exec("iw", []string{"dev", mod.iface.Name(), "info"}); err == nil {
		mod.Debug("saenguine monitor interface:\n%s", strings.TrimSpace(out))
	}
	if out, err := core.Exec("iw", []string{"dev"}); err == nil {
		mod.Debug("saenguine iw dev:\n%s", strings.TrimSpace(out))
	}
	link.startReader()
	if parent.Err() != nil {
		link.close()
		return nil, parent.Err()
	}
	if err := mod.SetRunning(true, nil); err != nil {
		link.close()
		return nil, err
	}
	time.Sleep(300 * time.Millisecond)
	if parent.Err() != nil {
		link.close()
		return nil, parent.Err()
	}
	return link, nil
}

func (l *saenguineLink) startReader() {
	l.readerWg.Add(1)
	go func() {
		defer l.readerWg.Done()
		l.mod.Debug("saenguine reader started linktype=%d", int(l.mod.handle.LinkType()))
		src := gopacket.NewPacketSource(l.mod.handle, l.mod.handle.LinkType())
		src.DecodeOptions.Lazy = true
		src.DecodeOptions.NoCopy = true
		source := src.PacketsCtx(l.ctx)
		logged := 0
		anyLogged := 0
		for {
			select {
			case <-l.ctx.Done():
				return
			case pkt, ok := <-source:
				if !ok {
					return
				}
				if pkt == nil {
					continue
				}
				raw := pkt.Data()
				var frame []byte
				if l.mod.handle.LinkType() == layers.LinkType(127) {
					var err error
					frame, err = wpa.MTKStripRadiotap(raw)
					if err != nil {
						continue
					}
				} else {
					frame = raw
				}
				if len(frame) < 24 {
					continue
				}
				if anyLogged < 10 {
					anyLogged++
					l.mod.Debug("saenguine any rx fc=%02x len=%d a1=%x a2=%x a3=%x", frame[0], len(frame), frame[4:10], frame[10:16], frame[16:22])
				}
				if logged < 40 && (frame[0] == 0xb0 || frame[0] == 0x00 || frame[0] == 0x10) {
					logged++
					l.mod.Debug("saenguine rx fc=%02x len=%d a1=%x a2=%x a3=%x", frame[0], len(frame), frame[4:10], frame[10:16], frame[16:22])
				}
				now := time.Now()
				l.observe(frame, now)
				copied := append([]byte(nil), frame...)
				select {
				case l.rx <- saenguineRx{at: now, frame: copied}:
				case <-l.ctx.Done():
					return
				}
			}
		}
	}()
}

func (l *saenguineLink) observe(frame []byte, now time.Time) {
	if tsf, ok := wpa.ParseBeaconTSF(frame); ok && len(frame) >= 22 {
		l.mu.Lock()
		l.beacons[macKey(frame[16:22])] = saenguineBeaconInfo{at: now, tsf: tsf}
		l.mu.Unlock()
		return
	}
	if frame[0] == 0xc0 || frame[0] == 0xa0 {
		if _, ok := wpa.ParseReasonCode(frame); ok && len(frame) >= 16 && bytes.Equal(frame[10:16], l.bssid) {
			l.mu.Lock()
			l.deauths[macKey(frame[4:10])]++
			l.mu.Unlock()
		}
	}
}

func (l *saenguineLink) close() {
	l.closeOnce.Do(func() {
		if l.cancel != nil {
			l.cancel()
		}
		l.readerWg.Wait()
		if l.shadow {
			l.mod.teardownSaenguineShadow()
			l.shadow = false
			if l.mod.iface != nil {
				l.mod.iface.HW = append(net.HardwareAddr(nil), l.origHW...)
				l.mod.iface.HwAddress = l.origHwString
			}
		}
		if l.mod.activeMon {
			l.mod.teardownActiveMonitor()
			l.mod.activeMon = false
		}
		l.mod.remanageNetworkManager(l.ifName)
		if l.txFD >= 0 {
			_ = unix.Close(l.txFD)
			l.txFD = -1
		}
		if l.mod.handle != nil {
			l.mod.handle.Close()
			l.mod.handle = nil
		}
		if l.mod.radio != nil {
			if err := l.mod.radio.Close(); err != nil {
				l.mod.Warning("error while closing the radio: %v", err)
			}
			l.mod.radio = nil
		}
		l.mod.Session.Env.Set("wifi.interface", l.origParam)
		if l.mod.saenguineLink == l {
			l.mod.saenguineLink = nil
		}
	})
}

func (l *saenguineLink) send(frame []byte) error {
	rt := []byte{0, 0, 13, 0, 0x04, 0x80, 0x02, 0x00, 12, 0x00, 0x00, 0x00, 0x00}
	wrapped := make([]byte, len(rt)+len(frame))
	copy(wrapped, rt)
	copy(wrapped[len(rt):], frame)
	if l.txFD < 0 {
		return errors.New("injection socket is closed")
	}
	if _, err := unix.Write(l.txFD, wrapped); err != nil {
		return fmt.Errorf("could not inject WiFi packet: %w", err)
	}
	l.mod.Session.Queue.TrackSent(uint64(len(wrapped)))
	return nil
}

func (l *saenguineLink) sendMany(frames [][]byte, gap time.Duration) error {
	for i, frame := range frames {
		select {
		case <-l.ctx.Done():
			return l.ctx.Err()
		default:
		}
		if err := l.send(frame); err != nil {
			return err
		}
		if gap > 0 && i+1 < len(frames) {
			time.Sleep(gap)
		}
	}
	return nil
}

func (l *saenguineLink) recv(timeout time.Duration) (saenguineRx, bool) {
	if timeout <= 0 {
		select {
		case <-l.ctx.Done():
			return saenguineRx{}, false
		case f := <-l.rx:
			return f, true
		default:
			return saenguineRx{}, false
		}
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-l.ctx.Done():
		return saenguineRx{}, false
	case f := <-l.rx:
		return f, true
	case <-timer.C:
		return saenguineRx{}, false
	}
}

func (l *saenguineLink) waitFor(timeout time.Duration, pred func(saenguineRx) bool) (saenguineRx, bool) {
	deadline := time.Now().Add(timeout)
	for {
		left := time.Until(deadline)
		if left <= 0 {
			return saenguineRx{}, false
		}
		f, ok := l.recv(left)
		if !ok {
			return saenguineRx{}, false
		}
		if pred(f) {
			return f, true
		}
	}
}

func (l *saenguineLink) drain() {
	for {
		select {
		case <-l.rx:
		default:
			return
		}
	}
}

func (l *saenguineLink) deauthMark(sta []byte) uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.deauths[macKey(sta)]
}

func (l *saenguineLink) estimateTick(now time.Time, bssid []byte, bits int, hz float64, initial uint64, bootToBSS float64) (uint64, bool) {
	l.mu.Lock()
	info, ok := l.beacons[macKey(bssid)]
	if !ok {
		info, ok = l.beacons[macKey(l.bssid)]
	}
	l.mu.Unlock()
	if !ok {
		return 0, false
	}
	seconds := bootToBSS + float64(info.tsf)/1e6 + now.Sub(info.at).Seconds()
	value := float64(initial) + seconds*hz
	if value < 0 {
		return 0, false
	}
	tick := uint64(value)
	if bits == 32 {
		tick &= 0xffffffff
	}
	return tick, true
}

func saenguineHtons(v uint16) uint16 {
	return v<<8 | v>>8
}

func openSaenguineTxSocket(ifName string) (int, error) {
	iface, err := net.InterfaceByName(ifName)
	if err != nil {
		return -1, err
	}
	fd, err := unix.Socket(unix.AF_PACKET, unix.SOCK_RAW, int(saenguineHtons(unix.ETH_P_ALL)))
	if err != nil {
		return -1, err
	}
	sll := &unix.SockaddrLinklayer{
		Protocol: saenguineHtons(unix.ETH_P_ALL),
		Ifindex:  iface.Index,
	}
	if err := unix.Bind(fd, sll); err != nil {
		_ = unix.Close(fd)
		return -1, err
	}
	return fd, nil
}

func (mod *WiFiModule) setupSaenguineShadow(target *saenguineTarget) (net.HardwareAddr, bool) {
	phy := network.InterfacePhy(mod.iface.Name())
	if phy == "" {
		return nil, false
	}
	const shadowName = "bcap-ibss"
	mod.execLog("iw", "dev", shadowName, "del")
	if out, err := core.Exec("iw", []string{"phy", phy, "interface", "add", shadowName, "type", "ibss"}); err != nil {
		mod.Debug("could not create IBSS shadow: %v (out: %s)", err, out)
		return nil, false
	}
	mod.unmanageNetworkManager(shadowName)
	ensureType := func() {
		out, err := core.Exec("iw", []string{"dev", shadowName, "info"})
		if err == nil && strings.Contains(out, "type IBSS") {
			return
		}
		mod.execLog("ip", "link", "set", shadowName, "down")
		mod.execLog("iw", "dev", shadowName, "set", "type", "ibss")
		mod.execLog("ip", "link", "set", shadowName, "up")
	}
	ensureType()
	iface, err := net.InterfaceByName(shadowName)
	if err != nil {
		mod.Debug("could not read IBSS shadow interface: %v", err)
		mod.teardownSaenguineShadow()
		return nil, false
	}
	if len(iface.HardwareAddr) != 6 {
		mod.Debug("IBSS shadow has invalid hardware address")
		mod.teardownSaenguineShadow()
		return nil, false
	}
	shadowMAC := append(net.HardwareAddr(nil), iface.HardwareAddr...)
	if out, err := core.Exec("ip", []string{"link", "set", shadowName, "up"}); err != nil {
		mod.Debug("could not bring IBSS shadow up: %v (out: %s)", err, out)
		mod.teardownSaenguineShadow()
		return nil, false
	}
	joined := false
	freq := network.Dot11Chan2Freq(target.channel)
	for attempt := 0; attempt < 3 && !joined; attempt++ {
		args := []string{"dev", shadowName, "ibss", "join", "shd-net", fmt.Sprintf("%d", freq), target.bssid.String()}
		if out, err := core.Exec("iw", args); err != nil {
			mod.Debug("IBSS shadow join attempt %d failed: %v (out: %s)", attempt+1, err, out)
		}
		for i := 0; i < 40; i++ {
			out, err := core.Exec("iw", []string{"dev", shadowName, "info"})
			if err == nil && strings.Contains(out, "type IBSS") && strings.Contains(out, "ssid shd-net") {
				joined = true
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !joined {
			ensureType()
			time.Sleep(100 * time.Millisecond)
		}
	}
	if !joined {
		mod.Debug("IBSS shadow did not join channel %d", target.channel)
		mod.teardownSaenguineShadow()
		return nil, false
	}
	ready := false
	for i := 0; i < 240; i++ {
		if data, err := os.ReadFile("/sys/class/net/" + shadowName + "/carrier"); err == nil && strings.TrimSpace(string(data)) == "1" {
			ready = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !ready {
		mod.Debug("IBSS shadow %s did not become carrier-up", shadowName)
		mod.teardownSaenguineShadow()
		return nil, false
	}
	mod.Debug("IBSS shadow %s (%s) joined channel %d for BSSID %s", shadowName, shadowMAC, target.channel, target.bssid)
	return shadowMAC, true
}

func (mod *WiFiModule) teardownSaenguineShadow() {
	const shadowName = "bcap-ibss"
	mod.execLog("ip", "link", "set", shadowName, "down")
	mod.execLog("iw", "dev", shadowName, "del")
	mod.remanageNetworkManager(shadowName)
}

func (mod *WiFiModule) stopSaenguine() {
	mod.saenguineMu.Lock()
	cancel := mod.saenguineCancel
	mod.saenguineMu.Unlock()
	if cancel != nil {
		cancel()
	}
}
