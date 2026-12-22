package mt76

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// MT7612Board describes the silicon and board configuration read over USB.
type MT7612Board struct {
	ASIC       uint16
	Revision   uint8
	EEPROMChip uint16
	MAC        net.HardwareAddr
	RXPaths    int
	TXPaths    int
	Band2GHz   bool
	Band5GHz   bool
}

// ReadMT7612Board reads the ASIC and the four EEPROM words needed to
// identify the board. Register and EEPROM reads use different USB requests.
func ReadMT7612Board(u *usr.USB) (MT7612Board, error) {
	var asic [4]byte
	if err := u.ControlIn(MTW_READ_REGION_1, 0, MTW_ASIC_VER, asic[:]); err != nil {
		return MT7612Board{}, fmt.Errorf("mt7612: reading ASIC version: %w", err)
	}
	chip := binary.LittleEndian.Uint16(asic[2:])
	if chip != 0x7612 && chip != 0x7662 && chip != 0x7632 {
		return MT7612Board{}, fmt.Errorf("mt7612: unexpected ASIC %#04x", chip)
	}

	// Offset 0x08 includes the last two MAC bytes and the alternate chip ID.
	var header [12]byte
	for off := 0; off < len(header); off += 4 {
		if err := u.ControlIn(MTW_EEPROM_READ, 0, uint16(off), header[off:off+4]); err != nil {
			return MT7612Board{}, fmt.Errorf("MT%04X: reading EEPROM at %#04x: %w", chip, off, err)
		}
	}
	id := binary.LittleEndian.Uint16(header[:2])
	if id == 0 {
		id = binary.LittleEndian.Uint16(header[10:])
	}
	if id != 0x7612 && id != 0x7662 && id != 0x7632 {
		return MT7612Board{}, fmt.Errorf("MT%04X: unexpected EEPROM chip ID %#04x", chip, id)
	}
	mac := net.HardwareAddr(header[4:10])
	if mac[0]&1 != 0 || bytes.Equal(mac, []byte{0, 0, 0, 0, 0, 0}) {
		return MT7612Board{}, fmt.Errorf("MT%04X: invalid EEPROM MAC %s", chip, mac)
	}
	const nicConf0 = 0x34
	var config [4]byte
	if err := u.ControlIn(MTW_EEPROM_READ, 0, nicConf0, config[:]); err != nil {
		return MT7612Board{}, fmt.Errorf("MT%04X: reading NIC configuration: %w", chip, err)
	}
	conf := binary.LittleEndian.Uint16(config[:])
	if conf == 0xffff {
		return MT7612Board{}, fmt.Errorf("MT%04X: blank EEPROM NIC configuration", chip)
	}
	boardType := conf >> 12 & 3
	return MT7612Board{
		ASIC:       chip,
		Revision:   asic[0],
		EEPROMChip: id,
		MAC:        mac,
		RXPaths:    int(conf & 15),
		TXPaths:    int(conf >> 4 & 15),
		Band2GHz:   boardType != 2,
		Band5GHz:   boardType != 1,
	}, nil
}
