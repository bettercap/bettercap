// SPDX-License-Identifier: ISC
// MCU command, response and bring-up protocol from Linux mt7615/mcu.c and
// mt7615/usb_mcu.c.
package mt7663u

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	mcuExtChannelSwitch = 0x08
	mcuExtEfuseBuffer   = 0x21
	mcuExtMacInit       = 0x46
	mcuExtSetRxPath     = 0x4e
	mcuExtTxPowerFeat   = 0x58
	mcuExtRXDCOCCal     = 0x59
	mcuExtTXDPDCal      = 0x60

	mcuPatchSemRelease  = 0
	mcuPatchSemGet      = 1
	mcuPatchISDL        = 1
	mcuPatchNotDLSucc   = 2
	mcuPatchRelSucc     = 3
	mcuPatchAddress     = 0xdc000
	mcuEepromSize       = 1536
	mcuChanBW20         = 0
	mcuChanSwitchNormal = 0
	mcuEepromBufferMode = 1
	mcuFwStatePwrOn     = 1
	mcuFwStateN9Rdy     = 2
	mcuRespPrefixShift  = 24
)

func mcuExtCmd(ext byte) uint32 { return mcuCmdExtCID | uint32(ext)<<8 }

func mcuRespPrefix(data []byte) (seq byte, body []byte, ok bool) {
	if len(data) < 28 {
		return 0, nil, false
	}
	d0 := binary.LittleEndian.Uint32(data)
	if d0>>29 != 7 { // RX_EVENT
		return 0, nil, false
	}
	if (d0>>16)&0xf == 1 { // NORMAL_MCU data frame, not an event
		return 0, nil, false
	}
	total := int(d0 & 0xffff)
	if total < 28 || total > len(data) {
		return 0, nil, false
	}
	return data[21], data[mcuRespPrefixShift:total], true
}

// command sends one MCU message and, when wait is set, waits for the response
// whose sequence matches. It returns the bytes following byte 24 of the
// response, matching mt7615_mcu_parse_response's special 24-byte pull for
// PATCH_SEM_CONTROL and 28-byte pull for all other commands (body[4:]).
func (d *driver) command(ctx context.Context, cmd uint32, payload []byte, wait bool) ([]byte, error) {
	d.mcuMu.Lock()
	defer d.mcuMu.Unlock()
	if d.cmd == nil && cmd != mcuCmdFWScatter {
		return nil, errors.New("mt7663u: command endpoint is closed")
	}
	if d.tx == nil && cmd == mcuCmdFWScatter {
		return nil, errors.New("mt7663u: data endpoint is closed")
	}
	d.mcuSeq = nextMCUSeq(d.mcuSeq)
	seq := d.mcuSeq
	pkt, err := buildMCUCommand(cmd, payload, seq)
	if err != nil {
		return nil, err
	}
	write := d.cmd
	if cmd == mcuCmdFWScatter {
		write = d.tx
	}
	if err := writePacket(ctx, write, pkt); err != nil {
		return nil, err
	}
	if !wait {
		return nil, nil
	}
	if d.cmdRead == nil {
		return nil, errors.New("mt7663u: command response endpoint is closed")
	}
	respCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	buf := make([]byte, 4096)
	for respCtx.Err() == nil {
		n, err := d.cmdRead(respCtx, buf)
		if err != nil {
			if respCtx.Err() != nil {
				break
			}
			return nil, fmt.Errorf("mt7663u: MCU response %#x: %w", cmd, err)
		}
		rseq, body, ok := mcuRespPrefix(buf[:n])
		if !ok || rseq != seq {
			continue
		}
		return body, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("mt7663u: MCU command %#x timed out", cmd)
}

func writePacket(ctx context.Context, write bulkWrite, pkt []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	n, err := write(ctx, pkt)
	if err == nil && n != len(pkt) {
		err = errors.New("mt7663u: short write")
	}
	return err
}

func le32(v uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, v)
	return b
}

func (d *driver) patchSemaphore(ctx context.Context, get bool) (byte, error) {
	op := uint32(mcuPatchSemRelease)
	if get {
		op = mcuPatchSemGet
	}
	body, err := d.command(ctx, mcuBasePatchSem, le32(op), true)
	if err != nil {
		return 0, err
	}
	if len(body) == 0 {
		return 0, errors.New("mt7663u: empty patch semaphore response")
	}
	return body[0], nil
}

