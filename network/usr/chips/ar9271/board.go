package ar9271

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"net"
	"slices"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// Board contains the identity reported by the target and its factory EEPROM.
type Board struct {
	MAC                          net.HardwareAddr
	Revision                     byte
	FirmwareMajor, FirmwareMinor uint16
	EEPROMVersion                uint16
	RXMask, TXMask, GainType     byte
	eeprom                       [2 * size_eeprom_4k]byte
}

// Inspect reads the board identity over HTC/WMI. After a download the target
// requires the one-shot service handshake and power-on reset. An established
// firmware session can be inspected again using only WMI reads.
func Inspect(ctx context.Context, u *usr.USB, afterDownload bool) (*Board, error) {
	a, err := Attach(ctx, u, afterDownload)
	if err != nil {
		return nil, err
	}
	return a.Board, nil
}

func (c *control) inspect(ctx context.Context, afterDownload bool) (*Board, error) {
	if afterDownload {
		if err := c.handshake(ctx); err != nil {
			return nil, err
		}
	} else {
		// WMI control is the first service allocated by an ath9k_htc host.
		c.endpoint = 1
	}
	return c.identify(ctx, afterDownload)
}

func (c *control) identify(ctx context.Context, afterDownload bool) (*Board, error) {
	var srev uint32
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		srev, err = c.reg(ctx, ar_srev)
		// Reopening a warm adapter can initially leave the interrupt pipe's data toggles out of sync.
		if afterDownload || !errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("AR9271 silicon revision: %w", err)
	}
	if srev&ar_srev_id != ar_srev_id || (srev&ar_srev_version2)>>ar_srev_type2_s != ar_srev_version_9271 {
		return nil, fmt.Errorf("unexpected AR9271 silicon revision %#08x", srev)
	}
	rsp, err := c.command(ctx, wmi_get_fw_version_cmdid, nil)
	if err != nil {
		return nil, err
	}
	if len(rsp) != 4 {
		return nil, fmt.Errorf("invalid AR9271 firmware version reply %x", rsp)
	}
	b := &Board{Revision: byte((srev & ar_srev_revision2) >> ar_srev_revision2_s), FirmwareMajor: be.Uint16(rsp), FirmwareMinor: be.Uint16(rsp[2:])}
	if b.FirmwareMajor != fw_version_major_req || b.FirmwareMinor < fw_version_minor_req {
		return nil, fmt.Errorf("unsupported AR9271 firmware %d.%d", b.FirmwareMajor, b.FirmwareMinor)
	}
	if afterDownload {
		if err := c.powerOn(ctx); err != nil {
			return nil, fmt.Errorf("AR9271 power on: %w", err)
		}
	}
	if err := c.readEEPROM(ctx, b); err != nil {
		return nil, fmt.Errorf("AR9271 EEPROM: %w", err)
	}
	return b, nil
}

func (c *control) waitReg(ctx context.Context, addr, mask, want uint32) (uint32, error) {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	for {
		value, err := c.reg(ctx, addr)
		if err != nil {
			return 0, fmt.Errorf("waiting for %#x at %#x: %w", want, addr, err)
		}
		if value&mask == want {
			return value, nil
		}
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("register %#x still %#x: %w", addr, value, ctx.Err())
		case <-time.After(100 * time.Microsecond):
		}
	}
}

func (c *control) powerOn(ctx context.Context) error {
	wake := setting{ar_rtc_force_wake, ar_rtc_force_wake_en | ar_rtc_force_wake_on_int}
	if err := c.set(ctx, wake, setting{ar_rc, ar_rc_ahb}, setting{ar_rtc_reset, 0}); err != nil {
		return err
	}
	time.Sleep(2 * time.Microsecond)
	if err := c.set(ctx, setting{ar_rc, 0}, setting{ar_rtc_reset, ar_rtc_reset_en}); err != nil {
		return err
	}
	if _, err := c.waitReg(ctx, ar_rtc_status, ar_rtc_status_m, ar_rtc_status_on); err != nil {
		return err
	}
	if err := c.macReset(ctx, ar_rtc_rc_mac_warm); err != nil {
		return err
	}
	sta, err := c.reg(ctx, ar_sta_id1)
	if err != nil {
		return err
	}
	return c.set(ctx, setting{ar_sta_id1, sta &^ ar_sta_id1_pwr_sav})
}

