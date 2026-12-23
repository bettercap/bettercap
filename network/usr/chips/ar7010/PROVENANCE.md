# Atheros AR7010 with AR9280/AR9287

USB IDs, HTC service negotiation, WMI command IDs, firmware download requests
and the HTC/USB TX stream framing come from Linux `ath9k` (`htc_hst.c`,
`hif_usb.c`, `htc.h`, `wmi.h`) and `qca/open-ath9k-htc-firmware` firmware
protocol headers (ISC).

The driver performs the HTC service handshake, firmware download at the AR9271
firmware base with the AR7010 text offset (`0x906000`), family-specific EEPROM
loading and validation (the 3,256-byte AR9280 default map and the 727-byte
AR9287 HTC map at word address 256), and monitor VAP/station setup. TX uses the
`tx_mgmt_hdr`/`tx_frame_hdr` and `ATH_USB_TX_STREAM_MODE_TAG` framing from
`hif_usb_send_mgmt`. RX stream and status decoding follows the HTC receiver
framing.

The AR9280/AR9287 baseband program, gain tables, CCK FIR coefficients, PLL and
synthesizer calculations, chain masks, EEPROM modal board values, spur
mitigation and AGC/ADC/noise-floor/IQ calibration follow Linux ath9k
`ar5008_phy.c`, `ar9002_phy.c`, `ar9002_calib.c`, `ar9002_hw.c`,
`ar9002_initvals.h`, `eeprom_def.c`, `eeprom_9287.c` and `eeprom.c`.

EEPROM target powers, per-rate TX power, gain-boundary/PDADC calibration
tables, open-loop power-control reference/gain setup and temperature
compensation follow `eeprom.c`, `eeprom_def.c`, `eeprom_9287.c`, `hw.c`,
`ar9002_phy.c` and `ar9002_calib.c` in `power.go`. The Go tables in
`tables_gen.go` are generated with:

```sh
python3 tools/regtable/gen_ar7010_tables.py \
    /path/to/linux/drivers/net/wireless/ath/ath9k/ar9002_initvals.h \
    network/usr/chips/ar7010/tables_gen.go
```

Firmware `ath9k_htc/htc_7010-1.4.0.fw` (or `htc_7010.fw`) is an external asset.