func (d *driver) initDownload(ctx context.Context, addr, length, mode uint32) error {
	payload := make([]byte, 12)
	binary.LittleEndian.PutUint32(payload, addr)
	binary.LittleEndian.PutUint32(payload[4:], length)
	binary.LittleEndian.PutUint32(payload[8:], mode)
	_, err := d.command(ctx, mcuBaseTargetReq, payload, true)
	return err
}

func (d *driver) sendFWData(ctx context.Context, data []byte) error {
	for off := 0; off < len(data); off += maxFWChunk {
		end := min(off+maxFWChunk, len(data))
		if _, err := d.command(ctx, mcuCmdFWScatter, data[off:end], false); err != nil {
			return err
		}
	}
	return nil
}

func dlMode(feat byte) uint32 {
	mode := uint32(dlModeNeedRsp)
	if feat&1 != 0 {
		mode |= dlModeEncrypt | dlModeResetSecIV
	}
	mode |= uint32(feat) & 0x6
	return mode
}

func (d *driver) downloadFirmware(ctx context.Context, patch, n9 []byte) error {
	patchBody, err := parsePatch(patch)
	if err != nil {
		return err
	}
	regions, err := parseN9Regions(n9)
	if err != nil {
		return err
	}
	sem, err := d.patchSemaphore(ctx, true)
	if err != nil {
		return fmt.Errorf("mt7663u: patch semaphore: %w", err)
	}
	switch sem {
	case mcuPatchISDL:
		// ROM patch already present.
	case mcuPatchNotDLSucc:
		downloadErr := func() error {
			if err := d.initDownload(ctx, mcuPatchAddress, uint32(len(patchBody)), dlModeNeedRsp); err != nil {
				return err
			}
			if err := d.sendFWData(ctx, patchBody); err != nil {
				return err
			}
			_, err := d.command(ctx, mcuBasePatchFinish, []byte{0, 0, 0, 0}, true)
			return err
		}()
		rel, relErr := d.patchSemaphore(ctx, false)
		if downloadErr != nil {
			return errors.Join(downloadErr, relErr)
		}
		if relErr != nil {
			return relErr
		}
		if rel != mcuPatchRelSucc {
			return fmt.Errorf("mt7663u: patch semaphore release failed (%d)", rel)
		}
	default:
		return fmt.Errorf("mt7663u: patch semaphore get failed (%d)", sem)
	}

	var override uint32
	for _, reg := range regions {
		if err := d.initDownload(ctx, reg.addr, uint32(len(reg.data)), dlMode(reg.feat)); err != nil {
			return err
		}
		if err := d.sendFWData(ctx, reg.data); err != nil {
			return err
		}
		if reg.feat&fwFeatureOverride != 0 {
			override = reg.addr
		}
	}
	option := uint32(fwStartDlyCal)
	if override != 0 {
		option |= fwStartOverride
	}
	start := make([]byte, 8)
	binary.LittleEndian.PutUint32(start, option)
	binary.LittleEndian.PutUint32(start[4:], override)
	if _, err := d.command(ctx, mcuBaseFWStartReq, start, true); err != nil {
		return err
	}
	r := registers{ctx: ctx, usb: d.usb}
	for i := 0; i < 500; i++ {
		v, err := r.read(mt7663ConnOnMisc)
		if err != nil {
			return err
		}
		if v&mt7663FWN9Ready != 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Millisecond):
		}
	}
	return errors.New("mt7663u: N9 firmware ready timeout")
}

func (d *driver) setEeprom(ctx context.Context, eeprom []byte) error {
	payload := make([]byte, 4+len(eeprom))
	payload[0] = mcuEepromBufferMode
	payload[1] = 1 // content format
	binary.LittleEndian.PutUint16(payload[2:], uint16(len(eeprom)))
	copy(payload[4:], eeprom)
	_, err := d.command(ctx, mcuExtCmd(mcuExtEfuseBuffer), payload, true)
	return err
}

func (d *driver) setMacEnable(ctx context.Context, enable bool) error {
	v := byte(0)
	if enable {
		v = 1
	}
	_, err := d.command(ctx, mcuExtCmd(mcuExtMacInit), []byte{v, 0, 0, 0}, true)
	return err
}

func (d *driver) setSkuEnable(ctx context.Context, enable bool) error {
	v := byte(0)
	if enable {
		v = 1
	}
	_, err := d.command(ctx, mcuExtCmd(mcuExtTxPowerFeat), []byte{0, v, 0, 0}, true)
	return err
}

