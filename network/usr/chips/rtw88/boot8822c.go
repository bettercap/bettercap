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

func (b Board8822CU) radioInfo() fwRadioInfo {
	paths := byte(0x33)
	switch {
	case b.AntennaCount == 1:
		paths = 0x22
	case !b.TwoChains && b.AntennaCount != 0:
		paths = 0x11
	}
	// Keep the hardware report when the factory mask would disconnect
	// either side of the RF switch.
	if mask := paths & b.PathBitmap; mask>>4 != 0 && mask&15 != 0 {
		paths = mask
	}
	info := fwRadioInfo{phyRF: 4, antennas: paths, pkg: b.PackageType}
	switch paths {
	case 0x33:
		info.phyRF, info.mailboxRF = 2, 2
	case 0x13, 0x23:
		info.phyRF, info.mailboxRF = 0, 1
	}
	return info
}

func boot8822C(ctx context.Context, u *usr.USB, fw microcode, send sendFirmware) (Board8822CU, error) {
	b, err := Inspect8822CU(ctx, u)
	if err != nil {
		return b, err
	}
	return report8822C(ctx, u, b, fw, send)
}

func report8822C(ctx context.Context, u *usr.USB, b Board8822CU, fw microcode, send sendFirmware) (Board8822CU, error) {
	if err := ctx.Err(); err != nil {
		return b, err
	}
	r := registers{ctx: ctx, usb: u}
	r.powerOn8822C(b.Cut)
	r.write(reg_c2hevt_msg_normal, 1, 0xfd)
	r.cycle8822C(b.Board, fw, send, 0, fwRadioInfo{phyRF: 4, antennas: 0x11})
	report := r.capabilityReport()
	b.PackageType, b.HardwareSubtype, b.AntennaCount = report[4]>>4&7, report[5]>>4, report[6]>>5
	return b, errors.Join(r.err, shutdown8822C(u))
}

func (r *registers) cycle8822C(b Board, fw microcode, send sendFirmware, boundary uint32, info fwRadioInfo) {
	r.downloadAt(fw, send, boundary)
	r.initQueues(fifo8822C, 1)
	// The hardware and firmware must agree that the new 1 KiB ring is empty.
	write, read := r.read(0x10d4, 4)&0x3ffff, r.read(0x10d0, 4)&0x3ffff
	if r.err == nil && write != read && read != write+1024 {
		r.err = errors.New("RTL8822CU firmware command ring is not empty")
	}
	r.sendRadioInfo(b, fifo8822C, info, send)
}

func shutdown8822C(u *usr.USB) error {
	off := registers{ctx: context.Background(), usb: u}
	off.write(0xaa, 2, 0x8000)
	off.powerOff8822C()
	return off.err
}

// CheckFirmware8822CU verifies the internal firmware transfer and returns
// the package and antenna capabilities advertised by the running MCU.
func CheckFirmware8822CU(ctx context.Context, u *usr.USB) (Board8822CU, uint16, uint16, error) {
	return check8822CU(ctx, u, false)
}

// CheckPHY8822CU also checks the board-selected BB, AGC, calibration and
// two RF programs against acknowledgments from the running firmware.
func CheckPHY8822CU(ctx context.Context, u *usr.USB) (Board8822CU, uint16, uint16, error) {
	return check8822CU(ctx, u, true)
}

func check8822CU(ctx context.Context, u *usr.USB, checkPHY bool) (Board8822CU, uint16, uint16, error) {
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
	var input readUSB
	if checkPHY {
		input, err = phyInput8822C(u)
		if err != nil {
			return Board8822CU{}, 0, 0, err
		}
	}
	b, err := boot8822C(ctx, u, fw, send)
	if err == nil && checkPHY {
		err = checkReceiver8822C(ctx, u, b, fw, send, input)
	}
	return b, fw.major, fw.minor, err
}

func checkReceiver8822C(ctx context.Context, u *usr.USB, b Board8822CU, fw microcode, send sendFirmware, read readUSB) error {
	programs, err := b.programs()
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	r := registers{ctx: ctx, usb: u}
	r.startReceiver8822C(b, fw, send, read, programs)
	return errors.Join(r.err, shutdown8822C(u))
}

func (r *registers) startReceiver8822C(b Board8822CU, fw microcode, send sendFirmware, read readUSB, programs programs8822C) {
	r.write(reg_rpwm, 1, 0)
	r.powerOn8822C(b.Cut)
	r.cycle8822C(b.Board, fw, send, fifo8822C.boundary(), b.radioInfo())
	r.initPHY8822C(b, programs, send, read)
	if r.err == nil {
		r.paths8822C(b)
		r.calibrateConverters8822C()
		r.receiverCalibration8822C()
		if b.thermalTrim[0] != 0xff {
			for path, raw := range b.thermalTrim {
				r.bb(uint16(0x3c00+path*0x1000+0x43*4), 0xf0000, uint32((raw&1)<<3|raw>>1&7))
			}
		}
		floors := agcBoundsFor8822C(programs[1])
		r.frontEnd8822C(b, 36)
		r.tune8822C(floors, 36)
		if r.err == nil {
			r.frontEnd8822C(b, 1)
			r.tune8822C(floors, 1)
		}
	}
}
