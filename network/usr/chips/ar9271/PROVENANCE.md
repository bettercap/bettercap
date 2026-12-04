# Atheros AR9271

The 18 USB identities, service negotiation order, register addresses, field masks and firmware requests are extracted from the AR9271 profile at wifit3 revision `2a2d91ed908867496c76c470ae143af864b07022`. The cold handshake test compares both sides of the wire with the profile's recorded AR9271 boot. [Chip profile](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/ar9271_v2) · [Boot trace](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/tests/chips/ar9271_v2/test_htc.py)

Regenerate the constants from the repository root.

```sh
python3 tools/regtable/gen_ar9271.py /path/to/wifit3/src/wifit3/chips/ar9271_v2 \
    network/usr/chips/ar9271/regs_gen.go
```

The Go implementation uses Qualcomm Atheros's open firmware protocol. The target sends frames on HTC endpoint 3 of USB bulk IN endpoint 2. WMI register requests use interrupt endpoints 3 and 4. The K2 linker script defines the permissible image range. The firmware build appends the XOR of the big-endian words to the image. The loader checks the size and checksum before submitting any USB write. [Target firmware](https://github.com/qca/open-ath9k-htc-firmware/blob/e888634a85e7e4e3197b42ab3daa33de5c1744fd/target_firmware/wlan/if_ath.c) · [HTC protocol](https://github.com/qca/open-ath9k-htc-firmware/blob/e888634a85e7e4e3197b42ab3daa33de5c1744fd/target_firmware/wlan/include/htc.h) · [K2 linker script](https://github.com/qca/open-ath9k-htc-firmware/blob/e888634a85e7e4e3197b42ab3daa33de5c1744fd/target_firmware/ram-k2.ld) · [Firmware checksum](https://github.com/qca/open-ath9k-htc-firmware/blob/e888634a85e7e4e3197b42ab3daa33de5c1744fd/target_firmware/firmware-crc.pl)

RX descriptor layout, radio rate codes, USB alignment and the interrupt watchdog prefix were cross-checked against the target and the OpenBSD athn driver. The reported noise floor is the nominal −95 dBm. The receiver subtracts hardware padding and the trailing four-byte FCS before handing the MPDU to bettercap. [Target receive descriptor](https://github.com/qca/open-ath9k-htc-firmware/blob/e888634a85e7e4e3197b42ab3daa33de5c1744fd/target_firmware/wlan/ah_desc.h) · [OpenBSD USB host driver](https://github.com/openbsd/src/blob/db89d5490137134f5570d82b6a9461096998365a/sys/dev/usb/if_athn_usb.c)

Cold boot loads an external `ath9k_htc/htc_9271-1.4.0.fw` through bettercap's firmware search path. The image used by the upstream profile is 51,008 bytes with SHA-256 `f6bc57e560d4f476b3e0be9d4ebfef4770cd735e2facc435c8675c9a28444412`. An existing host firmware session can be inspected without this file. [Open firmware project and licensing](https://github.com/qca/open-ath9k-htc-firmware/tree/e888634a85e7e4e3197b42ab3daa33de5c1744fd)

The mode, common and two gain programs contain 694 address/value pairs for 2.4 GHz at 20 MHz. The generator selects the corresponding column in Atheros's ISC-licensed Linux tables. The Go tests compare all four digests with the independent wifit3 tables, and exercise both board-selected gain programs. The original notice is included in the generated file. [Atheros register programs](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/ath/ath9k/ar9002_initvals.h) · [Upstream table data](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/ar9271_v2/initvals.py)

```sh
python3 tools/regtable/gen_ar9271_tables.py /path/to/linux/drivers/net/wireless/ath/ath9k/ar9002_initvals.h \
    network/usr/chips/ar9271/tables_gen.go
```

Monitor startup initializes the 117 MHz core clock, analog frontend and baseband, applies the board's modal EEPROM values, and calibrates the receive chain on the selected channel. The USB read stream is queued before firmware enables RX DMA. Each channel change stops the prior stream, reprograms the radio and opens a new stream. Firmware 1.3 implements register changes as a read followed by a write. Firmware 1.4 and newer implement a WMI read-modify-write command. [ath9k HTC register operations](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/ath/ath9k/htc_drv_init.c) · [OpenBSD AR9271 initialization](https://github.com/openbsd/src/blob/db89d5490137134f5570d82b6a9461096998365a/sys/dev/usb/if_athn_usb.c) · [Target MAC registers](https://github.com/qca/open-ath9k-htc-firmware/blob/e888634a85e7e4e3197b42ab3daa33de5c1744fd/target_firmware/wlan/ar5416reg.h)
