# Ralink RT73USB (RT2571W/RT2671)

USB identities, vendor request numbers, EEPROM layout, RF tables and register
sequences come from Linux `rt73usb.c`, `rt73usb.h`, `rt2x00usb.c`,
`rt2x00usb.h` and the shared rt2x00 queue helpers (GPL-2.0-or-later).

The 24-byte TX descriptor and USB alignment rule follow
`rt73usb_write_tx_desc` and `rt73usb_get_tx_data_len`. The RX descriptor parser
follows `rt73usb_fill_rxdone`. Firmware `rt73.bin` is not redistributed; load it
through the standard firmware search path. The driver currently tunes the
2.4 GHz channels 1-14 for RF5226/5225/RF2528/RF2527, matching the embedded 2.4 GHz
RF tables in the kernel driver.
