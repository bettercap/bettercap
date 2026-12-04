# Userland WiFi — branch status and roadmap

Hand-off document for `feature/radio`. It describes what exists, what was
verified on hardware, what is still missing, and how to add the next card
without re-deriving any of it.

Last updated after the RTL8922AU monitor port and the USB registry comparison.

## Scope of the branch

bettercap gets a second radio backend that drives the WiFi chip directly over
USB instead of going through the operating system's wireless stack. That is
what makes monitor mode **and frame injection** available on macOS and Windows,
where the kernel path cannot inject at all, and it removes the dependency on
`iw`/`iwlist`/nl80211 quirks on Linux.

The kernel/libpcap path remains the default on Linux for any card that has a
normal driver. It keeps its commands, events and REST output, with the changes
listed below.

## Changes for existing wifi users

These apply to ordinary kernel interfaces too and belong in the release
changelog.

- **Injection commands need `wifi.recon on`.** `wifi.deauth`, `wifi.assoc`,
  `wifi.probe`, `wifi.fake_auth` and `wifi.channel_switch_announce` used to open
  the interface on their own when recon was off. They now return
  `this command requires wifi.recon on`, as `wifi.ap` always did. A caplet that
  injects after `wifi.recon off` has to keep recon running.
- **Injection is refused up front where it cannot work.** On a radio that
  cannot transmit (the macOS kernel driver, a pcap file, a receive-only USB
  driver) these commands fail with one error instead of one per frame.
- **`wifi.txpower` is applied in dBm.** The value was handed to `iw` as mBm, so
  the default `30` asked for 0.3 dBm. It now asks for 30 dBm, within what the
  regulatory domain allows. The parameter accepts `default`, `auto`, a number
  or `<n>dBm`. `0` and `auto` select automatic power and `0dBm` an explicit
  zero. A kernel driver that rejects the request logs a warning and recon
  starts anyway. Without `iw` or `iwconfig` (macOS, Windows) the default and
  automatic settings are skipped silently.
- **`wifi.show` no longer opens the interface** when recon has not been started.
- **Packet statistics count the wifi interface** even when it is not the
  session interface.

Non-goals (deliberate, they keep each port tractable): STA/AP/IBSS state
machines, association logic, rate control, crypto/key offload, aggregation,
beaconing, 40/80/160 MHz, LEDs. Bettercap already owns 802.11 parsing and
crafting in `packets/`.

## Architecture

```
modules/wifi            existing module, unchanged commands/events/REST/caplets
  └─ network.Radio      new seam: kernel backend OR userland backend
       ├─ network/radio_kernel.go     previous code moved verbatim (libpcap)
       └─ network/usr                 userland backend
            ├─ driver.go              Driver contract (Prepare/Open/Channels/
            │                         SetChannel/InjectFrame/Frames/Close)
            ├─ radio.go               network.Radio impl, USB enumeration,
            │                         synthetic Endpoint, capability mapping
            ├─ handle.go              adapts a driver to network.Handle so
            │                         gopacket + WritePacketData are untouched
            ├─ radiotap.go            synthesizes the radiotap bettercap reads
            ├─ firmware/              embedded-vs-external asset policy
            └─ chips/
                 ├─ ar9271/          Atheros HTC/WMI monitor receiver
                 ├─ run/             Ralink RT2xxx/RT3xxx (ISC source)
                 ├─ mt76/            MediaTek MT76 (per-file sources in PROVENANCE.md)
                 ├─ mt792x/          MediaTek Connac2 and Connac3 USB monitor receivers
                 ├─ rt2500usb/       firmware-free Ralink RT2570
                 ├─ rtl8187/         firmware-free Realtek RTL8187L/B
                 ├─ rtl8812au/       Realtek 8812AU/8821AU, 8188EUS, 8188FTV, 8192CU, 8192EU and 8192FU family receivers
                 ├─ rtw88/           RTL8822BU, RTL8821CU and RTL8822CU monitor receivers
                 ├─ rtw89/           RTL8922AU monitor receiver
                 └─ all/             blank imports, compiled by default
cmd/wifiprobe           bring-up/validation tool (prepare, RX, TX counter)
tools/regtable/         C header -> Go register/table generators
```

