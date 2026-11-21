package run

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// The Ralink firmware is an 8KB blob: the first half is for RT2860/RT2870/RT3070,
// the second half for RT3071/RT3072.
//
// It is embedded so that `wifi.interface usb0` works out of the box, but it can
// be overridden: BETTERCAP_WIFI_FIRMWARE, then the usual locations, then this
// copy. The blob is redistributed unmodified under Ralink's binary
// redistribution terms; see firmware/LICENSE (shipped next to the blob and in
// this package's PROVENANCE.md).
const firmwareFile = "rt2870.bin"

//go:embed firmware/rt2870.bin
var embeddedFirmware []byte

func firmwareCandidates() []string {
	paths := []string{
		"./" + firmwareFile,
		"./ralink/" + firmwareFile,
		"/lib/firmware/" + firmwareFile,
		"/lib/firmware/ralink/" + firmwareFile,
		"/usr/lib/firmware/" + firmwareFile,
		"/usr/lib/firmware/ralink/" + firmwareFile,
		"/usr/local/share/bettercap/" + firmwareFile,
		"/usr/local/share/bettercap/ralink/" + firmwareFile,
	}

	if dir, err := os.UserConfigDir(); err == nil {
		paths = append(paths,
			filepath.Join(dir, "bettercap", firmwareFile),
			filepath.Join(dir, "bettercap", "ralink", firmwareFile))
	}
	if dir, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(dir, ".bettercap", firmwareFile))
	}

	return paths
}

// findFirmware returns the firmware image and a description of where it came
// from, for the bring-up log.
func findFirmware() (data []byte, path string, err error) {
	if env := os.Getenv("BETTERCAP_WIFI_FIRMWARE"); env != "" {
		if data, err = os.ReadFile(env); err == nil {
			return data, env, nil
		}
		return nil, env, fmt.Errorf("run: could not read BETTERCAP_WIFI_FIRMWARE=%s: %w", env, err)
	}

	for _, candidate := range firmwareCandidates() {
		if data, err = os.ReadFile(candidate); err == nil {
			return data, candidate, nil
		}
	}

	if len(embeddedFirmware) > 0 {
		return embeddedFirmware, "embedded", nil
	}

	return nil, "", fmt.Errorf("run: firmware %q is not embedded and was not found; set BETTERCAP_WIFI_FIRMWARE", firmwareFile)
}

// loadFirmware ports run_load_microcode().
func (d *Driver) loadFirmware() error {
	fw, path, err := findFirmware()
	if err != nil {
		return err
	}

	if len(fw) != 8192 {
		return fmt.Errorf("run: invalid firmware size %d in %s (expected 8192 bytes)", len(fw), path)
	}

	base := fw
	if d.macVer != 0x2860 && d.macVer != 0x2872 && d.macVer != 0x3070 {
		base = fw[4096:]
	}

	d.progress(0.2, fmt.Sprintf("uploading firmware %s (ver %d.%d)", path, base[4092], base[4093]))

	// 4KB of microcode into the chip's RAM.
	if err := d.writeRegion1(RT2870_FW_BASE, base[:4096]); err != nil {
		return fmt.Errorf("run: firmware upload failed: %w", err)
	}

	if err := d.write(RT2860_H2M_MAILBOX_CID, 0xffffffff); err != nil {
		return err
	}
	if err := d.write(RT2860_H2M_MAILBOX_STATUS, 0xffffffff); err != nil {
		return err
	}

	// Reset into the new firmware.
	if err := d.vendorReset(8); err != nil {
		return fmt.Errorf("run: firmware reset failed: %w", err)
	}
	time.Sleep(10 * time.Millisecond)

	if err := d.write(RT2860_H2M_BBPAGENT, 0); err != nil {
		return err
	}
	if err := d.write(RT2860_H2M_MAILBOX, 0); err != nil {
		return err
	}
	if err := d.write(RT2860_H2M_INTSRC, 0); err != nil {
		return err
	}

	if err := d.mcuCmd(RT2860_MCU_CMD_RFRESET, 0); err != nil {
		return err
	}

	// Wait for the 8051 to signal it is ready.
	for i := 0; i < 1000; i++ {
		tmp, err := d.read(RT2860_SYS_CTRL)
		if err != nil {
			return err
		}
		if tmp&RT2860_MCU_READY != 0 {
			return nil
		}
		time.Sleep(10 * time.Millisecond)
	}

	return fmt.Errorf("run: timeout waiting for the MCU to initialize")
}
