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
  `rf.go` (dual-band: RT3572/RT5572)
- `run_bulk_rx_callback`, `run_rx_frame`, `run_rssi2dbm`,
  `run_maxrssi_chain` -> `rx.go`
- `run_set_tx_desc`, tail of `run_tx` -> `tx.go`

Not ported: STA/AP/IBSS state machines, rate control (AMRR), crypto/key
tables, aggregation, beaconing, TSF sync, LEDs, 40MHz and 5GHz txpower
compensation, RT3593/RT5390/RT5592 specific paths.

## Firmware

The driver loads `rt2870.bin` (8KB; the first half is used by
RT2860/RT2870/RT3070, the second half by RT3071/RT3072).

A copy is **embedded** in this package (`firmware/rt2870.bin`, unmodified) so
that monitor mode works out of the box. It is redistributed under Ralink
Technology Corporation's binary redistribution terms, which require the
copyright notice and disclaimer to ship with it: that text is
`firmware/LICENSE` and must stay next to the blob in the source tree and in any
binary distribution.

Users can override the embedded copy with `BETTERCAP_WIFI_FIRMWARE` or by
placing a file in one of the standard firmware locations; the embedded blob is
the last resort.

Upstream source of the blob: `linux-firmware` (`rt2870.bin`), sha256
`251b8918391eac6415d60dca239e415aad0177e885376f2a17782e64fcbbe317`.