Everything below the radio only needs radiotap + 802.11 bytes, which is why
adding a chip does not touch discovery, handshakes, state, events or REST.

## Progress by card

| Card | Package | Status | Verified on hardware |
|---|---|---|---|
| Ralink RT2870/RT3070 | `chips/run` | Firmware embedded, RX, TX and hopping on the reference adapter. The two D-Link RT3070/3072 IDs support receive-only capture | **yes** — RT3070 `148f:3070` |
| Ralink RT3572 | `chips/run` | ported (dual-band, PLL/LDO, 5GHz tuning) | no device |
| MediaTek MT7601U | `chips/mt76` | 17 USB IDs, 2.4 GHz monitor capture. The 15 additional IDs use receive-only profiles | emulated cold firmware upload, warm startup and shared-ID silicon selection. Physical check pending |
| MediaTek MT7610U | `chips/mt76` | 24 USB IDs, including MT7630/7650 composite boards and one shared ID. 20 MHz capture on board-supported bands | emulated Archer T1U 5 GHz startup and MT7630 2.4 GHz tuning. Physical check pending |
| MediaTek MT7612U | `chips/mt76` | 15 USB IDs, external two-stage firmware, receive-only monitor and 20 MHz tuning on board-supported bands | emulated cold start, dual-band capture path and single-band warm reopen. Physical check pending |
| Ralink RT5370 | `chips/run` | `148f:5370` with RT5390 silicon and RF5370, receive-only monitor, channels 1–14 | emulated firmware boot, RF tuning and RX. Physical check pending |
| Ralink RT5372 | `chips/run` | 4 USB IDs with RT5392 silicon and RF5372, receive-only monitor, channels 1–14 | emulated dual-chain eFUSE board, tuning and RX. Physical check pending |
| Ralink RT5572 | `chips/run` | `148f:5572` with RT5592 silicon, 20 MHz receive on 38 primary channels across 2.4 and 5 GHz | emulated 20/40 MHz crystal boards, single/dual-chain gain, channel hopping and 24-byte RXWI. Physical check pending |
| Ralink RT2500USB (RT2570) | `chips/rt2500usb` | 29 USB IDs, six RF variants, firmware-free receive and hopping on channels 1–14 | emulated Buffalo/Nintendo board, cold open, hop, capture, disconnect and warm reopen. Physical check pending |
| MediaTek MT7921AU | `chips/mt792x` | five USB IDs, external MT7961 firmware, factory-selected receiver paths, 20 MHz capture on board-supported 2.4 and 5 GHz channels | emulated firmware startup, all 39 tunes, capture, failed retune, unplug and warm reopen. Physical verification pending |
| MediaTek MT7925AU | `chips/mt792x` | two USB IDs, external MT7925 firmware, Connac3 monitor receive and 20 MHz tuning on board-supported 2.4 and 5 GHz channels | emulated firmware startup, dual-chain signal combining, all 39 tunes, capture, failed retune, unplug and warm reopen. Physical verification pending |
| Atheros AR9271 | `chips/ar9271` | 18 USB IDs, HTC firmware boot, factory gain selection, 20 MHz monitor capture and channel tuning on channels 1–14 | emulated cold boot, calibration, warm reopen, channel changes and disconnect. Physical capture pending |
| Realtek RTL8187L/B | `chips/rtl8187` | 21 USB IDs, RTL8225 and RTL8225z2 RF, monitor reception and hopping on channels 1–14 | emulated L, native B and early B with an L USB ID. Physical capture pending |
| Realtek RTL8188EUS | `chips/rtl8812au` | 13 USB IDs, embedded firmware, receive-only capture and 20 MHz tuning on channels 1–14 | emulated factory eFuse, cold start, aggregate RX, hopping and warm reopen. Physical check pending |
| Realtek RTL8192CU / RTL8188CU / RTL8188RU | `chips/rtl8812au` | 72 USB IDs, board-selected TSMC and UMC firmware, one or two receive chains and 20 MHz capture on channels 1–14 | emulated single- and dual-chain capture, calibration, hopping, cold start and warm reopen. Physical check pending |
| Realtek RTL8188FTV | `chips/rtl8812au` | `0bda:f179`, embedded firmware, 20 MHz capture on channels 1–14 | emulated cold start, hopping, aggregate RX and warm reopen. OpenBSD RF program matches wifit3 cut B. Physical verification and other cuts' RF tuning pending |
| Realtek RTL8192EU / RTL8191EU | `chips/rtl8812au` | 7 USB IDs, embedded firmware, two receive chains and 20 MHz capture on channels 1–14 | emulated both board variants, firmware retry, calibration, hopping, capture, disconnect and warm reopen. Physical check pending |
| Realtek RTL8192FU | `chips/rtl8812au` | 6 USB IDs, embedded firmware, factory gain trim and dual-chain 20 MHz capture on channels 1–14 | emulated D-Link RFE 5 and external-PA RFE 7, cold and warm opens, channel hopping, receive gain and disconnect. Physical check pending |
| Realtek RTL8812AU | `chips/rtl8812au` | 34 USB IDs, board-specific RF programs and receive-only 20 MHz capture on 39 channels | emulated cold boot, both RF paths, aggregate RX, hopping and warm reopen. Physical check pending |
| Realtek RTL8821AU (RTL8811AU) | `chips/rtl8812au` | 26 USB IDs, vendor-class WLAN interface selection and receive-only 20 MHz capture on 39 channels | emulated power-on, one-chain tuning, capture, failed setup, unplug and warm reopen. Physical check pending |
| Realtek RTL8822BU | `chips/rtw88` | 36 USB IDs, three-bulk-OUT boards, cold firmware boot, dual-chain calibration and 20 MHz monitor capture on 39 channels | emulated firmware startup, receiver calibration, hopping, unplug and reopen. Radio programs match all 20 RF front ends across six cuts. Types 12, 18 and 19 use an external calibration asset. Physical capture pending |
| Realtek RTL8814AU | `chips/rtl8812au` | 14 USB IDs, cold firmware boot, four-path RF calibration and 20 MHz monitor capture on 39 channels | emulated eFuse, USB 2 and SuperSpeed antenna configurations, firmware DMA, PHY program selection, dual-band capture, hopping, disconnect and warm reopen. Physical verification pending |
| Realtek RTL8821CU | `chips/rtw88` | 14 USB IDs, vendor-class WLAN selection, firmware 24.8 and single-chain 20 MHz monitor capture on 39 channels | emulated cold boot, antenna switching, hopping, capture, unplug and reopen. PHY programs match 4,096 cut and factory RFE combinations. Physical capture pending |
| Realtek RTL8822CU | `chips/rtw88` | 7 USB IDs, firmware 9.17, dual-chain 20 MHz monitor capture on 39 channels, board-selected antennas and adaptive gain | emulated cold capture, failed startup and retune, unplug and reopen. All five program tables match the reference. Physical verification pending |
| Realtek RTL8922AU | `chips/rtw89` | 19 WLAN USB IDs, embedded WLAN and baseband firmware, factory receiver calibration, 20 MHz capture on 39 channels in 2.4 and 5 GHz | USB emulation covers cold boot, channel changes, capture, failed calibration, unplug and reopen. Physical verification pending |

