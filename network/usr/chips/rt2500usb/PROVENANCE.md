# RT2500USB (Ralink RT2570)

The reference Buffalo/Nintendo connector uses USB ID `0411:008b` and an RF2525E
synthesizer. The Go driver supports the 29 USB IDs and six RF variants in the
pinned wifit3 driver, with receive on channels 1–14. It reads the 110-byte
EEPROM, applies board BBP overrides, reloads receive gain and antenna settings
on each hop, and decodes the trailing RX descriptor. Each USB claim initializes
the receiver, including claims after a previous session. This MAC boots without
an external firmware image. [wifit3 hardware notes](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rt2500usb/RT2500USB.md)

Register definitions, synthesizer tables, BBP defaults and bring-up sequences
come from Linux v6.18, commit `7d0a66e4bb9081d75c82ec4957c50034cb0ea449`.
The source files are GPL-2.0-or-later, Copyright (C) 2004 - 2009 Ivo van
Doorn. The generator omits the Broadcom and Intersil products excluded by
wifit3. Run the following command with the kernel source directory containing
both input files. [rt2500usb.c](https://github.com/torvalds/linux/blob/7d0a66e4bb9081d75c82ec4957c50034cb0ea449/drivers/net/wireless/ralink/rt2x00/rt2500usb.c) · [rt2500usb.h](https://github.com/torvalds/linux/blob/7d0a66e4bb9081d75c82ec4957c50034cb0ea449/drivers/net/wireless/ralink/rt2x00/rt2500usb.h)

```sh
python3 tools/regtable/gen_rt2500usb.py /path/to/rt2x00 network/usr/chips/rt2500usb/tables_gen.go
```
