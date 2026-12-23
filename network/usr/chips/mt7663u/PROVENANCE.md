# MediaTek MT7663U

USB identities, vendor requests, eFuse register access, firmware names and MCU
TX descriptor layout are taken from Linux `mt7615/usb.c`, `mt7615/usb_mcu.c`,
`mt7615/usb_sdio.c`, `mt7615/mac.h`, `mt7615/mcu.h`, `mt7615/mcu.c` and
`mt7615_mcu.h` (BSD-2-Clause/GPL-2.0 dual licensed source).

The TX frame layout follows `mt7615_mac_write_txwi` for the 64-byte USB TXWI
followed by the four-byte length header used by
`mt7663_usb_sdio_tx_prepare_skb`. The MCU command path implements the
`mt7615_mcu_txd` request and RX-event response formats, ROM patch download with
semaphore handling, N9 region parsing and `FW_SCATTER` transfer, firmware start,
full USB eFuse upload (`EFUSE_BUFFER_MODE`), MAC enable, channel switching, SKU
enable and the monitor MAC timing/filter/PHY registers updated by
`mt7615_set_channel` and `mt7615_config`.

`eeprom.go` parses the MT7663 eFuse 2-stream configuration, per-chain 2GHz
and 5GHz target powers, per-band rate-power delta and fills the 53-byte
`txpower_sku` array in every channel request as in `mt7615/eeprom.c` and
`mt7615_mcu_set_txpower_sku`. `mcu.go` also implements the conditional
`RXDCOC_CAL` and `TXDPD_CAL` requests from `mt7615_mcu_apply_rx_dcoc` and
`mt7615_mcu_apply_tx_dpd`, including the frequency-index tables and cached
calibration data transfer, triggered by the eFuse calibration flags.

RX descriptor parsing follows `mt7615_mac_fill_rx` and `mt7615/mac.h`, including
the optional RXD groups, RXV rate/RSSI decoding and error rejection. Firmware
`mediatek/mt7663pr2h_rebb.bin` and `mediatek/mt7663_n9_rebb.bin` are external
assets loaded through the bettercap firmware search path.
