# MT7921AU and MT7925AU

USB identities, control recipients, firmware capability messages and receive descriptor layouts were checked against the [MT7921AU](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/mt7921au) and [MT7925AU](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/mt7925au) reference drivers. The native code uses the Connac2/Connac3 USB ABI. Register reads check the transfer length, and silicon identification precedes access to the firmware power latch.

Regenerate the USB and descriptor constants with the pinned checkout:

```sh
python3 tools/regtable/gen_mt792x.py --chips /path/to/wifit3/src/wifit3/chips --out network/usr/chips/mt792x/registers_gen.go
```

The two reference capability requests in the tests come from `mcu.build_mcu_frame(*mcu.get_nic_capability(), 1)`. The receive tests compare all 32 descriptor-group layouts, every header padding value and 15 antenna masks against each reference decoder. They include the different RCPI rounding and diversity rules. The USB probes require the WLAN function of a composite device.

Cold startup loads the unmodified linux-firmware patch and RAM files through the shared firmware search path. The USB driver validates the RAM chip marker, CRC32, release-info boundary and region lengths before powering on WLAN. Download commands use endpoint 8, firmware chunks use endpoint 4, and endpoint 0x84 carries the sequence-matched MCU responses. Compare the [Connac firmware loader](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/mediatek/mt76/mt76_connac_mcu.c) and [mt792x USB DMA startup](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/mediatek/mt76/mt792x_usb.c).

| Chip | Firmware directory | ROM patch | RAM firmware |
|---|---|---|---|
| MT7921AU | `mediatek/` | `WIFI_MT7961_patch_mcu_1_2_hdr.bin` | `WIFI_RAM_CODE_MT7961_1.bin` |
| MT7925AU | `mediatek/mt7925/` | `WIFI_MT7925_PATCH_MCU_1_1_hdr.bin` | `WIFI_RAM_CODE_MT7925_1_1.bin` |

Both files may also sit directly in `BETTERCAP_WIFI_FIRMWARE_DIR`. To repeat the full-image USB emulation, set `BETTERCAP_TEST_WIFIT3_CHIPS` to the pinned source tree's `src/wifit3/chips` and run `go test -race ./network/usr/chips/mt792x`. The emulator checks the 196 MT7921AU and 313 MT7925AU scatter transfers against reference digests and checks the cold and resume DMA register traces on both families.

Both WLAN families register with the normal bettercap monitor driver. The MAC, antenna mask and available bands come from the running firmware. The receive filters, eFuse calibration, world-domain limits and per-generation sniffer setup follow the pinned reference. A channel change suppresses frame delivery until the firmware acknowledges the new channel. The Go tests compare the complete startup register and MCU streams and all 39 tuning messages for each reference board. Six GHz is reported as a hardware capability when present. The monitor channel plan covers 2.4 and 5 GHz.

Regenerate the fixed command bodies and register tables with:

```sh
python3 -B tools/regtable/gen_mt792x_monitor.py --chips /path/to/wifit3/src/wifit3/chips --out network/usr/chips/mt792x/monitor_gen.go
```
