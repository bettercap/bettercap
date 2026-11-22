# MT7921AU and MT7925AU

USB identities, control recipients, firmware capability messages and receive descriptor layouts were checked against the [MT7921AU](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/mt7921au) and [MT7925AU](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/mt7925au) reference drivers. The native code uses the Connac2/Connac3 USB ABI. Register reads check the transfer length, and silicon identification precedes access to the firmware power latch.

Regenerate the USB and descriptor constants with the pinned checkout:

```sh
python3 tools/regtable/gen_mt792x.py --chips /path/to/wifit3/src/wifit3/chips --out network/usr/chips/mt792x/registers_gen.go
```

The two reference capability requests in the tests come from `mcu.build_mcu_frame(*mcu.get_nic_capability(), 1)`. The receive tests compare all 32 descriptor-group layouts, every header padding value and 15 antenna masks against each reference decoder. They include the different RCPI rounding and diversity rules. The USB probes require the WLAN function of a composite device.
