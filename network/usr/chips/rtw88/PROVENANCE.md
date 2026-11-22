# Realtek RTL8822BU, RTL8821CU and RTL8822CU

The USB identity table, register addresses, cut-specific power sequences, eFuse format, page confirmation and firmware-download protocol follow the RTL8822BU profile at wifit3 revision `2a2d91ed908867496c76c470ae143af864b07022`. The Go implementation checks the silicon identity before accessing the Wi-Fi eFuse. The physical map has 1,024 bytes, a 96-byte protected tail and a 768-byte logical EEPROM. [Chip profile](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms)

Regenerate the hardware constants from the repository root.

```sh
python3 tools/regtable/gen_rtl8822bu.py /path/to/wifit3/src/wifit3/chips/rtl8822bu_dkms network/usr/chips/rtw88/regs_gen.go
```

Firmware 30.20 is the upstream unmodified 161,240-byte NIC image, SHA-256 `a72da690597bfa99d8eb6fc2ab090d18d8ad92ac2befd35db1c9e3662d8d8418`. The Realtek binary redistribution notice accompanies it in `firmware/LICENSE`. Overrides use the standard firmware loader with filename `rtl8822bu_fw.bin` and vendor directory `rtw88`. Firmware travels over USB endpoint 5 to an internal reserved page. DDMA transfers DMEM and IMEM separately, and the MCU acknowledges startup with `0xc078`. Tests check every byte of both segments and compare the first USB envelope with the upstream capture fixture. [Upstream image and notice](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/assets) · [Upstream firmware fixture](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/tests/chips/rtl8822bu_dkms/test_firmware.py) · [Linux rtw88 firmware protocol](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/mac.c)

The MAC, baseband, gain and both RF programs are generated from Realtek's BSD-3-Clause tables in Linux v6.18. The notice is in `tables.LICENSE`. The USB board profile sets two CCK baseband words and ends each RF program with a write to register 0x59. The generator compares every selected register and value with wifit3 for cuts A through F and front-end types 0 through 19. Seventeen front-end types use the embedded programs. Types 12, 18 and 19 also use an external calibration asset. The Go tests compare all five programs against independent wifit3 digests across 102 embedded and 18 externally calibrated combinations. [Realtek radio tables](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/rtw8822b_table.c) · [USB board conditions](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/phy_cond.py)

```sh
python3 tools/regtable/gen_rtl8822bu_tables.py /path/to/linux/drivers/net/wireless/realtek/rtw88/rtw8822b_table.c \
    /path/to/wifit3/src/wifit3/chips/rtl8822bu_dkms network/usr/chips/rtw88/phy_gen.go
```

For RF front-end types 12, 18 and 19, generate the calibration asset from the wifit3 revision above. Run these commands from the bettercap repository root with Python 3.10 or newer.

```sh
export BETTERCAP_WIFI_FIRMWARE_DIR="$HOME/.bettercap/rtw88"
mkdir -p "$BETTERCAP_WIFI_FIRMWARE_DIR"
python3 tools/regtable/gen_rtl8822bu_calibration.py /path/to/wifit3/src/wifit3/chips/rtl8822bu_dkms \
    "$BETTERCAP_WIFI_FIRMWARE_DIR/rtl8822bu-calibration.bin"
go test -count=1 -run TestExternalCalibration ./network/usr/chips/rtw88
```

The 3,560-byte asset contains replacements for AGC and RF values indexed by board, silicon cut and embedded table row. Preparation checks its SHA-256 digest before powering on the MAC. A separate NIC firmware override can be used alongside it.

Monitor startup uses a single NIC firmware boot, the three-bulk-OUT queue map and both board-information commands. The running firmware receives the discovered RFE and cut, both RF chains and the package type. Both synthesizers are checked before enabling the MAC receive gate. Startup calibrates I/Q DC offset for each path and seeds CCK gain and detection thresholds. Channel changes update the antenna mux for the selected band and apply the profile's 20 MHz scanning settings. The channel test compares 32 registers on both bands with the Python profile for 360 tuning operations. A USB read that spans a channel change is discarded. [Firmware board information](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/firmware.py) · [Channel and antenna programming](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/chan.py) · [Receive calibration](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/cal.py) · [MAC enable bits](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/reg.h)

