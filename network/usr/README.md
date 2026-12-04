# Userland WiFi radios

bettercap can drive supported USB WiFi adapters directly, without the operating
system's wireless stack. That is how the same code path gives monitor mode and
frame injection on Linux, macOS and Windows.

## Building

Userland radios are part of the default build: no build tag is required.

```sh
go build ./...
```

The `run` driver and its 8KB firmware add about 60KB to the binary.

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

## Requirements

- The kernel driver must not own the device. On Linux the driver asks libusb to
  auto-detach it; a chip that was initialized by the kernel may still need a
  replug. `modprobe -r rt2800usb` (or a blacklist entry) avoids surprises.
- Firmware: `rt2870.bin` for the Ralink family is **embedded** in the binary,
  so nothing has to be installed. To override it (different card revision,
  distro blob), set `BETTERCAP_WIFI_FIRMWARE=/path/to/rt2870.bin` or point
  `BETTERCAP_WIFI_FIRMWARE_DIR` at a directory containing it. Only these
  explicit overrides replace an embedded image: a same-named file in
  `/lib/firmware/` or `~/.bettercap/` does not.
- Transfer heavy work draws more current than a laptop USB port may allow;
  use a powered hub.

## Supported devices

| Family | Chips | Firmware | Status |
|---|---|---|---|
| `run` (Ralink) | RT3070 / RT3071 / RT3072 | `rt2870.bin` (embedded) | RX/TX/hop, validated on RT3070 |
| `run` (Ralink) | RT3572 / RT5572 | `rt2870.bin` (embedded, 2nd half) | dual-band, ported from upstream, unverified |
| `mt76` (MediaTek) | MT7601U | `mt7601u.bin` (external) | 2.4 GHz RX/TX/hop, hardware validation pending |
| `mt76` (MediaTek) | MT7610U (`0e8d:7610`, `148f:7610`) | `mt7610e.bin` or `mt7610u.bin` (external) | 20 MHz monitor capture and hopping, diagnostic probes only, hardware validation pending |

For MT7610U, place the firmware under a `mediatek/` firmware directory or
set `BETTERCAP_WIFI_FIRMWARE` to a file. To check a reference adapter, start
from a cold plug, choose channels used by a known access point, and compare the
hardware success counter before and after a diagnostic probe burst.

```sh
go run ./cmd/wifiprobe -iface usb:0e8d:7610 -prepare
go run ./cmd/wifiprobe -iface usb:0e8d:7610 -channel 1 -timeout 10s
go run ./cmd/wifiprobe -iface usb:0e8d:7610 -channel 36 -timeout 10s
go run ./cmd/wifiprobe -iface usb:0e8d:7610 -channel 1 -tx 3
```

The remaining families are ported one at a time; each needs its own bring-up
session on real hardware. Firmware lookup for every driver goes through
`network/usr/firmware` (embed, then env override, then the usual paths).

The contract a driver implements is in `network/usr/driver.go`. It is
deliberately small (prepare, open, channels, set channel, inject, frames,
close) because 802.11 parsing and crafting already live in `packets/`.
