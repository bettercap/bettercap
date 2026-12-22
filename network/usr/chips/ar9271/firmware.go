// Package ar9271 drives the USB firmware and board discovery protocol of the Atheros AR9271.
package ar9271

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

// Matches identifies AR9271 devices, including rebadged boards. AR7010 uses a different image.
func Matches(vid, pid uint16) bool {
	return slices.Contains(usbIDs[:], uint32(vid)<<16|uint32(pid))
}

// Download starts firmware on a freshly powered adapter. Its USB address may change afterwards.
func Download(ctx context.Context, u *usr.USB) error {
	image, err := firmware.LoadExternal("ath9k_htc", firmware_name)
	if err != nil {
		return err
	}
	return download(ctx, u, image.Data)
}

func download(ctx context.Context, u *usr.USB, data []byte) error {
	// The K2 linker places the entry point at image offset 0x2000 and the end
	// of the data segment at physical address 0x50e340. The build appends one XOR word.
	if len(data) <= 0x2000+4 || len(data) > 0x50e340-ar9271_firmware+4 || len(data)%4 != 0 {
		return fmt.Errorf("invalid AR9271 firmware size %d", len(data))
	}
	var checksum, nonzero uint32
	for pos := 0; pos < len(data); pos += 4 {
		word := binary.BigEndian.Uint32(data[pos:])
		checksum ^= word
		nonzero |= word
	}
	if checksum != 0 || nonzero == 0 {
		return errors.New("invalid AR9271 firmware checksum or empty image")
	}
	for pos := 0; pos < len(data); pos += fw_chunk {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := min(pos+fw_chunk, len(data))
		if err := u.ControlOut(firmware_download, uint16((ar9271_firmware+pos)>>8), 0, data[pos:end]); err != nil {
			return fmt.Errorf("AR9271 firmware offset %#x: %w", pos, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := u.ControlOut(firmware_download_comp, ar9271_firmware_text>>8, 0, nil)
	// Some hosts lose the ROM handle during the jump. The caller must reacquire
	// the exact adapter and complete HTC READY before it can report a successful boot.
	if disconnectedUSB(err) {
		return nil
	}
	return err
}
