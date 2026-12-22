package rtw88

// Factory RFE encodes both the PHYDM table group and the 2.4 GHz RF switch.
type frontEnd8821C struct {
	board      Board
	pkg        byte
	btg        bool
	switchWord uint32
}

func (b Board8821CU) frontEnd() frontEnd8821C {
	f := frontEnd8821C{board: b.Board, btg: true, switchWord: 0x10000077}
	f.board.RFE = b.RFE >> 3
	if b.RFE >= 0x20 && b.RFE <= 0x2f {
		f.pkg = 1
	}
	switch b.RFE {
	case 0, 1, 3, 5, 6, 0x20, 0x21, 0x23, 0x25, 0x26, 0x28, 0x29, 0x2b, 0x2d, 0x2e:
		f.btg = false
	}
	switch {
	case b.RFE >= 0x28 && b.RFE <= 0x2f:
		f.switchWord = 0x73
	case b.RFE == 4:
		f.switchWord = 0x20000077
	}
	return f
}

func (r *registers) initPHY8821C(b Board8821CU) {
	if r.err != nil {
		return
	}
	f := b.frontEnd()
	r.update(reg_cr, 1, macGates, 0)
	r.write(0xcb4, 4, f.switchWord)
	for _, row := range mac8821C {
		r.write(uint16(row.addr), 1, row.value)
		if r.err != nil {
			return
		}
	}
	// Pulse the two baseband reset lines while keeping USB analog power on.
	v := r.read(reg_sys_func_en, 1) | 4
	r.write(reg_sys_func_en, 1, v)
	r.write(reg_sys_func_en, 1, v|3)
	r.write(reg_sys_func_en, 1, v&^3)
	r.write(reg_sys_func_en, 1, v|3)
	r.write(reg_rf_ctrl, 1, 7)
	r.write(reg_wlrf1+3, 1, 7)
	r.bb(0x808, 3<<28, 0)
	tables := [][]phyWord{bb8821C[:], agc8821C[:]}
	if f.btg {
		tables = append(tables, agcBTG8821C[:])
	}
	for _, table := range tables {
		for row := range f.board.programForPackage(table, f.pkg) {
			r.write(uint16(row.addr), 4, row.value)
			if r.err != nil {
				return
			}
		}
	}
	crystal := uint32(b.CrystalCap & 0x3f)
	r.bb(0x24, 0x7e000000, crystal)
	r.bb(0x28, 0x7e, crystal)
	r.bb(0xa2c, 1<<18|1<<22, 0)
	r.loadRF(0, f.board.programForPackage(rfA8821C[:], f.pkg), 0x10cff)
	r.bb(0x808, 3<<28, 3)
}