func chanInfoRequest(ch int, eeprom []byte) []byte {
	req := make([]byte, 76)
	txStreams, chainmask := mt7663HWConfig(eeprom)
	req[0] = byte(ch) // control channel
	req[1] = byte(ch) // center channel
	req[2] = mcuChanBW20
	req[3] = txStreams
	req[4] = chainmask
	req[5] = mcuChanSwitchNormal
	req[6] = 0 // band index
	sku := mt7663TxPowerSKU(eeprom, ch)
	copy(req[20:20+53], bytesRepeat(sku, 53))
	return req
}

func bytesRepeat(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

func (d *driver) setChanInfo(ctx context.Context, ext byte, ch int) error {
	_, err := d.command(ctx, mcuExtCmd(ext), chanInfoRequest(ch, d.eeprom), true)
	return err
}

func mt7663FindFreq(freqs []int, freq int) int {
	for i, f := range freqs {
		if f == freq {
			return i
		}
	}
	return -1
}

func mt7663DCOCFreqIndex(freq int) int {
	freqList := []int{
		4980, 5805, 5905, 5190, 5230, 5270, 5310, 5350,
		5390, 5430, 5470, 5510, 5550, 5590, 5630, 5670,
		5710, 5755, 5795, 5835, 5875, 5210, 5290, 5370,
		5450, 5530, 5610, 5690, 5775, 5855,
	}
	freq40 := []int{
		5190, 5230, 5270, 5310, 5350, 5390, 5430, 5470,
		5510, 5550, 5590, 5630, 5670, 5710, 5755, 5795,
		5835, 5875,
	}
	offset2G := len(freqList)
	if freq < 4000 {
		switch {
		case freq < 2427:
			return offset2G
		case freq < 2442:
			return offset2G + 1
		case freq < 2457:
			return offset2G + 2
		default:
			return offset2G + 3
		}
	}
	// 20 MHz monitor channels use the default branch.
	if idx := mt7663FindFreq(freq40, freq+10); idx >= 0 {
		freq = freq40[idx]
	} else if idx := mt7663FindFreq(freq40, freq-10); idx >= 0 {
		freq = freq40[idx]
	} else if idx := mt7663FindFreq(freq40, freq); idx >= 0 {
		freq = freq40[idx]
	} else {
		return -1
	}
	return mt7663FindFreq(freqList, freq)
}

func mt7663DPDFreqIndex(freq int) int {
	freqList := []int{
		4920, 4940, 4960, 4980, 5040, 5060, 5080, 5180,
		5200, 5220, 5240, 5260, 5280, 5300, 5320, 5340,
		5360, 5380, 5400, 5420, 5440, 5460, 5480, 5500,
		5520, 5540, 5560, 5580, 5600, 5620, 5640, 5660,
		5680, 5700, 5720, 5745, 5765, 5785, 5805, 5825,
		5845, 5865, 5885, 5905,
	}
	offset2G := len(freqList)
	if freq < 4000 {
		switch {
		case freq < 2432:
			return offset2G
		case freq < 2457:
			return offset2G + 1
		default:
			return offset2G + 2
		}
	}
	return mt7663FindFreq(freqList, freq)
}

func buildDCOCRequest(eeprom []byte, ch int) []byte {
	return buildDCOCRequestForFreq(eeprom, usr.ChannelFreq(ch))
}

func buildDCOCRequestForFreq(eeprom []byte, center int) []byte {
	const dataSize = 256
	req := make([]byte, 12+dataSize)
	req[0] = 1 // direction
	binary.LittleEndian.PutUint16(req[4:], uint16(center))
	req[6] = mcuChanBW20
	if center > 4000 {
		req[7] = 1
	}
	req[1] = 1 // runtime calibration when no cached entry exists
	if idx := mt7663DCOCFreqIndex(center); idx >= 0 {
		req[1] = 0
		copy(req[12:], mt7663CalData(eeprom, mt7663EEPROMDCOCOff+idx*mt7663EEPROMDCOCSize, dataSize))
	}
	return req
}

func buildDPDRequest(eeprom []byte, ch int) []byte {
	return buildDPDRequestForFreq(eeprom, usr.ChannelFreq(ch))
}

func buildDPDRequestForFreq(eeprom []byte, center int) []byte {
	const dataSize = 216
	req := make([]byte, 12+dataSize)
	req[0] = 1 // direction
	binary.LittleEndian.PutUint16(req[4:], uint16(center))
	req[6] = mcuChanBW20
	if center > 4000 {
		req[7] = 1
	}
	req[1] = 1
	if idx := mt7663DPDFreqIndex(center); idx >= 0 {
		req[1] = 0
		copy(req[12:], mt7663CalData(eeprom, mt7663EEPROMTXDPDOff+idx*mt7663EEPROMTXDPDSize, dataSize))
	}
	return req
}

func (d *driver) applyRXCalibration(ctx context.Context, ch int) error {
	if len(d.eeprom) <= mt7663EECalDataFlash ||
		d.eeprom[mt7663EECalDataFlash]&mt7663EECalFlashRXCal == 0 {
		return nil
	}
	_, err := d.command(ctx, mcuExtCmd(mcuExtRXDCOCCal), buildDCOCRequest(d.eeprom, ch), true)
	return err
}

func (d *driver) applyTXDPD(ctx context.Context, ch int) error {
	if len(d.eeprom) <= mt7663EECalDataFlash ||
		d.eeprom[mt7663EECalDataFlash]&mt7663EECalFlashTXDPD == 0 {
		return nil
	}
	_, err := d.command(ctx, mcuExtCmd(mcuExtTXDPDCal), buildDPDRequest(d.eeprom, ch), true)
	return err
}

func (d *driver) configureMonitor(ctx context.Context, eeprom []byte, ch int) error {
	if err := d.setEeprom(ctx, eeprom); err != nil {
		return err
	}
	if err := d.setMacEnable(ctx, true); err != nil {
		return err
	}
	if err := d.setChanInfo(ctx, mcuExtSetRxPath, ch); err != nil {
		return err
	}
	return d.tuneMCU(ctx, ch)
}

// applyChannelRegs programs the MAC timing/filter and PHY noise-floor
// registers that Linux updates directly after MCU channel switching.
func (d *driver) applyChannelRegs(ctx context.Context, ch int) error {
	r := registers{ctx: ctx, usb: d.usb}
	is5g := ch > 14
	sifs := uint32(10)
	if is5g {
		sifs = 16
	}
	slot := uint32(20)
	if is5g {
		slot = 9
	}
	const (
		tmacBase = 0x820f4000
		aggBase  = 0x820f2000
		rmacBase = 0x820f5000
		phyBase  = 0x82070000
	)
	cck := uint32(231) | 48<<16
	ofdm := uint32(60) | 28<<16
	if err := r.write(tmacBase+0x094, ofdm); err != nil {
		return err
	}
	if err := r.write(tmacBase+0x090, cck); err != nil {
		return err
	}
	icr := uint32(360) | 2<<10 | sifs<<16 | slot<<24
	if err := r.write(tmacBase+0x0a4, icr); err != nil {
		return err
	}
	cfend := uint32(0x49) // OFDM 24M
	if ch <= 14 && slot >= 20 {
		cfend = 0x03 // 11b
	}
	if err := r.update(aggBase+0x070, 0xff0, cfend<<4); err != nil {
		return err
	}
	// Monitor mode accepts all frame classes and control responses.
	if err := r.update(rmacBase, 0xffffffff, 0); err != nil {
		return err
	}
	if err := r.update(rmacBase+0x004, 0xffffffff, 0); err != nil {
		return err
	}
	// Enable noise-floor measurement and reset CCA counters.
	if err := r.update(phyBase+0x2200+12*4, 0, 1<<18|1<<29); err != nil {
		return err
	}
	if err := r.update(phyBase+0x0414, 0, 0x5<<12); err != nil {
		return err
	}
	return nil
}

func (d *driver) stopMonitor(ctx context.Context) error {
	var firstErr error
	if _, err := d.command(ctx, mcuExtCmd(mcuExtMacInit), []byte{0, 0, 0, 0}, true); err != nil {
		firstErr = err
	}
	if _, err := d.command(ctx, mcuExtCmd(mcuExtTxPowerFeat), []byte{0, 0, 0, 0}, true); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func (d *driver) tuneMCU(ctx context.Context, ch int) error {
	if err := d.applyRXCalibration(ctx, ch); err != nil {
		return err
	}
	if err := d.applyTXDPD(ctx, ch); err != nil {
		return err
	}
	if err := d.setChanInfo(ctx, mcuExtChannelSwitch, ch); err != nil {
		return err
	}
	if err := d.applyChannelRegs(ctx, ch); err != nil {
		return err
	}
	return d.setSkuEnable(ctx, true)
}
