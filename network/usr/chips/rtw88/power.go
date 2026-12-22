package rtw88

import "time"

const (
	powerWrite = iota
	powerPoll
	powerDelay
)

type powerStep struct {
	reg                   uint16
	cuts, op, mask, value byte
}

func (r *registers) sequence(steps []powerStep, cuts byte) {
	for _, s := range steps {
		if r.err != nil {
			return
		}
		if s.cuts&cuts == 0 {
			continue
		}
		switch s.op {
		case powerWrite:
			r.update(s.reg, 1, uint32(s.mask), uint32(s.value))
		case powerPoll:
			r.poll(s.reg, 1, uint32(s.mask), uint32(s.value), time.Second)
		case powerDelay:
			unit := time.Microsecond
			if s.value == 1 {
				unit = time.Millisecond
			}
			r.delay(time.Duration(s.reg) * unit)
		}
	}
}

func (r *registers) wake() {
	rpwm := r.read(reg_rpwm, 1)
	if r.read(reg_mcufw_ctrl, 2) == 0xc078 {
		r.write(reg_rpwm, 1, (rpwm^0x80)&0x80)
	}
}

func (r *registers) powerOff(cut byte) {
	r.wake()
	r.sequence(disable8822B[:], 1<<(cut+1))
}

func (r *registers) powerOn(cut byte) {
	if cut == 3 { // D-cut SuperSpeed PHY workaround
		r.write(0xff0d, 1, 0x41)
		r.write(0xff0e, 1, 0xa8)
		r.write(0xff0c, 1, 0x81)
	}
	r.preparePower()

	r.wake()
	if r.read(reg_cr, 1) != 0xea && r.read(reg_sys_status1+1, 1)&1 == 0 {
		r.powerOff(cut)
		r.wake()
	}
	r.sequence(enable8822B[:], 1<<(cut+1))
	r.update(reg_sys_status1+1, 1, 1, 0)
	r.read(reg_sw_mdio+3, 1)
	r.enablePlatform(0xdc)
}

func (r *registers) preparePower() {
	r.write(reg_rsv_ctrl, 1, 0)
	if r.read(reg_sys_cfg2+3, 1) == 0x20 {
		r.update(0xfe5b, 1, 0x10, 0x10)
	}
	r.update(reg_pad_ctrl1, 4, 3<<28, 3<<28)
	r.update(reg_led_cfg, 4, 3<<25, 0)
	r.update(reg_gpio_muxcfg, 4, 4, 4)
	r.update(reg_sys_func_en, 1, 3, 0)
	r.update(reg_rf_ctrl, 1, 7, 0)
	r.update(reg_wlrf1, 4, 7<<24, 0)
}

func (r *registers) enablePlatform(clocks uint32) {
	r.update(reg_cpu_dmem_con, 4, 1<<16, 1<<16)
	r.update(reg_sys_func_en+1, 1, clocks, clocks)
	r.disableFlashBoot()
}

func (r *registers) disableFlashBoot() {
	v := r.read(reg_mcufw_ctrl, 4)
	if v&(1<<20) != 0 {
		r.write(reg_mcufw_ctrl, 4, v&^(1<<20))
		r.update(reg_gpio_muxcfg, 4, 1<<19, 0)
	}
}
