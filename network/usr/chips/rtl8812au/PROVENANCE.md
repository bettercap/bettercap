# Realtek RTL8812AU, RTL8821AU, RTL8188EUS, RTL8188FTV, RTL8192CU, RTL8192EU and RTL8192FU

The RTL8812AU uses endpoint zero for register access, eFuse reads and firmware download. The Go code follows the RTL8812A power and MCU protocols in FreeBSD rtwn. The eFuse map supplies the factory MAC, crystal trim and RF front-end selection. The register generator takes literals from the pinned FreeBSD headers and USB IDs from wifit3. [FreeBSD rtwn](https://github.com/freebsd/freebsd-src/tree/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/rtwn) · [wifit3 RTL8812AU](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8812au_dkms)

The embedded NIC image is the 27,030-byte `rtl8812au_fw.bin` distributed with the upstream port, SHA-256 `abdcca4e8bf76ebfba23d433de310ffefebd0ff9d01990639d4cd9602b32b71a`. The driver validates the chip signature and RAM code length before USB setup and sends the payload in 4 KiB banks. A cold boot and a reload both require the device checksum and the firmware initialization acknowledgement. [Upstream firmware and notice](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8812au_dkms/assets) · [Realtek notice](firmware/LICENSE)

RTL8821AU and RTL8811AU use a single RF chain. The WLAN driver selects the vendor-class USB interface with a bulk IN endpoint on composite Bluetooth adapters, reads the factory address at eFuse offset `0x107`, and selects the antenna switch and gain tables from that board's amplifier and Bluetooth settings. The 30,880-byte `rtl8821au_fw.bin` has SHA-256 `9fe1dc338df75253c434821033f66c32024da019e1fb64529e5b9bd1533e96db`. It uses the same Realtek distribution notice. [wifit3 RTL8821AU](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8821au_dkms) · [FreeBSD RTL8821A](https://github.com/freebsd/freebsd-src/tree/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/rtwn/rtl8821a) · [Realtek notice](firmware/LICENSE)

Regenerate the checked-in definitions from the repository root with the FreeBSD tree at `9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd` and wifit3 at `2a2d91ed908867496c76c470ae143af864b07022`.

```sh
python3 tools/regtable/gen_rtl8812au.py /path/to/freebsd/sys/dev/rtwn \
    /path/to/wifit3/src/wifit3/chips/rtl8812au_dkms/__init__.py \
    /path/to/wifit3/src/wifit3/chips/rtl8821au_dkms/__init__.py \
    network/usr/chips/rtl8812au/regs_gen.go
```

The five initialization tables in `tables_gen.go` come from the Linux rtw88 RTL8812A tables under their BSD-3-Clause option. These 1,537 address/value pairs include the board-condition records. Tests compare the selected writes against the pinned wifit3 table walker for four board configurations. The receiver uses the silicon-specific RF readback, 20 MHz PLL settings, USB DMA layout and RX descriptors documented by FreeBSD rtwn. [rtw88 RTL8812A tables](https://github.com/torvalds/linux/blob/7d0a66e4bb9081d75c82ec4957c50034cb0ea449/drivers/net/wireless/realtek/rtw88/rtw8812a_table.c) · [BSD-3-Clause notice](tables.LICENSE)

The four RTL8821A tables contain 1,389 address/value pairs. They use the same license and match the pinned wifit3 MAC, baseband, AGC and RF-A data. Tests compare resolved writes for bare, amplified and Bluetooth-equipped boards. [rtw88 RTL8821A tables](https://github.com/torvalds/linux/blob/7d0a66e4bb9081d75c82ec4957c50034cb0ea449/drivers/net/wireless/realtek/rtw88/rtw8821a_table.c) · [BSD-3-Clause notice](tables.LICENSE)

Regenerate the tables with the source files from that revision.

```sh
python3 tools/regtable/gen_rtl8812au_tables.py /path/to/rtw8812a_table.c \
    network/usr/chips/rtl8812au/tables_gen.go
python3 tools/regtable/gen_rtl8812au_tables.py --model 8821 /path/to/rtw8821a_table.c \
    network/usr/chips/rtl8812au/tables_8821_gen.go
```

## RTL8188EUS

The 13 USB IDs come from wifit3's `rtl8188eus_dkms` profile. The Go driver reads the factory MAC and crystal trim using the ROM's eFuse mailbox and packet-buffer debug window. A rejected ROM read selects the direct eFuse controller. The receive path uses 20 MHz channels 1–14, USB aggregation with four-byte alignment, and the silicon cut for CCK signal strength and spur filtering. Firmware, eFuse protocol and receive descriptor layouts were checked against the pinned upstream port. [wifit3 RTL8188EUS](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8188eus_dkms)

The MAC, BB, AGC and RF initialization values come from FreeBSD's `rtl8188e/r88e_priv.h` under the ISC notice below. The receiver uses the FreeBSD baseline register program on both foundries. Comparison against the vendor's cut-specific tuning and thermal tracking still needs physical measurements. The 15,262-byte `rtl8188eufw.bin` has SHA-256 `2ff74315287529dec2e50eb57d6e0c97d2116f28ae166773ccdf93b6360000c4` and uses the existing Realtek notice. [FreeBSD RTL8188E](https://github.com/freebsd/freebsd-src/tree/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/rtwn/rtl8188e) · [Realtek notice](firmware/LICENSE)

Regenerate the programs and IDs from the same pinned FreeBSD and wifit3 trees.

```sh
python3 tools/regtable/gen_rtl8188eu.py /path/to/freebsd/sys/dev/rtwn/rtl8188e/r88e_priv.h \
    /path/to/wifit3/src/wifit3/chips/rtl8188eus_dkms/__init__.py \
    network/usr/chips/rtl8812au/tables_8188_gen.go
```

## RTL8192CU, RTL8188CU and RTL8188RU

The registry contains the 72 USB IDs from the pinned wifit3 `rtl8192cu` package. Board identification reads the production chip straps, bonding ID, factory eFuse MAC at `0x16`, board type at `0x79` and physical PA-bias option at `0x1fa`. The port uses FreeBSD's eFuse access gate and board programs, including both receive chains on 1T2R silicon. The Python port's rtlwifi classifier reports one receive chain on that bonding option. The Go port requires a readable factory eFuse on production silicon. [wifit3 driver and reference-board notes](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8192cu/RTL8192CU.md) · [FreeBSD RTL8192C](https://github.com/freebsd/freebsd-src/tree/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/rtwn/rtl8192c)

Firmware headers and USB page transfers follow the 92C ROM protocol. The foundry, cut and transmit-chain configuration select the image. The three embedded images report version 88.2 and are distributed under the existing Realtek notice. [Upstream firmware](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8192cu/assets) · [Realtek notice](firmware/LICENSE)

| Board | Image | SHA-256 |
|---|---|---|
| UMC A-cut 1T | `rtl8192cufw_A.bin` | `32846065b017c8b1d2d448e8c0ea2f5e741424809be49f2c6a6261339cd0b0cf` |
| UMC B-cut | `rtl8192cufw_B.bin` | `479e5e6732b0e07cfcab4cc190b8c30465c0b7f8c0ed22d742bedd4412cbcf2a` |
| TSMC and UMC A-cut 2T | `rtl8192cufw_TMSC.bin` | `c083f2db36ef33d0ffffc979aba1d40f55fa9dc38dce50f26e0108a21c080286` |

The MAC, baseband, AGC and RF programs come from FreeBSD's `r92c_priv.h` and `usb/r92cu_priv.h` under the ISC notice below. Tests compare five board variants against digests from an independent C walk of those headers. The receiver applies stable I/Q loopback measurements and oscillator calibration, programs both fitted receive paths, and uses the rtlwifi single-frame USB layout with its CCK/OFDM signal offset. Receive sensitivity across channels and calibration quality still need physical checks. [FreeBSD USB initialization](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/rtwn/rtl8192c/usb/r92cu_init.c) · [FreeBSD calibration](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/rtwn/rtl8192c/r92c_calib.c)

Regenerate the programs and IDs from the pinned FreeBSD and wifit3 trees.

```sh
r92c=/path/to/freebsd/sys/dev/rtwn/rtl8192c
python3 tools/regtable/gen_rtl8192cu.py "$r92c/r92c_priv.h" "$r92c/usb/r92cu_priv.h" \
    "$r92c/r92c_reg.h" /path/to/wifit3/src/wifit3/chips/rtl8192cu/__init__.py \
    network/usr/chips/rtl8812au/tables_92c_gen.go
```

## RTL8188FTV

The USB ID `0bda:f179` and the unmodified 21,020-byte `rtl8188fufw.bin` come from the wifit3 RTL8188FTV profile. Firmware version 4.0 has SHA-256 `e6189d6d7032b83f0ed4284629c43db66262449a866f33fd329e611239f62e1f` and uses the existing Realtek firmware notice. [Upstream profile and firmware](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8188ftv_dkms) · [Realtek notice](firmware/LICENSE)

The register programs come from OpenBSD `r92creg.h` under the ISC notice below. The MAC, baseband, AGC and RF writes match the upstream USB program for cut B. OpenBSD uses the same RF table on every cut. The vendor port changes 20 RF writes on other cuts. Comparing sensitivity on those revisions and verifying capture on a physical adapter remain open. [OpenBSD register tables](https://github.com/openbsd/src/blob/db89d5490137134f5570d82b6a9461096998365a/sys/dev/ic/r92creg.h) · [OpenBSD USB driver](https://github.com/openbsd/src/blob/db89d5490137134f5570d82b6a9461096998365a/sys/dev/usb/if_urtwn.c)

The Go monitor uses a single firmware download, direct Wi-Fi eFuse reads, automatic LLT initialization, oscillator and receive I/Q calibration and an eight-byte-aligned USB receive stream. It sets the per-channel spur notch from the board's measured noise. Dynamic gain and CCK packet detection use the receiver's false-alarm counters. Thermal recalibration during sustained capture remains unverified.

```sh
python3 tools/regtable/gen_rtl8188eu.py --model 8188FTV \
    /path/to/openbsd/sys/dev/ic/r92creg.h \
    /path/to/wifit3/src/wifit3/chips/rtl8188ftv_dkms/__init__.py \
    network/usr/chips/rtl8812au/tables_88f_gen.go
```

## RTL8192EU and RTL8191EU

The seven USB profiles follow wifit3's RTL8192EU package at `2a2d91e`. Both silicon variants have two receive chains. The Go receiver reads the factory MAC and crystal trim from eFuse, starts the NIC firmware, programs both RF paths, calibrates the oscillator and receive I/Q balance, and tunes 20 MHz channels 1–14. USB tests cover both bonding configurations. Over-the-air reception and sensitivity still need a physical adapter. [Upstream profile](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8192eu)

The MAC, baseband, AGC and two radio programs come from FreeBSD's `r92e_priv.h` under Kevin Lo's BSD-2-Clause notice below. The generator checks each RF register and value against the upstream standard-board program before inserting the oscillator delays. Tests compare all five generated programs with independent upstream digests. [FreeBSD register tables](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/rtwn/rtl8192e/r92e_priv.h)

The embedded `rtl8192eu_nic.bin` is Realtek NIC firmware 35.7, 32,286 bytes, SHA-256 `b15bc955fba2fc3abc093affe62c9f7284a0b84d4f13f8ce55366488dc9aad8b`. The unmodified wifit3 and linux-firmware copies are byte-identical. [linux-firmware image](https://kernel.googlesource.com/pub/scm/linux/kernel/git/firmware/linux-firmware/+/refs/heads/main/rtlwifi/rtl8192eu_nic.bin) · [Realtek redistribution notice](firmware/LICENSE)

```sh
python3 tools/regtable/gen_rtl8188eu.py --model 8192EU \
    /path/to/freebsd/sys/dev/rtwn/rtl8192e/r92e_priv.h \
    /path/to/wifit3/src/wifit3/chips/rtl8192eu/__init__.py \
    network/usr/chips/rtl8812au/tables_92e_gen.go
```

## RTL8192FU

Six USB IDs follow the upstream RTL8192FU profile. The Go receiver reads both RF paths' gain trims from physical eFuse, the factory MAC at logical offset `0x107`, the crystal trim and the RF front-end type. It uses the 92F firmware window at `0x4000` and Jaguar2 PHY status for CCK and OFDM signal levels. USB tests model the upstream D-Link AN3U A1 (RFE 5) and an external-PA board (RFE 7). Physical capture and calibration sensitivity remain unverified. [Upstream hardware profile](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8192fu)

Register values come from `sys/dev/rtwn/rtl8192f/r92f_priv.h` in FreeBSD review D61728, diff 193372, under Mir Saheb Ali's BSD-2-Clause notice below. The MAC, BB, AGC and RF A/B programs match the five wifit3 program digests, including the four RF delay markers. The review also documents the 92F queue encoding, gain trim and I/Q report registers. [Pinned FreeBSD review diff](https://reviews.freebsd.org/D61728?id=193372)

The unmodified `rtl8192fufw.bin` is byte-identical to linux-firmware, version 7.3, 31,136 bytes, SHA-256 `3001f8b50176ede76d0cde20c7c7ff84ebe12331049e65e1a1a768b1d45b74de`. [linux-firmware image](https://kernel.googlesource.com/pub/scm/linux/kernel/git/firmware/linux-firmware/+/refs/heads/main/rtlwifi/rtl8192fufw.bin) · [Realtek redistribution notice](firmware/LICENSE)

```sh
python3 tools/regtable/gen_rtl8188eu.py --model 8192FU \
    /path/to/freebsd/sys/dev/rtwn/rtl8192f/r92f_priv.h \
    /path/to/wifit3/src/wifit3/chips/rtl8192fu/__init__.py \
    network/usr/chips/rtl8812au/tables_92f_gen.go
```

## RTL8814AU

The USB ID list, physical eFuse protocol, 512-byte logical map, antenna-option decoding and Jaguar receive descriptor follow the pinned RTL8814AU USB profile. The USB 2 probe reports four receive paths. SuperSpeed boards with autoloaded antenna options 0xee or 0xff use three. The probe closes the eFuse access gate on transfer failure. Monitor sampling checks the running firmware, MAC receive gate, receive filter, channel and bandwidth before opening the bulk endpoint. [Board profile](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8814au_dkms/efuse.py) · [Receive descriptors and signal decoding](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8814au_dkms/rx.py)

```sh
python3 tools/regtable/gen_rtl8814au.py /path/to/wifit3/src/wifit3/chips/rtl8814au_dkms network/usr/chips/rtl8812au/regs_8814_gen.go
```

The RTL8814AU firmware is the unmodified 68,320-byte Realtek NIC image version 33.6, SHA-256 `aa6bf9d62b2d2d8a37254fd6d917ba2839888cdedc21850d4481874cb1d3d7cb`. Its redistribution notice is in `firmware/LICENSE`. Endpoint 2 carries 46 reserved pages to internal memory. Tests compare all 46 page envelopes, payloads and destination addresses with the Python reference, exercise both firmware checksums, and verify power-down on failed transfer, timeout or cancellation. USB power transitions are generated from Linux v6.18 under the BSD-3-Clause option in `tables.LICENSE`. [Firmware and notice](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8814au_dkms/assets) · [Firmware protocol](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8814au_dkms/firmware.py) · [Realtek power tables](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/rtw8814a_table.c)

```sh
python3 tools/regtable/gen_rtl8814au_power.py /path/to/linux/drivers/net/wireless/realtek/rtw88/rtw8814a_table.c network/usr/chips/rtl8812au/power_8814_gen.go
```

The seven RTL8814A MAC, baseband, gain and RF tables contain 14,671 register and condition pairs from Linux v6.18. The selected sequences match the independent wifit3 walker for all 128 front-end selector values, including fallback selections. The PHY diagnostic verifies each of the four synthesizers and copies the reference oscillator trim from path A to B, C and D. [Realtek tables](https://github.com/torvalds/linux/blob/v6.18/drivers/net/wireless/realtek/rtw88/rtw8814a_table.c) · [Reference table selector](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8814au_dkms/phy_cond.py) · [Four-path calibration](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8814au_dkms/rf.py)

```sh
python3 tools/regtable/gen_rtl8812au_tables.py --model 8814 /path/to/linux/drivers/net/wireless/realtek/rtw88/rtw8814a_table.c network/usr/chips/rtl8812au/tables_8814_gen.go
```

The monitor driver boots firmware before applying the four radio programs. It posts the USB receiver before enabling the MAC receive gate. A failed retune closes the gate, and the receive loop discards transfers spanning a channel change. Tests compare 26 receive-related MAC, baseband and RF registers with the Python channel routines across 280 channel selections, including the return from 5 GHz. An emulated adapter exercises startup, hopping, interrupted tuning, disconnect and warm reopen. The two-second gain update covers all four paths, CCK packet detection and EDCCA. The USB receive burst setting comes from the negotiated bus speed and endpoint packet size. Physical capture on an RTL8814AU remains pending. [Channel and notch settings](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8814au_dkms/chan.py) · [Receive gain and packet detection](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rtl8814au_dkms/watchdog.py) · [USB burst configuration](https://github.com/morrownr/8814au/blob/b1866ce2b857a8dfe2e147e19eb8eca0a842ce18/hal/rtl8814a/usb/usb_halinit.c)

## BSD notices

The shared register and firmware definitions and the eFuse and firmware protocols appear in `rtl8192c/r92c_reg.h`, `if_rtwn_fw.h`, `if_rtwn_fw.c` and `if_rtwn_efuse.c`. The common RX fields appear in `rtl8192c/r92c_rx_desc.h`.

```text
Copyright (c) 2010 Damien Bergamini <damien.bergamini@free.fr>
Copyright (c) 2014 Kevin Lo <kevlo@FreeBSD.org>
Copyright (c) 2015 Stefan Sperling <stsp@openbsd.org>
Copyright (c) 2016 Nathanial Sloss <nathanialsloss@yahoo.com.au>
Copyright (c) 2015-2016 Andriy Voskoboinyk <avos@FreeBSD.org>
Copyright (c) 2016 Andriy Voskoboinyk <avos@FreeBSD.org>

Permission to use, copy, modify, and distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```

The RTL8812A register definitions, ROM layout, power and MCU setup appear in `rtl8812a/r12a.h`, `r12a_reg.h`, `r12a_rom_defs.h`, `r12a_rom_image.h`, `r12a_init.c` and `r12a_fw.c`. RF access, tuning, USB receive setup and descriptor fields also use `r12a_rf.c`, `r12a_chan.c`, `usb/r12au_init.c` and `r12a_rx_desc.h`. RTL8821A uses `rtl8821a/r21a_reg.h`, `r21a_init.c`, `r21a_rom.c`, `r21a_fw.c` and `r21a_chan.c` under the same notice. The RTL8192EU register programs in `rtl8192e/r92e_priv.h` carry Kevin Lo's copyright under these terms.

```text
Copyright (c) 2026 Mir Saheb Ali <mirsahebali@pm.me>
Copyright (c) 2017 Kevin Lo <kevlo@FreeBSD.org>
Copyright (c) 2016 Andriy Voskoboinyk <avos@FreeBSD.org>
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions
are met:
1. Redistributions of source code must retain the above copyright
   notice, this list of conditions and the following disclaimer.
2. Redistributions in binary form must reproduce the above copyright
   notice, this list of conditions and the following disclaimer in the
   documentation and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE AUTHOR AND CONTRIBUTORS ``AS IS'' AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
ARE DISCLAIMED.  IN NO EVENT SHALL THE AUTHOR OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS
OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION)
HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT
LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY
OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF
SUCH DAMAGE.
```
