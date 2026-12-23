# Userland WiFi radios

bettercap can drive supported USB WiFi adapters directly, without the operating
system's wireless stack. That is how the same code path gives monitor mode and
frame injection on Linux, macOS and Windows.

## Building

Userland radios are part of the default build: no build tag is required.

```sh
go build ./...
```

The drivers and their embedded firmware add about 5 MB to the binary.

`libusb-1.0` is required at build time (it is already a bettercap dependency
through the HID module): `libusb-1.0-0-dev` on Debian/Ubuntu, `libusb` on
Homebrew, vcpkg/WinUSB on Windows.

## Using

Run `wifi.radio.show` to see which supported USB adapters are connected. You
can run it before selecting an interface, while recon is off, or while an adapter
is in use. Each row gives the selector for that physical adapter, its USB ID,
driver name and bus address. The indices can change when adapters are plugged
or unplugged.

```
wifi.radio.show
set wifi.interface usb0
wifi.recon on
wifi.show
```

You can also select by USB ID, for example `set wifi.interface usb:148f:3070`.
Use the individual `usbN` selectors when identical adapters are connected.

Everything else is unchanged: the same handlers, events, REST API, caplets and
`.pcap` handshake output.

Note that `-iface` is the *session* interface (the one used for LAN modules), so
keep it on your normal NIC and select the radio through the module:

```sh
bettercap -iface en0 -eval "set wifi.interface usb0; wifi.recon on; wifi.show"
```

## Radio commands

`wifi.radio.show` lists the supported adapters that are connected and works at
any time. The other commands act on the adapter recon has open.

| Command | What it does |
|---|---|
| `wifi.radio.show` | List connected adapters with their `wifi.interface` selector, USB ID, driver and bus address. |
| `wifi.radio.info` | Print the factory MAC, tuned channel, supported channels and driver capabilities as JSON. |
| `wifi.radio.channel [CHANNEL]` | Show the tuned channel, or tune to a supported channel and pin recon to it. |
| `wifi.radio.txpower [DBM\|auto]` | Show the TX power mode, set a fixed power or restore the factory-calibrated one. |
| `wifi.radio.read` | Wait up to five seconds for the next captured frame and print it as JSON. |
| `wifi.radio.probe` | Send one broadcast probe request from the factory MAC on the current channel. |
| `wifi.radio.write HEX` | Transmit the given bytes as one raw MPDU, without radiotap header or FCS. |

`wifi.radio.read` returns the 802.11 bytes in `hex` together with the selector,
a UTC timestamp, the frequency in MHz, signal and noise in dBm, the rate in
Mbit/s and the short-preamble, `l2_padding` and `bad_fcs` flags. When
`l2_padding` is true, `hex` includes the hardware alignment bytes between the
802.11 header and its payload. Drivers leave a measurement they do not have at
zero. Recon receives the same frame.

`wifi.radio.write` passes the bytes through without parsing them: the driver
and the hardware choose the rate, retries and FCS. It needs an adapter whose
`wifi.radio.info` reports `raw_tx`. To check a transmission without a second
sniffer, compare `tx_success` in two `wifi.radio.info` calls.

Scripts get the same primitives as `wifiRadioRead()`, `wifiRadioWrite(hex)`,
`wifiRadioChannel([channel])` and `wifiRadioTxPower([dbm|"auto"])`.

```javascript
var frame = wifiRadioRead()
if (frame) {
    log_info(frame.radio + " received " + (frame.hex.length / 2) + " bytes at " + frame.frequency_mhz + " MHz")
}
```

## Requirements

- The kernel driver must not own the device. On Linux the driver asks libusb to
  auto-detach it; a chip that was initialized by the kernel may still need a
  replug. `modprobe -r rt2800usb` (or a blacklist entry) avoids surprises.
- Some families need a firmware file that bettercap cannot ship, see below.
- Transfer heavy work draws more current than a laptop USB port may allow;
  use a powered hub.

## Firmware

Ralink and Realtek firmware is embedded in the binary under the vendors'
binary redistribution terms, so nothing has to be installed. The notices are
in each driver's `firmware/LICENSE` and ship with every release as
`firmware-notices`. MediaTek and Atheros firmware is not embedded and has to
be installed by the distribution or the user. MediaTek's terms do not allow
shipping it inside a GPL binary.

An asset is looked up in this order:

1. `BETTERCAP_WIFI_FIRMWARE`, a single file or a directory
2. `BETTERCAP_WIFI_FIRMWARE_DIR`
3. the embedded copy
4. `/lib/firmware[/<vendor>]/` and `/usr/lib/firmware[/<vendor>]/`
5. `/usr/local/share/bettercap[/<vendor>]/`
6. the user configuration directory and `~/.bettercap[/<vendor>]/`

An embedded image is the one its driver is tested with, so only the explicit
overrides in 1 and 2 replace it. A same-named file from a distribution's
linux-firmware package does not.

## Supported devices

Every driver captures in monitor mode on 20 MHz channels and hops. Transmit
support is listed per family. The RT3070 (`148f:3070`) is the reference adapter
the stack was developed against.

