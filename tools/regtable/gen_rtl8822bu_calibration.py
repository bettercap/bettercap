#!/usr/bin/env python3
"""Build the optional RTL8822BU RFE 12/18/19 calibration asset from a wifit3 checkout."""
import argparse
import re
import struct
from pathlib import Path

from gen_rtl8822bu_tables import TABLES, read_profile, select, selected_indices


def generate(profile):
    root = Path(__file__).resolve().parents[2]
    source = (root / "network/usr/chips/rtw88/phy_gen.go").read_text()
    corrections = {}
    for table, (_, filename, name) in enumerate(TABLES[2:]):
        body = source.split(f"var {name} = [...]phyWord{{", 1)[1].split("\n}", 1)[0]
        rows = [(int(reg, 16), int(val, 16)) for reg, val in
                re.findall(r"\{(0x[0-9a-f]+), (0x[0-9a-f]+)\}", body)]
        reference = read_profile(profile / filename)
        for rfe in (12, 18, 19):
            for cut in range(6):
                indices = selected_indices(rows, cut, rfe)
                for i, (reg, value) in zip(indices, select(reference, cut, rfe), strict=True):
                    if rows[i][0] != reg:
                        raise ValueError(f"{name} RFE {rfe} cut {cut} differs at register {i}")
                    if rows[i][1] != value:
                        key = (rfe, table, i, value)
                        corrections[key] = corrections.get(key, 0) | (1 << cut)
    return b"".join(struct.pack("<BBHI", rfe, table << 6 | cuts, i, value)
                    for (rfe, table, i, value), cuts in sorted(corrections.items()))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("profile", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    args.output.write_bytes(generate(args.profile))