func (c *control) macReset(ctx context.Context, kind uint32) error {
	wake := setting{ar_rtc_force_wake, ar_rtc_force_wake_en | ar_rtc_force_wake_on_int}
	cause, err := c.reg(ctx, ar_intr_sync_cause)
	if err != nil {
		return err
	}
	reset := []setting{wake}
	flags := uint32(ar_rc_ahb)
	if cause&(ar_intr_sync_local_timeout|ar_intr_sync_radm_cpl_timeout) != 0 {
		reset = append(reset, setting{ar_intr_sync_enable, 0})
		flags |= ar_rc_hostif
	}
	reset = append(reset, setting{ar_rc, flags}, setting{ar_rtc_rc, kind})
	if err := c.set(ctx, reset...); err != nil {
		return err
	}
	time.Sleep(100 * time.Microsecond)
	if err := c.set(ctx, setting{ar_rtc_rc, 0}); err != nil {
		return err
	}
	if _, err := c.waitReg(ctx, ar_rtc_rc, ar_rtc_rc_m, 0); err != nil {
		return err
	}
	return c.set(ctx, setting{ar_rc, 0})
}

func (c *control) readEEPROM(ctx context.Context, b *Board) error {
	var addrs [8]uint32
	for start := 0; start < size_eeprom_4k; start += len(addrs) {
		batch := addrs[:min(len(addrs), size_eeprom_4k-start)]
		for i := range batch {
			batch[i] = ar5416_eeprom_offset + uint32(ar5416_eep4k_start_loc+start+i)<<ar5416_eeprom_s
		}
		words, err := c.readRegs(ctx, batch)
		if err != nil {
			return err
		}
		for i, v := range words {
			binary.LittleEndian.PutUint16(b.eeprom[(start+i)*2:], uint16(v))
		}
	}
	if _, err := c.reg(ctx, ar5416_eeprom_offset); err != nil {
		return err
	}
	v, err := c.waitReg(ctx, ar_eeprom_status_data, ar_eeprom_status_data_busy|ar_eeprom_status_data_prot_access, 0)
	if err != nil {
		return err
	}
	return b.decodeEEPROM(uint16(v))
}

func (b *Board) decodeEEPROM(magic uint16) error {
	data := b.eeprom[:]
	switch magic {
	case ar5416_eeprom_magic:
	case bits.ReverseBytes16(ar5416_eeprom_magic):
		for i := 0; i < len(data); i += 2 {
			data[i], data[i+1] = data[i+1], data[i]
		}
	default:
		return fmt.Errorf("invalid magic %#04x", magic)
	}
	big := data[7]&ar5416_eepmisc_big_endian != 0
	size := int(binary.LittleEndian.Uint16(data))
	if big {
		size = int(be.Uint16(data))
	}
	if size < 32 || size%2 != 0 {
		return fmt.Errorf("invalid length %d", size)
	}
	var checksum uint16
	for i := 0; i < min(size, len(data)); i += 2 {
		checksum ^= binary.LittleEndian.Uint16(data[i:])
	}
	if checksum != 0xffff {
		return fmt.Errorf("invalid checksum %#04x", checksum)
	}
	if big {
		for _, i := range [...]int{0, 2, 4, 8, 10, 20, 22, 24, 100, 104, 108, 112, 116} {
			slices.Reverse(data[i : i+2])
		}
		for _, i := range [...]int{52, 56} {
			slices.Reverse(data[i : i+4])
		}
	}
	version := binary.LittleEndian.Uint16(data[4:])
	if version>>ar5416_eep_ver_major_shift != ar5416_eep_ver || version&ar5416_eep_ver_minor_mask < ar5416_eep_no_back_ver {
		return fmt.Errorf("unsupported EEPROM version %#04x", version)
	}
	mac := net.HardwareAddr(data[12:18])
	if mac[0]&1 != 0 || slices.Equal(mac, []byte{0, 0, 0, 0, 0, 0}) {
		return fmt.Errorf("invalid factory MAC %s", mac)
	}
	if data[18] != 1 || data[19] != 1 {
		return fmt.Errorf("unexpected AR9271 chain masks RX %#x TX %#x", data[18], data[19])
	}
	b.EEPROMVersion, b.MAC, b.RXMask, b.TXMask, b.GainType = version, slices.Clone(mac), data[18], data[19], data[31]
	return nil
}