The receive decoder walks eight-byte-aligned records from endpoint 4, removes the FCS and reports the strongest valid RF path using the Jaguar2 PHY status. The diagnostic can sample a monitor previously configured on the card. [Upstream RX profile](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/rx.py)

## RTL8821CU

Monitor startup reads the package report, powers WLAN down and boots the operational firmware with the reported package. It restores the shared antenna grant on close. Both the 5 GHz and 2.4 GHz synthesizer settings must read back before the first USB receive request. Channel changes drain the active USB read before programming the radio. The driver tunes the 39 primary channels in the upstream profile. CCK packet detection and initial gain follow the receiver’s false-alarm counts. Tests compare 31 registers on 160 channel changes and exercise Bluetooth combo and Wi-Fi-only boards. An RTL8821CU hardware capture is pending. [Channel controls](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8821cu_dkms/chan.py) · [Hardware findings](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8821cu_dkms/RTL8821CU_DKMS.md)

The receive decoder reads path A from Jaguar2 OFDM status. For CCK it uses the live new-AGC bit or the board-selected LNA and VGA gain table. The timed inspection samples endpoint 4 on a running monitor and strips the hardware FCS. [USB receive format and gain tables](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8821cu_dkms/rx.py)

Firmware 24.8 is the unmodified 138,984-byte NIC image from linux-firmware release 20211027, also distributed by wifit3. SHA-256 is `e9f5168408b6ba80fd1ffa2450c82f694e50b8c741f640dbf5b9da8051e34665`. The Realtek notice is in `firmware/LICENSE`. The firmware check selects the WLAN interface, transfers DMEM, IMEM and EMEM in 35 USB pages, verifies the MCU checksums and reads the package type from the 13-byte capability report. It powers WLAN down after success, cancellation or transfer failure. [Firmware distribution manifest](https://kernel.googlesource.com/pub/scm/linux/kernel/git/firmware/linux-firmware/+/refs/tags/20211027/WHENCE) · [USB bring-up profile](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8821cu_dkms/bringup.py)

The 14 USB IDs cover adapters enumerated in Wi-Fi mode. The reference composite device exposes WLAN on vendor-class interface 2 and Bluetooth on interface 0. The probe selects the vendor-class interface with bulk IN, checks chip ID 0x09, then reads the 512-byte Wi-Fi eFuse with the programming voltage off. A 96-byte protected tail is kept separate from the logical map and supplies the signed thermal offset. The probe reports antenna wiring and coexistence using both the factory board option and the hardware Bluetooth enable bit. [USB profile](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8821cu_dkms/__init__.py) · [Factory settings](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8821cu_dkms/efuse.py)

```sh
python3 tools/regtable/gen_rtl8821cu.py /path/to/wifit3/src/wifit3/chips/rtl8821cu_dkms network/usr/chips/rtw88/regs_8821c_gen.go
python3 tools/regtable/gen_rtl8821cu_tables.py /path/to/linux/drivers/net/wireless/realtek/rtw88/rtw8821c_table.c \
    /path/to/wifit3/src/wifit3/chips/rtl8821cu_dkms network/usr/chips/rtw88/phy_8821c_gen.go
```

The PHY diagnostic selects the antenna switch, gain and RF programs from the factory RFE byte and silicon cut. The baseband uses the package group derived from the RFE. The probe reports the separate package type returned by firmware. The Go register programs match wifit3 across 16 cuts and 256 factory RFE values, including the differential gain table for the shared Bluetooth front end. [Realtek PHY tables](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/rtw8821c_table.c) · [Upstream front-end selection](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8821cu_dkms/phy.py)

## RTL8822CU

The factory probe reads chip ID 0x13, disables the eFuse programming voltage at 0x29 and reads all 512 physical bytes. The decoder excludes the 124-byte protected tail and expands the factory settings into a 768-byte EEPROM map. The MAC begins at 0x157. Bluetooth combo boards use the 7-bit crystal trim at 0xb9, with 0x110 and 0x111 as alternatives. The probe reports the factory path mask before firmware imposes its own antenna limits. [Factory layout](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/efuse.py) · [USB identification](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/device/manager.py)

The firmware probe transfers the three memory segments of Realtek NIC firmware 9.17 in 50 USB pages, checks the MCU checksums and reads the 13-byte capability report before powering down WLAN. It uses the RTL8822C platform reset and reserves 50 FIFO pages for the channel-state information buffer. The unmodified binary has SHA-256 `87291ebb20f46c75b16bbab85572eb1d7487dc550814f5f4cba4e9f465a85b51` and ships under the Realtek notice in `firmware/LICENSE`. [Firmware and redistribution notice](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/assets) · [Firmware transfer and report format](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/firmware.py)

```sh
python3 tools/regtable/gen_rtl8822cu.py /path/to/wifit3/src/wifit3/chips/rtl8822cu network/usr/chips/rtw88/regs_8822c_gen.go
```

On an active RTL8822CU monitor the sampler reads RF18 through path A at 0x3c60. The Jaguar3 decoder reads both paths for OFDM status types 1 through 5 and applies the live CCK gain limits to each reported CCK path. Tests compare the result with wifit3 on 71,680 combinations of report length, type, gain limits and signal bytes. [Receive status](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/rx.py)

The operational boot uses the reported package and antenna paths. Its 50 firmware pages use the extended internal descriptor. The PHY probe selects the baseband, gain, calibration and two RF programs for the board. Before reusing the internal buffer it checks each MCU acknowledgment for the sequence, status, register sum and value sum. The emulated cut D, RFE 6 transfers match the upstream USB payloads for all 24 batches. Physical RTL8822CU verification is pending. [Receiver setup and acknowledgment format](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/phy.py)

The five register tables in `tables/` are generated from Realtek's dual-licensed Linux v6.18 rtw88 data under the terms in `tables.LICENSE`. The generator converts the conditional headers, adjusts the cut F path A gain entries for RFEs 3 and 4 and closes both calibration banks. It checks each output file against the USB profile byte for byte. Go tests compare the selected program for all 16 cuts and 256 front-end values against wifit3, including combinations with no matching RF program. [Realtek RTL8822C register tables](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/rtw8822c_table.c)

```sh
python3 tools/regtable/gen_rtl8822cu_tables.py /path/to/linux/drivers/net/wireless/realtek/rtw88/rtw8822c_table.c \
    /path/to/wifit3/src/wifit3/chips/rtl8822cu network/usr/chips/rtw88/tables
```

The 20 MHz tuner reads the live path A synthesizer before selecting the band, clock-offset correction, CCK filter and gain banks. It programs both paths and checks each RF18 readback. The PHY probe checks a 5 GHz to 2.4 GHz transition. Tests compare the full emulated register file to wifit3 after 156 retunes on all 39 channels. [Runtime tuning](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/phy.py)

The diagnostic selects the CCK and OFDM receive paths from the firmware report and factory wiring. It keeps path A clocked when the only connected antenna is on B. It calibrates ADC and DAC offsets from trimmed means of 100 live I/Q samples, verifies the programmed DAC trim on each path and restores the baseband routing, including on a failed calibration. It releases the firmware's Bluetooth calibration grant after cancellation. [Converter calibration and grant handshake](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/cal.py)

The registered monitor uses the firmware report to select the receive antennas, applies per-path thermal trim and enables all three receive-filter maps. Wi-Fi-only boards take the shared radio grant during capture and restore it on close. The gain watchdog uses OFDM and CCK false-alarm counts and the fused detection thresholds for the active receive paths. Hops wait for the current USB read before programming either synthesizer. Integration tests exercise cold capture, reads on three channels, an unsuccessful retune, unplug and reopen through the registered driver. [Monitor entry](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/mac.py) · [Gain adaptation](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822cu/watchdog.py)
