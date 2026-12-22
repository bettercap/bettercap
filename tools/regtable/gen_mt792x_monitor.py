"""Generate fixed MT792x monitor command bodies and MAC register tables.

Use a trusted checkout of the wifit3 revision in the driver's PROVENANCE.md.
Only the pure protocol and table modules are loaded, with no USB dependency.
"""
import argparse
import importlib
from pathlib import Path
import subprocess
import sys
import types


def modules(root, chip):
    directory = root / chip
    package = types.ModuleType(chip)
    package.__path__ = [str(directory.resolve())]
    sys.modules[chip] = package
    return [importlib.import_module(f"{chip}.{name}") for name in ("constants", "mcu", "txpower")]


def literal(data):
    # Fixed-size sparse initializers make the padding and field offsets explicit.
    if len(data) > 60 and sum(bool(x) for x in data) < len(data) // 2:
        entries = [f"{i}: 0x{x:02x}" for i, x in enumerate(data) if x or i == len(data) - 1]
    else:
        entries = [f"0x{x:02x}" for x in data]
    return "[]byte{" + ", ".join(entries) + "}"


def generate(root, chip, suffix):
    c, m, p = modules(root, chip)
    connac3 = suffix == "25"
    fixed = {
        "log": m.fw_log_2_host(1), "eeprom": m.set_eeprom(),
        "rts": m.set_rts_thresh() if connac3 else m.set_rts_thresh(c.MT_RTS_THRESH_DEFAULT, 0),
        "domain": m.set_channel_domain(), "awake": m.set_deep_sleep(False),
        "device": m.uni_dev_info(True), "bss": m.uni_bss_info(True),
        "enable": m.set_sniffer(True), "disable": m.set_sniffer(False),
        "filter": m.set_rxfilter(m.MT_FILTER_ENABLE | m.MT_FILTER_CONTROL | m.MT_FILTER_OTHER_BSS)
                  if connac3 else m.configure_filter(),
        "noBeacon": m.uni_bss_pm_disable() if connac3 else m.set_bss_abort(),
    }
    if connac3:
        fixed.update(thermalG=m.thermal_gband(), thermalA=m.thermal_aband())
        lists = [p.CHAN_LIST_2GHZ, p.CHAN_LIST_5GHZ, p.CHAN_LIST_6GHZ]
        power_cmd = m.MCU_UNI_CMD(c.MCU_UNI_CMD_SET_POWER_LIMIT)
    else:
        fixed.update(macEnable=m.set_mac_enable(0, True),
                     otherBeacon=m.set_rxfilter(0, m.MT7921_FIF_BIT_CLR, m.MT_WF_RFCR_DROP_OTHER_BEACON))
        lists = [p.CHAN_2GHZ, p.CHAN_5GHZ, p.CHAN_6GHZ]
        power_cmd = m.set_rate_txpower(b"")[0]
    lines = [f"var monitor{suffix} = monitorProfile{{"]
    for name, (cmd, data) in fixed.items():
        lines.append(f"{name}: command{{{cmd:#x}, {literal(data)}}},")
    lines.append(f"powerCommand: {power_cmd:#x},")
    lines.append("powerChannels: [3][]byte{" + ",".join(literal(x) for x in lists) + "},")
    lines.append("powerSKU: [2][]byte{")
    for band in range(2):
        sku = p.build_sku(band == 0) if connac3 else p._build_sku(band, 40)
        lines.append(literal(sku) + ",")
    lines.append("},")
    if not connac3:
        rx = m.set_chan_info(m.EXT_CMD_SET_RX_PATH, m.DEFAULT_CHANDEF, antenna_mask=1)
        lines.append(f"rxPath: command{{{rx[0]:#x}, {literal(rx[1])}}},")
    lines += [f"wtbl: {c.MT_WTBL_UPDATE:#x}, idxMask: {c.MT_WTBL_UPDATE_WLAN_IDX:#x},",
              f"clearCount: {c.MT_WTBL_UPDATE_ADM_COUNT_CLEAR:#x}, stations: {c.MT792x_WTBL_SIZE},"]
    lines.append("initRegs: []regChange{")
    def update(addr, mask, val):
        lines.append(f"{{{addr:#x}, {mask:#x}, {val:#x}}},")
    update(c.MT_MDP_DCR1, c.MT_MDP_DCR1_MAX_RX_LEN, 1536 << 3)
    update(c.MT_MDP_DCR0, 0, c.MT_MDP_DCR0_DAMSDU_EN)
    if not connac3:
        update(c.MT_MDP_DCR0, 0, c.MT_MDP_DCR0_RX_HDR_TRANS_EN)
    lines += ["},", "bandRegs: []regChange{"]
    def field(addr, mask, val):
        update(addr, mask, (val * (mask & -mask)) & mask)
    for band in range(2):
        field(c.MT_TMAC_CTCR0(band), c.MT_TMAC_CTCR0_INS_DDLMT_REFTIME, 63)
        update(c.MT_TMAC_CTCR0(band), 0, c.MT_TMAC_CTCR0_INS_DDLMT_VHT_SMPDU_EN | c.MT_TMAC_CTCR0_INS_DDLMT_EN)
        for addr in (c.MT_WF_RMAC_MIB_TIME0(band), c.MT_WF_RMAC_MIB_AIRTIME0(band)):
            update(addr, 0, c.MT_WF_RMAC_MIB_RXTIME_EN)
        for mask in (c.MT_MIB_TXDUR_EN, c.MT_MIB_RXDUR_EN):
            update(c.MT_MIB_SCR1(band), 0, mask)
        field(c.MT_DMA_DCR0(band), c.MT_DMA_DCR0_MAX_RX_LEN, 1536)
        update(c.MT_DMA_DCR0(band), c.MT_DMA_DCR0_RXD_G5_EN, 0)
        mask = c.MT_WTBLOFF_TOP_RSCR_RCPI_PARAM
        update(c.MT_WTBLOFF_TOP_RSCR(band), mask | c.MT_WTBLOFF_TOP_RSCR_RCPI_MODE, 3 * (mask & -mask))
    lines.append("},")
    counters = []
    for n in range(4):
        counters.extend([c.MT_TX_AGG_CNT(0, n), c.MT_TX_AGG_CNT2(0, n)])
    counters.extend([c.MT_MIB_SDR9(0), c.MT_MIB_SDR36(0), c.MT_MIB_SDR37(0)])
    lines.append("counters: []uint32{" + ",".join(hex(v) for v in counters) + "},")
    lines.append("clearTime: [2]uint32{" + f"{c.MT_WF_RMAC_MIB_TIME0(0):#x},{c.MT_WF_RMAC_MIB_AIRTIME0(0):#x}" + "},")
    if connac3:
        lines.append("rates: []regValue{")
        for i, rate in enumerate(c.BASIC_RATE_IDX):
            for reg, value in [(c.MT_WTBL_ITDR0, rate), (c.MT_WTBL_ITDR1, c.MT_WTBL_SPE_IDX_SEL),
                               (c.MT_WTBL_ITCR, c.MT_WTBL_ITCR_WR | c.MT_WTBL_ITCR_EXEC | (c.MT792x_BASIC_RATES_TBL + i))]:
                lines.append(f"{{{reg:#x},{value:#x}}},")
        lines.append("},")
    lines.append("}")
    return lines


def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--chips", type=Path, required=True)
    args.add_argument("--out", type=Path, required=True)
    cfg = args.parse_args()
    lines = ["// Code generated by tools/regtable/gen_mt792x_monitor.py; DO NOT EDIT.", "package mt792x"]
    for chip, suffix in [("mt7921au", "21"), ("mt7925au", "25")]:
        lines.extend(generate(cfg.chips, chip, suffix))
    cfg.out.write_text("\n".join(lines + [""]))
    subprocess.run(["gofmt", "-w", cfg.out], check=True)

if __name__ == "__main__":
    main()
