package rtw88

import (
	"context"
	"errors"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
)

func (r *registers) powerOn8821C(b Board8821CU) {
	r.preparePower()
	r.read(reg_sys_cfg1+2, 1)
	r.wake()
	if r.read(reg_cr, 1) == 0xea || r.read(reg_sys_status1+1, 1)&1 != 0 {
		r.sequence(enable8821C[:], 0xff)
		r.update(reg_sys_status1+1, 1, 1, 0)
		r.read(reg_sw_mdio+3, 1)
	}
	r.enablePlatform(0xd8)
	r.parkAntenna8821C(b)
}

// Park the shared switch for Bluetooth before firmware assumes control.
func (r *registers) parkAntenna8821C(b Board8821CU) {
	if !b.Bluetooth {
		return
	}
	r.update(reg_sys_func_en, 2, 3, 3)
	r.update(0x73, 1, 4, 0)
	switch b.RFE & 31 {
	case 5, 6, 13, 14: // No external antenna switch.
	default:
		r.update(0x4e, 1, 0x80, 0)
		r.update(0x4f, 1, 1, 1)
		r.write(0xcb4, 1, 0x77)
		polarity := uint32(0x10)
		switch b.RFE & 31 {
		case 3, 4, 11, 12:
			polarity = 0x20
		} // AUX
		r.update(0xcb7, 1, 0x30, polarity)
		r.update(0x67, 1, 0x20, 0x20)
		r.update(0x67, 1, 0x10, 0x10)
	}
	r.write(0x6c0, 4, 0x55555555)
	r.write(0x6c4, 4, 0x55555555)
	r.write(0x6c8, 4, 0xffffff)
	r.write(0x6cc, 1, 0x13)
	r.write(0xfe08, 1, uint32(b.SingleAntennaPath^1))
}

func (r *registers) powerOff8821C(b Board8821CU) {
	if b.Bluetooth {
		r.write(0xaa, 2, 0x8000)
	}
	r.wake()
	r.sequence(disable8821C[:], 0xff)
}

// Read the package selection reported by the running MCU. The first board
// command uses package zero because the report is not available until then.
func (r *registers) readPackage8821C(b Board8821CU, fw microcode, send sendFirmware) byte {
	r.powerOn8821C(b)
	r.write(reg_c2hevt_msg_normal, 1, 0xfd)
	r.parkAntenna8821C(b)
	r.download(fw, send)
	r.initQueues(fifo8821C, 1)
	r.sendRadioInfo(b.Board, fifo8821C, fwRadioInfo{phyRF: 4, antennas: 0x11}, send)
	report := r.capabilityReport()
	return report[4] >> 4 & 7
}

func (r *registers) capabilityReport() [13]byte {
	r.poll(reg_c2hevt_msg_normal, 1, 0xff, 0x19, time.Second)
	var report [13]byte
	for i := range report {
		report[i] = byte(r.read(reg_c2hevt_msg_normal+2+uint16(i), 1))
	}
	r.write(reg_c2hevt_msg_normal, 1, 0)
	return report
}

func boot8821C(ctx context.Context, u *usr.USB, fw microcode, send sendFirmware, checkPHY bool) (Board8821CU, error) {
	b, err := Inspect8821CU(ctx, u)
	if err != nil {
		return b, err
	}
	if err := ctx.Err(); err != nil {
		return b, err
	}
	r := registers{ctx: ctx, usb: u}
	b.PackageType = r.readPackage8821C(b, fw, send)
	if checkPHY {
		r.initPHY8821C(b)
	}
	cleanup := registers{ctx: context.Background(), usb: u}
	cleanup.powerOff8821C(b)
	return b, errors.Join(r.err, cleanup.err)
}

// CheckFirmware8821CU downloads the three NIC memory segments, waits for the
// capability report and powers down the WLAN side of the USB device.
func CheckFirmware8821CU(ctx context.Context, u *usr.USB) (Board8821CU, uint16, uint16, error) {
	return check8821CU(ctx, u, false)
}

// CheckPHY8821CU also initializes the single receive chain and checks RF18.
func CheckPHY8821CU(ctx context.Context, u *usr.USB) (Board8821CU, uint16, uint16, error) {
	return check8821CU(ctx, u, true)
}

func check8821CU(ctx context.Context, u *usr.USB, checkPHY bool) (Board8821CU, uint16, uint16, error) {
	if err := checkLayout(u); err != nil {
		return Board8821CU{}, 0, 0, err
	}
	fw, err := load8821C()
	if err != nil {
		return Board8821CU{}, 0, 0, err
	}
	send, err := firmwarePipe(u)
	if err != nil {
		return Board8821CU{}, 0, 0, err
	}
	b, err := boot8821C(ctx, u, fw, send, checkPHY)
	return b, fw.major, fw.minor, err
}

func load8821C() (microcode, error) {
	img, err := firmware.Load("rtl8821cu_fw_nic.bin", nic8821C, "rtw88")
	if err != nil {
		return microcode{}, err
	}
	return parse8821C(img.Data)
}
