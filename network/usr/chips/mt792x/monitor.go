package mt792x

import (
	"bytes"
	"context"
	"fmt"
	"math/bits"
	"slices"
)

type regChange struct{ addr, clear, set uint32 }
type regValue struct{ addr, value uint32 }
type monitorProfile struct {
	log, eeprom, rts, domain, awake, device, bss, enable, disable, filter, noBeacon command
	thermalG, thermalA, macEnable, rxPath, otherBeacon                              command
	powerCommand                                                                    uint32
	powerChannels                                                                   [3][]byte
	powerSKU                                                                        [2][]byte
	wtbl, idxMask, clearCount, stations                                             uint32
	initRegs, bandRegs                                                              []regChange
	rates                                                                           []regValue
	counters                                                                        []uint32
	clearTime                                                                       [2]uint32
}

var channels5 = []int{36, 40, 44, 48, 149, 153, 157, 161, 165, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144}

func (c Capabilities) channels() []int {
	var ret []int
	if c.Band2GHz {
		for i := 1; i <= 14; i++ {
			ret = append(ret, i)
		}
	}
	if c.Band5GHz {
		ret = append(ret, channels5...)
	}
	return ret
}

func (f Family) profile() *monitorProfile {
	if f == MT7925AU {
		return &monitor25
	}
	return &monitor21
}

func (p *monitorProfile) station(r *registers, idx uint32) {
	r.update(p.wtbl, p.idxMask, idx|p.clearCount)
	r.poll(p.wtbl, 1<<31, 0, 500, 0)
}

func (p *monitorProfile) macInit(r *registers) {
	for _, v := range p.initRegs {
		r.update(v.addr, v.clear, v.set)
	}
	for i := range p.stations {
		p.station(r, i)
	}
	for _, v := range p.bandRegs {
		r.update(v.addr, v.clear, v.set)
	}
	for _, v := range p.rates {
		r.write(v.addr, v.value)
	}
}

func (p *monitorProfile) resetCounters(r *registers) {
	for _, addr := range p.counters {
		r.read(addr)
	}
	for _, addr := range p.clearTime {
		r.update(addr, 0, 1<<31)
	}
}

// The world-domain limit tables include every silicon channel, including the
// disabled ones. Only the primary 2.4 and 5 GHz channels have enabled rates.
func (p *monitorProfile) powerLimits(f Family, c Capabilities, send func(command, bool)) {
	bands := [3]bool{c.Band2GHz, c.Band5GHz, c.Band6GHz}
	var highest int
	for i, on := range bands {
		if on {
			highest = i
		}
	}
	batch, header, countAt := 8, 44, 4
	if f == MT7925AU {
		batch, header, countAt = 3, 52, 12
	}
	for band, chans := range p.powerChannels {
		if !bands[band] {
			continue
		}
		for i := 0; i < len(chans); i += batch {
			group := chans[i:min(i+batch, len(chans))]
			payload := make([]byte, header, header+len(group)*(1+len(p.powerSKU[0])))
			if f == MT7925AU {
				payload[4], payload[6] = 1, 52
			}
			payload[countAt], payload[countAt+1] = byte(len(group)), byte(band+1)
			if i+len(group) == len(chans) && (f == MT7925AU || highest == band) {
				payload[countAt+2] = 1
			}
			copy(payload[countAt+4:], "00")
			for _, ch := range group {
				payload = append(payload, ch)
				sku := p.powerSKU[min(band, 1)]
				if band == 2 || (band == 1 && !slices.Contains(channels5, int(ch))) {
					for range len(sku) {
						payload = append(payload, 127)
					}
				} else {
					payload = append(payload, sku...)
				}
			}
			send(command{p.powerCommand, payload}, false)
		}
	}
}

func (m *mcu) snifferChannel(ch int) command {
	// UNI SNIFFER CONFIG: tag, TLV length, band, control/center channel,
	// 20 MHz bandwidth, and drop frames with receive errors.
	band := byte(1)
	if ch > 14 {
		band = 2
	}
	return command{m.f.profile().enable.id, []byte{0, 0, 0, 0, 1, 0, 16, 0, 0, 0, band, 0, byte(ch), 0, byte(ch), 0, 1, 0, 0, 0}}
}

func (m *mcu) tune(ctx context.Context, ch int) error {
	if m.f == MT7925AU {
		if _, err := m.send(ctx, m.f.profile().enable, true, 0); err != nil {
			return err
		}
	}
	_, err := m.send(ctx, m.snifferChannel(ch), true, 0)
	return err
}

// Apply eFuse calibration, the world channel plan and the monitor receive
// filters. The monitor device and BSS templates use a zero interface address.
func (m *mcu) configure(r *registers, c Capabilities, ch int) error {
	p := m.f.profile()
	send := func(cmd command, wait bool) {
		if r.err == nil {
			_, r.err = m.send(r.ctx, cmd, wait, 0)
		}
	}
	send(p.log, m.f == MT7925AU)
	r.update(MT_UDMA_TX_QSEL, MT_FW_DL_EN, 0)
	send(p.eeprom, true)
	p.macInit(r)
	if m.f == MT7921AU {
		send(p.rts, true)
		send(p.domain, false)
		p.powerLimits(m.f, c, send)
		send(p.awake, false)
		send(p.macEnable, true)
		send(p.domain, false)
		rxPath := command{p.rxPath.id, bytes.Clone(p.rxPath.payload)}
		rxPath.payload[3], rxPath.payload[4] = byte(bits.OnesCount8(c.AntennaMask)), c.AntennaMask
		// Select a supported default when the firmware reports a single-band board.
		if !c.Band6GHz {
			rxPath.payload[10] = 0
			if !c.Band2GHz {
				rxPath.payload[0], rxPath.payload[1], rxPath.payload[10] = 36, 36, 1
			}
		}
		send(rxPath, true)
		p.powerLimits(m.f, c, send)
		p.resetCounters(r)
		send(p.device, true)
		send(p.bss, true)
		p.station(r, p.stations-1)
		send(p.enable, true)
		send(p.filter, false)
		send(p.noBeacon, false)
		send(p.otherBeacon, false)
	} else {
		send(p.thermalG, false)
		send(p.thermalA, false)
		send(p.awake, false)
		send(p.domain, true)
		p.powerLimits(m.f, c, send)
		send(p.rts, true)
		p.resetCounters(r)
		p.station(r, p.stations-1)
		send(p.device, true)
		send(p.bss, true)
		send(p.enable, true)
		send(m.snifferChannel(ch), true)
		send(p.filter, true)
		send(p.noBeacon, true)
	}
	if r.err != nil {
		return fmt.Errorf("%s monitor setup: %w", m.f, r.err)
	}
	// Connac3 acknowledged the tune during filter setup.
	if m.f == MT7925AU {
		return nil
	}
	return m.tune(r.ctx, ch)
}
