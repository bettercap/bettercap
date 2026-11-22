# RTL8922AU

The Go probe recognizes the 19 WLAN USB identities in the [pinned wifit3 RTL8922AU package](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8922au). Silicon identification reads the digital and analog cuts and chip IDs. The receive decoder handles short and long BE descriptors, PHY signal reports, secondary-PHY records, FCS stripping and alignment between records. The CRC error flag is bit 6 of descriptor word 3. [Linux rtw89 descriptor definitions](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw89/txrx.h)

The unmodified format-4 WLAN/baseband firmware is from [linux-firmware](https://kernel.googlesource.com/pub/scm/linux/kernel/git/firmware/linux-firmware/+/a1ebb5ad7eae3caca60b8b3db5792cf43339ba58/rtw89/rtw8922a_fw-4.bin). It is byte-identical to the reference image. Its SHA-256 is `d11927f593c82879bd0437435475d7915a60932374747984b3dc906a23009dea`. The file ships with the Realtek binary redistribution notice in `firmware/LICENSE`. [Distribution manifest](https://kernel.googlesource.com/pub/scm/linux/kernel/git/firmware/linux-firmware/+/a1ebb5ad7eae3caca60b8b3db5792cf43339ba58/WHENCE)

The firmware parser selects a WLAN image by silicon cut, walks the separately aligned baseband and PHY elements, and validates all section and signature-pool boundaries before constructing USB records. The tests compare the complete WLAN and baseband packet streams to the reference. [Linux rtw89 firmware loader](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw89/fw.c)

The USB power sequence, eFuse read controller, DMA queue quotas and processor boot logic use the [Realtek rtw89 sources at f2ce66e](https://github.com/morrownr/rtw89/tree/f2ce66eda6277e5505d5914a8a08454440518702) under their BSD-3-Clause option. See [LICENSE.rtw89](LICENSE.rtw89) for the notice. The USB reader recovers endpoint order from the active configuration descriptor. The ROM gets the WLAN image first for factory configuration access. The second power cycle loads WLAN and baseband. The boot probe checks the signing selector before submitting firmware and reports ROM checksum, signature and cut errors.

The operational MAC, PHY table selector, HWSI and baseband initialization follow `mac_be.c`, `phy.c` and `rtw8922a.c` in the same BSD-licensed Realtek driver. Both MAC register banks, firmware queue state and command streams are checked against wifit3 with two distinct initial register patterns. The PHY test compares every register write and firmware packet on a dual-PHY board. The embedded firmware has programs for front-end types 1 through 4. An unmatched front end returns an error before the PHY program runs.

The registered receiver sets a no-link monitor role, demultiplexes calibration replies and frames from the same bulk pipe, and tunes 20 MHz channels in 2.4 and 5 GHz. The channel and coexistence setup also follows the [format-7 module definitions in Linux v6.18](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw89/rtw8922a.c). USB emulation checks capture and hops on all 39 channels, error recovery and unplug. Physical capture is pending.

Regenerate the constants with:

```sh
python3 tools/regtable/gen_rtl8922au.py --chip /path/to/wifit3/src/wifit3/chips/rtl8922au --out network/usr/chips/rtw89/registers_gen.go
```
