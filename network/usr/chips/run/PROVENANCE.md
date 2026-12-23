# Provenance: Ralink RT2xxx/RT3xxx (run) userland driver

## Upstream source

Ported from FreeBSD's `run(4)` USB driver:

| File | Revision | License |
|---|---|---|
| `sys/dev/usb/wlan/if_run.c` | `main` @ 2026-11-21 | ISC |
| `sys/dev/usb/wlan/if_runreg.h` | `main` @ 2026-11-21 | ISC |
| `sys/dev/usb/wlan/if_runvar.h` | `main` @ 2026-11-21 | ISC |

Origin: OpenBSD `if_run.c` by Damien Bergamini, ported to FreeBSD by Akinori
Furukoshi, Hans Petter Selasky, Kevin Lo and others.

Copyright notices for the driver code:

```
Copyright (c) 2008,2010 Damien Bergamini <damien.bergamini@free.fr>
ported to FreeBSD by Akinori Furukoshi <moonlightakkiy@yahoo.ca>
USB Consulting, Hans Petter Selasky <hselasky@freebsd.org>
Copyright (c) 2013-2014 Kevin Lo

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

The ISC license is compatible with bettercap's GPL-3.0: this port can be
distributed as part of bettercap as long as the notice above is preserved.

## What was generated vs. written

- `regs_gen.go`, `tables_gen.go`: **generated** by `tools/regtable/gen.py`
  from `if_runreg.h`. Do not edit by hand; rerun the generator instead:
  `python3 tools/regtable/gen.py -src <if_runreg.h> -out network/usr/chips/run`
- Everything else: hand ported from the C functions named in the comments.

## Scope

Only the monitor mode paths are ported, matching what bettercap needs:

- `run_attach` -> `Prepare` (chip revision + ROM)
- `run_read_eeprom`, `run_get_txpower`, `run_efuse_read` -> `eeprom.go`
- `run_load_microcode` -> `firmware.go`
- `run_init_locked` (monitor subset), `run_bbp_init`, `run_txrx_enable`,
  `run_stop`, `run_set_macaddr` -> `init.go`
- `run_rt3070_rf_init`, `run_rt3070_filter_calib`, `run_rt3070_rf_setup`,
  `run_rt3070_set_chan`, `run_select_chan_group`, `run_set_agc` -> `rf.go`
- `run_rt3572_set_chan` and the RT3572 branches of the same functions ->
  `rf.go` (dual-band RT3572)
- `run_bulk_rx_callback`, `run_rx_frame`, `run_rssi2dbm`,
  `run_maxrssi_chain` -> `rx.go`
- `run_set_tx_desc`, tail of `run_tx` -> `tx.go`

`RT2860_EEPROM_DELTAPWR` and `b4inc()` are ported in `eeprom.go`; the
2.4GHz and 5GHz 40MHz per-rate TX power words are derived from the factory
register words exactly as in `run_read_eeprom()`. The monitor TX path uses
the 20MHz power words and selects CCK on 2.4GHz and OFDM 6Mbps on 5GHz.

Not ported: STA/AP/IBSS state machines, rate control (AMRR), crypto/key
tables, aggregation, beaconing, TSF sync, LEDs, 40MHz channel operation, and
RT3593-specific paths.

## Firmware

The driver loads `rt2870.bin` (8KB; the first half is used by
RT2860/RT2870/RT3070, the second half by RT3071/RT3072).

A copy is **embedded** in this package (`firmware/rt2870.bin`, unmodified) so
that monitor mode works out of the box. It is redistributed under Ralink
Technology Corporation's binary redistribution terms, which require the
copyright notice and disclaimer to ship with it: that text is
`firmware/LICENSE` and must stay next to the blob in the source tree and in any
binary distribution.

Users can override the embedded copy with `BETTERCAP_WIFI_FIRMWARE` or
`BETTERCAP_WIFI_FIRMWARE_DIR`. A file in a system firmware location does not
replace it. Both 4 KiB halves of an override must carry a valid Ralink CRC.

Upstream source of the blob: `linux-firmware` (`rt2870.bin`), sha256
`251b8918391eac6415d60dca239e415aad0177e885376f2a17782e64fcbbe317`.

## RT5370

The reference `148f:5370` profile verifies the RT5390 MAC, the RF5370 ID
in EEPROM word zero and the 1T1R antenna configuration. The Go driver
uses the RT5390 BBP and RF initialization, factory trim and 2.4 GHz channel
sequence from FreeBSD. Its receive format uses a 16-byte RXWI and the
hardware strips the FCS. Monitor TX/RX enable follows FreeBSD
`run_txrx_enable`, and the TX descriptor follows `run_set_tx_desc` for all
RT53xx/RT5592 and RT30xx profiles, including the two D-Link IDs.
[FreeBSD run(4) at 9dbdb1f](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/usb/wlan/if_run.c)
[wifit3 RT5370 reference board](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rt5370/RT5370.md)

Regenerate the tables using the command above with `if_runreg.h` from that
FreeBSD revision, then run `gofmt` on the generated files. The upper 4096
bytes of the embedded `rt2870.bin` match the upstream RT5370 firmware image
(SHA-256 `b94fcb60065735d18709096cbe0e5345833fc15832e950669e2c9a2d838ae1b9`).
The USB emulator checks the uploaded bytes, revision-specific channel
settings, receive framing and shutdown after a failed endpoint open.
[FreeBSD register tables](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/usb/wlan/if_runreg.h)

## RT5372

The `148f:5372` profile shares the RT53xx receive path with RT5370. The
RT5392 has two receive chains, a separate RF default table, revision-specific
channel trims and two EEPROM bytes for RF I/Q compensation. The receiver
selects the stronger calibrated chain per frame. The eFUSE emulator uses
16-bit word indices and the chip's reversed data register order. The tests
exercise the MAC and RF identities, board trim at a nonzero eFUSE address,
both chains, and the pre-C and C channel sequences.
[FreeBSD RT5392 register and channel programming](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/usb/wlan/if_run.c)
[wifit3 RT5372 board and eFUSE notes](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rt5372/RT5372.md)

## RT5572

The `148f:5572` adapter contains an RT5592 MAC with an integrated dual-band
RF. The receiver reads the factory MAC, frequency offset, receive paths,
per-band RSSI offsets, LNA gains and global I/Q compensation controls.
It uses the PAU09 single-chain fallback when its antenna word is unprogrammed.
The crystal strap selects the 20 or 40 MHz reference oscillator. Both tables
tune 20 MHz receive channels. USB records on this chip have a 24-byte RXWI.

Generate the BBP, GLRT, RF and synthesizer tables from the pinned FreeBSD
source with the following command. The two input files must be in the same
directory. The emulator tests use both crystal settings, the PAU09 antenna
word, a two-chain board, several 5 GHz channel groups, a padded MPDU and a
USB read that spans a channel hop. The embedded Ralink firmware's upper
half also matches wifit3's RT5572 firmware image.

```sh
python3 tools/regtable/gen_rt5592.py /path/to/freebsd/sys/dev/usb/wlan network/usr/chips/run/rt5592_tables_gen.go
```

[FreeBSD run(4) calibration and channel programming](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/usb/wlan/if_run.c)
[FreeBSD RF and crystal tables](https://github.com/freebsd/freebsd-src/blob/9dbdb1fb4f5a5f83e2163327280c0a6b76cb01fd/sys/dev/usb/wlan/if_runreg.h)
[wifit3 RT5572 board notes and monitor validation](https://github.com/derv82/wifit3/blob/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips/rt5572/RT5572.md)
