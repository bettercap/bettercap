# Realtek RTL8852AU/BU

USB IDs for RTL8852AU come from lwfinger/rtl8852au `os_dep/linux/usb_intf.c`
(GPL-2.0); RTL8852BU IDs come from Linux `rtw89/rtw8852bu.c` (GPL-2.0 OR
BSD-3-Clause). Register access uses the rtw89 USB vendor request ABI from
`rtw89/usb.c`.

The AX-generation TX descriptor layout follows `rtw89_core_fill_txdesc` and
`rtw89_usb_ops_tx_write`, with a 24-byte body (six dwords) and a 24-byte info
record for a 48-byte descriptor. RX v1 descriptor parsing, RSSI/rate decoding
and FCS handling follow `rtw89_core_query_rxdesc` and `rtw89_core_update_rx_status`
(`rtw89/core.c`, `rtw89/usb.c`).

Calibration in `cal.go` follows `rtw89/efuse.c`, `rtw8852a.c`,
`rtw8852b_common.c`, `rtw8852a_rfk.c` and `rtw8852b_rfk.c`: it reads the
0x580 PHYCAP physical eFuse window, parses TSSI/thermal/PA-bias trim and the
8852B power-k marker, applies thermal and PA-bias RF trim, and runs the
receive-clock (RCK) and RX DC/DC offset (RX DCK, including the 8852A AFE
path) calibrations at init and on channel changes. BB/PHY register writes use
the AX `cr_base = 0x10000` offset from `rtw89/phy.h`. Host-side IQK, DPD and
TSSI calibration tables are not included; those device-specific RFKs still
run only in firmware that supports RFK offload.

Firmware download follows `rtw89/fw.c` and the AX paths in `rtw89/mac.c`: the
driver parses legacy and multi-firmware container headers (v0/v1, dynamic
headers, checksum padding and security sections), emits the 8-byte fwcmd header
with a 24-byte AX TX body and 2020-byte FWDL chunks, and performs the AX CPU
stop/start, path-ready polling and ready-status checks. Power sequencing, USB
eFuse physical/logical map reading and MAC/BB/RF channel programming follow
`rtw89/efuse.c`, `mac.c`, `rtw8852a.c`, `rtw8852b.c`, `rtw8852b_common.c` and
`phy.c`.

Firmware `rtw8852a_fw.bin` or `rtw8852b_fw-1.bin` / `rtw8852b_fw.bin` is an
external asset loaded through the bettercap firmware search path.