| Package | Chips | Bands | Firmware | Transmit |
|---|---|---|---|---|
| `run` | Ralink RT2870, RT3070, RT3572 | 2.4 GHz, 5 GHz on RT3572 | embedded | raw frames |
| `run` | Ralink RT5370, RT5372, RT5572 | 2.4 GHz, 5 GHz on RT5572 | embedded | raw frames |
| `rt2500usb` | Ralink RT2570 | 2.4 GHz | none | raw frames |
| `mt76` | MediaTek MT7601U | 2.4 GHz | `mediatek/mt7601u.bin` | raw frames |
| `mt76` | MediaTek MT7610U, MT7630, MT7650 | 2.4 and 5 GHz | `mediatek/mt7610e.bin` or `mt7610u.bin` | raw frames |
| `mt76` | MediaTek MT7612U | 2.4 and 5 GHz | `mediatek/mt7662_rom_patch.bin` and `mt7662.bin` | raw frames |
| `mt792x` | MediaTek MT7921AU | 2.4 and 5 GHz | `WIFI_MT7961_patch_mcu_1_2_hdr.bin` and `WIFI_RAM_CODE_MT7961_1.bin` | raw frames |
| `mt792x` | MediaTek MT7925AU | 2.4 and 5 GHz | `WIFI_MT7925_PATCH_MCU_1_1_hdr.bin` and `WIFI_RAM_CODE_MT7925_1_1.bin` | raw frames |
| `mt7663u` | MediaTek MT7663U | 2.4 and 5 GHz | `mediatek/mt7663pr2h_rebb.bin` and `mediatek/mt7663_n9_rebb.bin` | raw frames |
| `ar9271` | Atheros AR9271 | 2.4 GHz | `ath9k_htc/htc_9271-1.4.0.fw` | raw frames |
| `ar7010` | Atheros AR7010 + AR9280/AR9287 | 2.4 and 5 GHz | `ath9k_htc/htc_7010-1.4.0.fw` or `htc_7010.fw` | raw frames |
| `rt73usb` | Ralink RT2571W, RT2671 | 2.4 GHz | `rt73.bin` | raw frames |
| `rtl8187` | Realtek RTL8187L, RTL8187B | 2.4 GHz | none | raw frames |
| `rtl8812au` | Realtek RTL8188EUS, RTL8188FTV, RTL8192CU, RTL8188CU, RTL8192EU, RTL8192FU | 2.4 GHz | embedded | raw frames |
| `rtl8812au` | Realtek RTL8812AU, RTL8821AU, RTL8814AU | 2.4 and 5 GHz | embedded | raw frames |
| `rtw88` | Realtek RTL8822BU, RTL8821CU, RTL8822CU | 2.4 and 5 GHz | embedded | raw frames |
| `rtw89` | Realtek RTL8922AU | 2.4 and 5 GHz | embedded | raw frames |
| `rtl8852` | Realtek RTL8852AU, RTL8852BU | 2.4 and 5 GHz | `rtw8852a_fw.bin` / `rtw8852b_fw-1.bin` | raw frames |

RTL8822BU boards with RF front-end types 12, 18 and 19 also need the
`rtl8822bu-calibration.bin` asset described in
[the rtw88 notes](chips/rtw88/PROVENANCE.md). The registry holds 502 USB IDs,
and [a test](chips/all/all_test.go) checks each of them against its chip
family. Where every source file and table of a driver comes from is recorded in
its `PROVENANCE.md`.

## Architecture

```
modules/wifi            commands, events, REST and caplets
  └─ network.Radio      the seam between the module and a radio backend
       ├─ network/radio_kernel.go     an operating system interface, through libpcap
       └─ network/usr                 a USB adapter driven directly
            ├─ driver.go              the Driver contract
            ├─ radio.go               network.Radio, USB enumeration, capabilities
            ├─ handle.go              adapts a driver to network.Handle for gopacket
            ├─ radiotap.go            synthesizes the radiotap header bettercap reads
            ├─ firmware/              firmware and asset lookup
            └─ chips/                 one package per chip family, all/ imports them
cmd/wifiprobe           bring-up and diagnostic tool
tools/regtable/         C header to Go register and table generators
```

The contract a driver implements is in `network/usr/driver.go`. It is
deliberately small (prepare, open, channels, set channel, inject, frames,
close) because 802.11 parsing and crafting already live in `packets/`. Adding a
chip does not touch discovery, handshakes, events or REST.

- The radio owns the USB device while it is open. `Radio.Channels()` returns
  frequencies in MHz, since channel numbers overlap between bands.
- The synthesized radiotap header leaves the FCS flag clear, so gopacket
  recomputes the CRC and `wifi.skip-broken` keeps working. A frame the hardware
  flagged as damaged carries the bad-FCS flag.
- `libusb_set_auto_detach_kernel_driver` is only used on Linux. On macOS it
  fails the configuration claim.

## Adding a driver

1. Pick a permissively licensed or GPL-2.0-or-later source and record its
   files, license and scope in a `PROVENANCE.md`.
2. Generate registers and tables with `tools/regtable/gen*.py` instead of typing
   values, and record the command.
3. Keep the chip's register protocol behind read and write helpers so it can be
   tested against a fake bus.
4. Implement `Prepare` (identify the chip, read the ROM), `Open` (firmware,
   init, calibration, monitor mode), `Channels`, `SetChannel`, `InjectFrame`,
   `Frames` and `Close`.
5. Test everything that needs no hardware: register sequences, eFUSE math, ROM
   parsing, channel writes, RX framing, TX descriptors, firmware headers.
6. Register the USB IDs in the chip package and import it from `chips/all`.
7. Bring the adapter up with `wifiprobe`, then run `wifi.recon on`.

```sh
go test ./network/... ./modules/wifi/...

# In-memory checks for truncated beacon captures and USB receive records
go test ./packets -run '^$' -fuzz '^FuzzBeaconCaptureSSID$' -fuzztime=30s
go test ./network/usr/chips/mt76 -run '^$' -fuzz '^Fuzz7610ReceiveRecord$' -fuzztime=30s

go run ./cmd/wifiprobe -list
go run ./cmd/wifiprobe -iface usb0 -prepare
go run ./cmd/wifiprobe -iface usb0 -timeout 10s
go run ./cmd/wifiprobe -iface usb0 -tx 20
```