The parity baseline is the 25 chip packages with a `driver.py` in
[wifit3 at 2a2d91e](https://github.com/derv82/wifit3/tree/2a2d91ed908867496c76c470ae143af864b07022/src/wifit3/chips).
All 25 have Go monitor implementations. The default bettercap build registers
all 388 distinct WLAN VID/PID pairs from their `SUPPORTED_IDS` tables.
The [registry test](chips/all/all_test.go) checks every pair against its expected
chip family. Only RT3070 has an end-to-end capture on local hardware.
For a connected adapter, run `wifi.radio.show` before starting `wifi.recon`.

The RT3070 was validated end to end: firmware upload, MAC/BBP/RF init, filter
calibration, channel hopping (1/2/6/9/11 seen concurrently), `wifi.show` with
encryption/ciphers/clients/RSSI, status bar channel and stats, and transmit diagnostics. During the MT7610U port the RT3070 regression captured
34 frames in three seconds. Three factory-address probe requests incremented
the clear-on-read TX success counter by three. The earlier +20 measurement
used the failure counter.

## Firmware and asset policy

`network/usr/firmware` resolves assets with this precedence:

1. `BETTERCAP_WIFI_FIRMWARE` (single file, or a directory)
2. `BETTERCAP_WIFI_FIRMWARE_DIR`
3. the `go:embed` copy, when the license allows shipping it

Assets that are not embedded are then looked up in:

4. `/lib/firmware[/<vendor>]/`, `/usr/lib/firmware[/<vendor>]/`
5. `/usr/local/share/bettercap[/<vendor>]/`
6. user config dir, `~/.bettercap[/<vendor>]/`

An embedded image is the one the driver was tested with, so only the explicit
overrides in 1 and 2 replace it. A same-named file from a distribution's
linux-firmware package does not.

Per-family decision:

- **Ralink** (`rt2870.bin`): embedded. Ralink's terms allow unmodified binary
  redistribution with the notice; `chips/run/firmware/LICENSE` must stay with
  it.
- **Realtek RTL8812AU and RTL8821AU** (`rtl8812au_fw.bin` and `rtl8821au_fw.bin`) embed the unmodified NIC images with the accompanying Realtek notice in `chips/rtl8812au/firmware/LICENSE`.
- **Realtek RTL8822BU** embeds the unmodified 30.20 NIC image with the Realtek notice in `chips/rtw88/firmware/LICENSE`.
- **MediaTek** (`mt7601u.bin`, `mt7610e.bin`, `mt7610u.bin`): **not** embedded. MediaTek forbids distribution
  "in any form which would require these files themselves to be covered by the
  GNU GPL" and bettercap is GPL-3.0. It has to come from the distro or the user.
- Check each new vendor's terms before embedding anything; the loader supports
  both policies.

## Validated behaviour and gotchas worth keeping

- The FCS flag in the synthesized radiotap is left clear so gopacket recomputes
  the CRC; `Dot11.ChecksumValid()` then passes and `wifi.skip-broken` keeps
  working (covered by a test).
- `Radio.Channels()` returns **frequencies in MHz**, not channel numbers — the
  module uses the advertised frequencies for channel selection and reporting.
- A userland radio is not the session interface: it must call
  `network.SetInterfaceCurrentChannel` (status bar) and be included in the packet
  accounting condition, or `wifi.show` reports `ch. -1 / 0 pkts`.
- macOS: `libusb_set_auto_detach_kernel_driver` must only be called on Linux;
  on macOS it fails the config claim with `LIBUSB_ERROR_ACCESS`.
- A radio owns the USB device while open: `Stop()`/`Configure()` must release it
  or the next open fails with a busy device.
- `wifi.interface usb0` selects the radio; `-iface` must stay on the normal NIC
  (it is the session interface).
- TX is verified without a second sniffer by comparing the chip's TX counter
  (`wifiprobe -tx N`).

## Operator commands

```text
wifi.radio.show
set wifi.interface usb0
wifi.recon.channel 1
wifi.recon on
wifi.radio.info
wifi.radio.read
wifi.radio.probe
wifi.radio.write 40000000ffffffffffff020000000001ffffffffffff0000
wifi.radio.info
wifi.recon off
```

`wifi.radio.show` enumerates supported USB descriptors before the device is
claimed. The other radio commands use the adapter that recon has open.
`wifi.radio.info` returns JSON with the factory MAC, tuned channel, supported
channels and driver capabilities. `raw_tx` describes the driver. The operator
TX primitive, `wifi.radio.probe`, submits one broadcast probe for
`bettercap-tx-test` from the factory MAC. `wifi.radio.write HEX` transmits the
supplied bytes as one raw MPDU on the current channel and requires `raw_tx`;
unlike diagnostic probes, it is unavailable on receive-only and probe-only
adapters. Compare `tx_success` across two info calls to see how many successful
transmissions the chip counted.

`wifi.radio.channel` reports the tuned channel and frequency. A channel number
pins recon to that channel if it is supported and agrees with any selected AP.
`wifi.radio.txpower` reports the configured mode. The RT3070 uses factory
power and rejects absolute dBm targets. On this driver, `auto` preserves the
vendor BBP attenuation and per-rate table.

`wifi.radio.read` waits up to five seconds for the next capture and prints one
JSON object. `hex` contains the driver's 802.11 bytes without a radiotap header.
When `l2_padding` is true, `hex` includes hardware alignment bytes between
the 802.11 header and payload. The record includes the USB
selector, host timestamp in UTC, frequency in MHz, signal and noise in dBm,
rate in Mbit/s, short preamble and bad-FCS flags. Some drivers leave unavailable
measurements at zero.

`wifi.radio.write` takes contiguous hexadecimal wire-format MPDU bytes,
excluding radiotap, capture alignment padding and FCS. The command passes
the bytes through without parsing or reserializing them, while the active
driver and hardware control the channel, rate, retries and FCS.

JavaScript can pull the same object with `wifiRadioRead()` and transmit a raw
MPDU with `wifiRadioWrite(hex)`, which returns `true` on success. Each successful
read samples one new frame from the running capture. Recon receives the frame
too. A timeout, disconnect, stopped recon, invalid frame or failed transmission
produces a command error or an undefined JavaScript result.

```javascript
var frame = wifiRadioRead()
if (frame) {
    log_info(frame.radio + " received " + (frame.hex.length / 2) + " bytes at " + frame.frequency_mhz + " MHz")
}
```

## What is left for "full userland support"

Per card, in order. One card per commit.

1. **MT7610U hardware verification** — cold-start a reference adapter, capture a
   known beacon on each supported band, close and reopen, and check the TX
   success counter with `wifiprobe -tx 3`. General injection remains open.
2. **MT7612U** — run `go run ./cmd/wifiprobe -inspect-mt7612` to read the
   reference board's identity, factory MAC, RF path counts and band flags.
   Use the decimal USB bus and address from that output to start the MCU with
   `go run ./cmd/wifiprobe -boot-mt7612 BUS:ADDRESS`. Cold boot requires
   external `mt7662_rom_patch.bin` and `mt7662.bin` (for example in
   `BETTERCAP_WIFI_FIRMWARE_DIR`). A warm probe checks the running latch, DMA
   idle and MAC readiness. For capture, select the adapter listed by
   `wifi.radio.show` and start `wifi.recon`. Hardware validation should cover a
   known beacon on both bands, channel hopping, disconnect, and warm reopen.
3. **RTL8812AU** — `wifiprobe -list-rtl8812` lists connected candidates. Use
   `wifiprobe -boot-rtl8812 BUS:ADDRESS` to read the selected board's eFuse,
   start the 8051 and report its firmware version. The adapter also appears in
   `wifi.radio.show`. Select it for `wifi.recon` to capture. Physical verification
   still needs a known beacon on each band and a warm reopen, for example with
   the upstream reference ALFA AWUS036ACH (`0bda:8812`). The RTL8821AU reference
   is the ALFA AWUS036ACS (`0bda:0811`). A composite RTL8821AU (`0bda:0820`
   or `0bda:0823`) also needs an on-host check that Bluetooth remains available.
4. **RTL8188EUS** — verify a known beacon on two channels and a warm reopen with the TP-Link TL-WN722N v2/v3 (`2357:010c`). Compare receive sensitivity on TSMC and I-cut boards. For **RTL8192CU**, check a known beacon and warm reopen on the reference RTL8188CUS (`0bda:8176`), a dual-chain adapter (`0bda:8178`) and a high-PA RTL8188RU (`0bda:817f`). For **RTL8188FTV** (`0bda:f179`), compare a known beacon on channels 1 and 6 before and after a warm reopen, recording the reported silicon cut and RSSI. For **RTL8192EU**, check beacon reception and RSSI on two channels with the TP-Link TL-WN823N v2/v3 (`2357:0109`) or D-Link DWA-131 E1 (`2001:3319`). Repeat after a warm reopen and on a bonded RTL8191EU board. For **RTL8192FU**, compare known beacons on channels 1, 6 and 11 using the D-Link AN3U A1 (`2001:3328`, upstream RFE 5) and repeat after a warm reopen. Verify legacy CCK signal reporting and external-front-end switching on boards with those options.
5. **AR9271** — choose the attached adapter from `wifi.radio.show` and start `wifi.recon`. Cold firmware boot requires `htc_9271-1.4.0.fw` in `ath9k_htc/` on the firmware search path, or `BETTERCAP_WIFI_FIRMWARE` pointing at the image. To test a freshly powered board by USB address, use `wifiprobe -list-ar9271` followed by `-boot-ar9271 BUS:ADDRESS -channel 6 -timeout 3s`. The standalone `-inspect-ar9271 BUS:ADDRESS` reads the running firmware and factory EEPROM. Adding `-timeout 3s` samples a previously enabled monitor. Verify physical capture of known beacons on two channels, both gain variants, a warm reopen, and a cold boot alongside a second identical adapter.
6. **RTL8187 and RT2500USB hardware verification** — capture a known beacon on
   an RTL8187L (ALFA AWUS036H), an RTL8187B and the Buffalo/Nintendo RT2570
   (`0411:008b`). Check a second channel and repeat after closing and reopening.

Cross-cutting work after the cards exist:

- **Active monitor mode** (`Caps.ActiveMonitor`): hardware-ACKed spoofed MAC and
  ACK-gated retry, so `wifi.fake-auth`/`wifi.assoc`/deauth become reliable
  instead of fire-and-forget. The contract already has `AckInjector`; the
  capability field exists.
- **Multi-radio**: `wifi.recon` across several adapters, one dedicated to
  injection.
- **Setup helpers** with explicit consent: Linux udev/modprobe hints, Windows
  WinUSB instructions. Never automatic.
- **5 GHz / 40 MHz** where the chip supports it (the RT3572 path already tunes
  5 GHz; the module-side channel list comes from the RF table).
- **Windows/macOS CI matrix** for the driver packages once a second platform is
  exercised on hardware.

For RTL8922AU, `wifiprobe -list-rtl8922au` lists attached WLAN adapters. `-inspect-rtl8922au BUS:ADDRESS` reads the chip identity and reports the matching WLAN/baseband image. Add `-timeout 5s` to sample a monitor configured by another session. `-boot-rtl8922au BUS:ADDRESS` starts WLAN, reads the factory configuration, powers up again with both WLAN and baseband firmware, and powers down. `-phy-rtl8922au BUS:ADDRESS` also initializes both MACs and programs the baseband, RF and NCTL tables selected by the board's front end, then checks both synthesizers on channels 36 and 1. For normal capture, choose the adapter listed by `wifi.radio.show` and start `wifi.recon`.

For MT7921AU and MT7925AU, select the adapter listed by `wifi.radio.show` to start `wifi.recon`. For standalone tests, `wifiprobe -list-mt792x` lists connected candidate USB addresses. Use `-inspect-mt792x BUS:ADDRESS` to read the silicon revision and power state. Running firmware also reports its factory MAC, receive antennas and bands. Add `-timeout 5s` to sample an already configured monitor. `-boot-mt792x BUS:ADDRESS` checks a cold firmware download, queries the factory capabilities and resets WLAN. On a warm card it queries the resident firmware. The external firmware files are listed in [the MT792x driver notes](chips/mt792x/PROVENANCE.md).

For RTL8822CU, `wifiprobe -list-rtl8822cu` identifies attached adapters and `wifiprobe -inspect-rtl8822cu BUS:ADDRESS` reads the board configuration. Add `-timeout 5s` to sample a running monitor on its current channel. `wifiprobe -boot-rtl8822cu BUS:ADDRESS` boots the firmware, reads the package and antenna report and powers WLAN down. `wifiprobe -phy-rtl8822cu BUS:ADDRESS` runs the operational boot with the reported antenna paths and checks every batch of the five receiver programs. It selects the physical receive antennas, calibrates the I/Q converters on both paths and verifies both synthesizers on channel 36 and then channel 1. For `2357:0137`, USB bulk IN endpoint 5 identifies the MediaTek variant before either driver claims it.

For RTL8821CU, run `wifiprobe -list-rtl8821cu` and `wifiprobe -inspect-rtl8821cu BUS:ADDRESS`. The probe selects the WLAN interface on composite USB devices. Run `wifiprobe -boot-rtl8821cu BUS:ADDRESS` to boot the embedded firmware, read the package report and power down WLAN. `wifiprobe -phy-rtl8821cu BUS:ADDRESS` also loads the receive-chain programs and checks the channel synthesizer. For a card already in monitor mode, `wifiprobe -inspect-rtl8821cu BUS:ADDRESS -timeout 5s` samples received frames on its current channel.

For RTL8814AU, select the adapter listed by `wifi.radio.show` for `wifi.recon`. The ALFA AWUS1900 can also be selected with `wifiprobe -iface usb:0bda:8813 -channel 36 -timeout 3s`. For standalone diagnostics, use `wifiprobe -list-rtl8814au` to find the USB address, then `-inspect-rtl8814au BUS:ADDRESS` for the factory configuration. Add `-timeout 3s` to sample a monitor already running on a fixed channel. `-boot-rtl8814au BUS:ADDRESS` checks firmware startup and powers down the card. `-phy-rtl8814au BUS:ADDRESS` also programs the MAC, baseband and four RF paths, then verifies synthesizer and oscillator-trim readback.

For RTL8822BU, select the adapter listed by `wifi.radio.show` for `wifi.recon`, or use `wifiprobe -iface usb:2357:0138 -channel 36 -timeout 3s` for a TP-Link Archer T3U Plus. Preparation reads the board's RF front-end type. Types 12, 18 and 19 require `rtl8822bu-calibration.bin` on the firmware search path. Generate it using the [RTL8822BU calibration instructions](chips/rtw88/PROVENANCE.md). `wifiprobe -list-rtl8822bu` lists USB addresses for the standalone diagnostics. Use `-inspect-rtl8822bu BUS:ADDRESS` to read the factory settings, or `-boot-rtl8822bu BUS:ADDRESS` to verify firmware startup and return the card to its powered-down state. `-phy-rtl8822bu BUS:ADDRESS` also programs the MAC, gain tables and both RF paths, checks both synthesizers and powers down. With a previously configured monitor, `-inspect-rtl8822bu BUS:ADDRESS -timeout 3s` samples the current channel.

## Porting checklist (one card, one commit)

1. Pick the source: prefer permissive (FreeBSD `if_*`, `rtwn`, `if_mtw`) or
   BSD-3/GPL-2.0-or-later. Add `PROVENANCE.md` with files, license, scope.
2. Generate registers/tables with `tools/regtable/gen*.py`; never type values by
   hand. Record the command in `PROVENANCE.md`.
3. Point the driver at the shared `usr.Driver` contract; keep chip register
   protocol behind `read`/`write`/`bbp`/`rf` helpers so it is testable with a
   fake bus.
4. Implement `Prepare` (identify + ROM), `Open` (firmware + init + calibration +
   monitor), `Channels`, `SetChannel`, `InjectFrame`, `Frames`, `Close`.
5. Add unit tests for everything hardware-free: register sequences, eFUSE math,
   ROM parsing, channel writes, RX framing, TX descriptor bytes, firmware
   header/chunking.
6. Register the VID/PIDs in the chip package, import it from `chips/all`.
7. Validate on hardware: `wifiprobe -prepare`, then `-timeout`, then `-tx N`
   (counter delta), then `wifi.recon on` + `wifi.show`.
8. Commit that card alone.

## How to build and test

```sh
go build ./...                      # userland radios are in the default build
go test ./network/... ./modules/wifi/...

# In-memory checks for truncated beacon captures and USB receive records
go test ./packets -run '^$' -fuzz '^FuzzBeaconCaptureSSID$' -fuzztime=30s
go test ./network/usr/chips/mt76 -run '^$' -fuzz '^Fuzz7610ReceiveRecord$' -fuzztime=30s

go run ./cmd/wifiprobe -list
go run ./cmd/wifiprobe -iface usb0 -prepare
go run ./cmd/wifiprobe -iface usb0 -timeout 10s
go run ./cmd/wifiprobe -iface usb0 -tx 20

./bettercap -iface en0 -eval "set wifi.interface usb0; wifi.recon on; wifi.show"
```

`libusb-1.0` is required at build time (already a bettercap dependency through
the HID module) and is installed by CI and both Dockerfiles.
