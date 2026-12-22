#!/usr/bin/env python3
"""Recreate the RTL8822CU USB receiver tables from dual-licensed Linux rtw88."""
import argparse
import struct
from pathlib import Path

from gen_rtl8822bu_tables import read_linux


def usb_program(source, name):
    symbol = "array_mp_cal_init" if name == "cal_init" else name
    rows = read_linux(source, symbol, chip="rtw8822c")
    headings = {}
    program = []
    branch = 0
    for address, value in rows:
        kind = address >> 28
        if kind in (8, 9):
            branch = address & 0x0fffffff
            cut, rfe = branch >> 24, branch & 255
            # Linux's RF tables encode A cut as 15. The BB and AGC tables
            # encode their wildcard front end as zero on cut D.
            if cut == 15:
                cut = 0
            if name in ("bb", "agc") and (cut, rfe) == (3, 0):
                rfe = 255
            target = cut << 24 | 0xffff00 | rfe
            headings.setdefault(target, len(headings))
            address = kind << 28 | target
        elif kind in (10, 11):
            branch = 0
        elif name == "rf_a" and branch in (0x5000003, 0x5000004) and address == 0x3f:
            value = {0x8d1: 0xdcb, 0x8d4: 0xdce}.get(value, value)
        program.append((address, value))
    if name == "cal_init":
        # USB closes both calibration register banks.
        program.extend([(0x1b00, 8), (0x1b08, 0), (0x1b00, 10), (0x1b08, 0)])
    header = [(0xf0000000 | target, index) for target, index in headings.items()]
    return b"".join(struct.pack("<II", *row) for row in header + program)


def generate(linux, profile, output):
    source = linux.read_text()
    if "GPL-2.0 OR BSD-3-Clause" not in source[:120]:
        raise ValueError("expected dual-licensed Realtek tables")
    output.mkdir(parents=True, exist_ok=True)
    for name in ("bb", "agc", "cal_init", "rf_a", "rf_b"):
        program = usb_program(source, name)
        filename = "rtl8822c_" + name + ".bin"
        if program != (profile / "assets" / filename).read_bytes():
            raise ValueError(f"{name} differs from the USB reference")
        (output / filename).write_bytes(program)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("linux_table", type=Path)
    parser.add_argument("profile", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    generate(args.linux_table, args.profile, args.output)
