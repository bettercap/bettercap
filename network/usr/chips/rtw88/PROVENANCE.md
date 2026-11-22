# Realtek RTL8822BU

The USB identity table, register addresses, cut-specific power sequences, eFuse format, page confirmation and firmware-download protocol follow the RTL8822BU profile at wifit3 revision `2a2d91ed908867496c76c470ae143af864b07022`. The Go implementation checks the silicon identity before accessing the Wi-Fi eFuse. The physical map has 1,024 bytes, a 96-byte protected tail and a 768-byte logical EEPROM. [Chip profile](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms)

Regenerate the hardware constants from the repository root.

```sh
python3 tools/regtable/gen_rtl8822bu.py /path/to/wifit3/src/wifit3/chips/rtl8822bu_dkms network/usr/chips/rtw88/regs_gen.go
```

Firmware 30.20 is the upstream unmodified 161,240-byte NIC image, SHA-256 `a72da690597bfa99d8eb6fc2ab090d18d8ad92ac2befd35db1c9e3662d8d8418`. The Realtek binary redistribution notice accompanies it in `firmware/LICENSE`. Overrides use the standard firmware loader with filename `rtl8822bu_fw.bin` and vendor directory `rtw88`. Firmware travels over USB endpoint 5 to an internal reserved page. DDMA transfers DMEM and IMEM separately, and the MCU acknowledges startup with `0xc078`. Tests check every byte of both segments and compare the first USB envelope with the upstream capture fixture. [Upstream image and notice](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/assets) · [Upstream firmware fixture](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/tests/chips/rtl8822bu_dkms/test_firmware.py) · [Linux rtw88 firmware protocol](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/mac.c)

The MAC, baseband, gain and both RF programs are generated from Realtek's BSD-3-Clause tables in Linux v6.18. The notice is in `tables.LICENSE`. The USB board profile sets two CCK baseband words and ends each RF program with a write to register 0x59. The generator compares every selected register and value with wifit3 for cuts A through F and front-end types 0 through 19. Seventeen front-end types match on every cut. Types 12, 18 and 19 have additional differences, so the PHY diagnostic reports these boards before loading firmware. The test digest covers all five selected programs for all 102 supported combinations. [Realtek radio tables](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/rtw8822b_table.c) · [USB board conditions](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/phy_cond.py)

```sh
python3 tools/regtable/gen_rtl8822bu_tables.py /path/to/linux/drivers/net/wireless/realtek/rtw88/rtw8822b_table.c \
    /path/to/wifit3/src/wifit3/chips/rtl8822bu_dkms network/usr/chips/rtw88/phy_gen.go
```

The receive decoder walks eight-byte-aligned records from endpoint 4, removes the FCS and reports the strongest valid RF path using the Jaguar2 PHY status. The diagnostic can sample a monitor previously configured on the card. [Upstream RX profile](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8822bu_dkms/rx.py)
