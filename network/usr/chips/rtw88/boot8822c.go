package rtw88

import (
	"context"
	"errors"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

func (r *registers) powerOff8822C() {
	r.wake()
	r.sequence(disable8822C[:], 0xff)
}

func (r *registers) powerOn8822C(cut byte) {
	r.preparePower()
	r.wake()
	if r.read(reg_cr, 1) != 0xea && r.read(reg_sys_status1+1, 1)&1 == 0 {
		r.powerOff8822C()
		r.wake()
	}
	// All USB rows apply across cuts. Only B cut needs the LDO trim below.
	r.sequence(enable8822C[:], 0xff)
	r.update(reg_sys_status1+1, 1, 1, 0)
	r.update(reg_cpu_dmem_con, 4, 1<<16|1<<8, 1<<16|1<<8)
	r.update(reg_sys_func_en+1, 1, 0xd8, 0xd8)
	r.update(0x1103, 1, 0x0f, 0xc)
	r.disableFlashBoot()
	if cut == 1 {
		r.update(0x1018, 1, 3, 0)
	}
}

func load8822C() (microcode, error) {
	img, err := firmware.Load("rtl8822c_fw_nic.bin", nic8822C, "rtw88")
	if err != nil {
		return microcode{}, err
	}
	return parse8822C(img.Data)
}

func boot8822C(ctx context.Context, u *usr.USB, fw microcode, send sendFirmware) (Board8822CU, error) {
	b, err := Inspect8822CU(ctx, u)
	if err != nil {
		return b, err
	}
	if err := ctx.Err(); err != nil {
		return b, err
	}
	r := registers{ctx: ctx, usb: u}
	r.powerOn8822C(b.Cut)
	r.write(reg_c2hevt_msg_normal, 1, 0xfd)
	r.download(fw, send)
	r.initQueues(fifo8822C, 1)
	// The hardware and firmware must agree that the new 1 KiB ring is empty.
	write, read := r.read(0x10d4, 4)&0x3ffff, r.read(0x10d0, 4)&0x3ffff
	if r.err == nil && write != read && read != write+1024 {
		r.err = errors.New("RTL8822CU firmware command ring is not empty")
	}
	r.sendRadioInfo(b.Board, fifo8822C, fwRadioInfo{phyRF: 4, antennas: 0x11}, send)
	report := r.capabilityReport()
	b.PackageType, b.HardwareSubtype, b.AntennaCount = report[4]>>4&7, report[5]>>4, report[6]>>5
	off := registers{ctx: context.Background(), usb: u}
	off.write(0xaa, 2, 0x8000)
	off.powerOff8822C()
	return b, errors.Join(r.err, off.err)
}

// CheckFirmware8822CU verifies the internal firmware transfer and returns
// the package and antenna capabilities advertised by the running MCU.
func CheckFirmware8822CU(ctx context.Context, u *usr.USB) (Board8822CU, uint16, uint16, error) {
	if err := checkLayout(u); err != nil {
		return Board8822CU{}, 0, 0, err
	}
	fw, err := load8822C()
	if err != nil {
		return Board8822CU{}, 0, 0, err
	}
	send, err := firmwarePipe(u)
	if err != nil {
		return Board8822CU{}, 0, 0, err
	}
	b, err := boot8822C(ctx, u, fw, send)
	return b, fw.major, fw.minor, err
}
