package rtl8812au

import (
	"context"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
	"github.com/google/gousb"
)

//go:embed firmware/rtl8814au_fw.bin
var nic8814 []byte

type firmware8814 struct {
	dmem, imem          []byte
	version, subversion uint16
}

func parseFirmware8814(data []byte) (firmware8814, error) {
	if len(data) < 64 || binary.LittleEndian.Uint16(data) != 0x8814 {
		return firmware8814{}, errors.New("invalid RTL8814AU firmware header")
	}
	// The two lengths exclude an eight-byte checksum trailer per region.
	dmem := uint64(binary.LittleEndian.Uint32(data[36:])) + 8
	imem := uint64(binary.LittleEndian.Uint32(data[48:])) + 8
	if dmem <= 8 || imem <= 8 || dmem+imem+64 != uint64(len(data)) || imem > 0x200000 || dmem > 0x200000 {
		return firmware8814{}, fmt.Errorf("invalid RTL8814AU firmware section sizes %d/%d", dmem, imem)
	}
	return firmware8814{dmem: data[64 : 64+dmem], imem: data[64+dmem:], version: binary.LittleEndian.Uint16(data[4:]), subversion: binary.LittleEndian.Uint16(data[6:])}, nil
}

const (
	powerWrite8814 = iota
	powerPoll8814
	powerDelay8814
)

type powerStep8814 struct {
	address         uint16
	op, mask, value byte
}

func (r *registerIO) runPower8814(steps []powerStep8814) {
	for _, s := range steps {
		if r.err != nil {
			return
		}
		switch s.op {
		case powerWrite8814:
			r.update8(s.address, s.mask, s.value)
		case powerPoll8814:
			r.poll(s.address, 1, uint32(s.mask), uint32(s.value), 100*time.Millisecond)
		case powerDelay8814:
			r.delay(time.Duration(s.address) * time.Microsecond)
		}
	}
}

func (r *registerIO) powerOn8814() {
	r.runPower8814(powerEnable8814[:])
	r.write16(0x100, 0)
	r.write16(0x100, 0x063f) // DMA and scheduler enabled, MAC TX/RX gates closed
	for i, count := range [...]uint32{0x20, 0x20, 0x20, 0x20, 0x776} {
		r.write32(uint16(0x230+i*4), count)
	}
	r.write32(0x22c, 1<<31)
	for _, reg := range [...]uint16{0x424, 0x456, 0x47a, 0x204, 0x206} {
		r.write16(reg, 0x7f6)
	}
	r.update8(0x208, 1, 1)
	r.poll(0x208, 1, 1, 0, time.Second)
	r.write32(0x20c, r.read32(0x20c)|1<<9)
}

func (r *registerIO) powerOff8814() {
	r.update8(0x100, 0xc0, 0)
	r.runPower8814(powerDisable8814[:])
}

// The reserved-page envelope carries MCU data to the internal packet buffer.
// Firmware download keeps hardware beaconing and the MAC transmit gate disabled.
func firmwarePage8814(data []byte) []byte {
	page := make([]byte, 40+len(data))
	copy(page[40:], data)
	binary.LittleEndian.PutUint16(page, uint16(len(data)))
	page[2], page[3] = 40, 0x84
	binary.LittleEndian.PutUint32(page[4:], 0x81001)
	if len(data) > 4 && data[4]&1 != 0 {
		page[3] |= 1
		page[11] = 0x3f
	}
	page[13], page[18], page[24], page[33] = 1, 0x1a, 1, 0x80
	var check uint16
	for i := 0; i < 32; i += 2 {
		check ^= binary.LittleEndian.Uint16(page[i:])
	}
	binary.LittleEndian.PutUint16(page[28:], check)
	return page
}

type send8814 func(context.Context, []byte) error

func (r *registerIO) loadRegion8814(data []byte, addr uint32, ready byte, send send8814) {
	const pageSize = 1488
	const dma = 0x1208
	const owned = 1 << 31
	for offset := 0; offset < len(data) && r.err == nil; {
		left := len(data) - offset
		n := min(left, pageSize)
		// A short last USB packet must leave room for the 40-byte envelope.
		if tail := left - n; tail > 0 && tail < pageSize && (tail+40)%64 == 0 {
			n -= 4
		}
		if r.err = r.ctx.Err(); r.err != nil {
			return
		}
		if r.err = send(r.ctx, firmwarePage8814(data[offset:offset+n])); r.err != nil {
			return
		}
		r.poll(0x205, 1, 0x80, 0x80, 100*time.Millisecond)
		r.update8(0x205, 0x80, 0x80) // W1C reserved-page acknowledgement
		r.poll(dma, 4, owned, 0, 100*time.Millisecond)
		ctrl := uint32(owned|1<<29) | uint32(n)
		if offset != 0 {
			ctrl |= 1 << 24
		} // continue checksum in this memory region
		r.write32(0x1200, 0x18780000+0x7f6*128+40)
		r.write32(0x1204, addr+uint32(offset))
		r.write32(dma, ctrl)
		r.poll(dma, 4, owned, 0, 100*time.Millisecond)
		offset += n
	}
	if status := r.read32(dma); r.err == nil && status&(1<<27) != 0 {
		r.err = fmt.Errorf("RTL8814AU firmware checksum failed for region %#x", addr)
	}
	r.update8(0x80, ready, ready)
}

func (r *registerIO) download8814(fw firmware8814, send send8814) {
	if r.err != nil {
		return
	}
	r.write16(0x80, 0x2001)
	r.update8(3, 4, 0)
	reset := r.read32(0x1080)
	r.write32(0x1080, reset&^(1<<16))
	r.write32(0x1080, reset|1<<16)
	bcn, queue := r.read8(0x550), r.read8(0x422)
	r.update8(0x101, 1, 1)
	r.write8(0x550, bcn&^8|0x10)
	r.write8(0x422, queue&^0x40)
	r.write16(0x204, 0x7f6)
	r.update8(0x205, 0x80, 0x80)
	r.loadRegion8814(fw.dmem, 0x200000, 0x60, send)
	r.loadRegion8814(fw.imem, 0, 0x18, send)
	r.write8(0x550, bcn)
	r.write8(0x422, queue)
	r.update8(0x101, 1, 0)
	r.poll(0x80, 1, 0x78, 0x78, 100*time.Millisecond)
	r.update8(0x81, 0x40, 0x40)
	r.update8(3, 4, 4)
	r.update8(0x80, 1, 0)
	r.poll(0x80, 4, 1<<15, 1<<15, 5*time.Second)
	r.write8(0x1cc, 15)
}

func (r *registerIO) checkFirmware8814(fw firmware8814, send send8814, board *Board8814AU) error {
	if err := r.ctx.Err(); err != nil {
		return err
	}
	r.powerOn8814()
	r.download8814(fw, send)
	if board != nil {
		r.phy8814(board.radioBoard())
	}
	r.cleanup((*registerIO).powerOff8814)
	return r.err
}

// CheckFirmware8814AU verifies cold firmware startup and powers the adapter down.
func CheckFirmware8814AU(ctx context.Context, u *usr.USB) (Board8814AU, uint16, uint16, error) {
	return check8814AU(ctx, u, false)
}

// CheckPHY8814AU verifies the baseband and all four RF paths and powers down the adapter.
func CheckPHY8814AU(ctx context.Context, u *usr.USB) (Board8814AU, uint16, uint16, error) {
	return check8814AU(ctx, u, true)
}

func loadFirmware8814() (firmware8814, error) {
	img, err := firmware.Load("rtl8814au_fw.bin", nic8814, "rtw88")
	if err != nil {
		return firmware8814{}, err
	}
	return parseFirmware8814(img.Data)
}

func openFirmwarePipe8814(u *usr.USB) (send8814, error) {
	if u.Intf == nil || u.Out == nil || u.Intf.Setting.Endpoints[2].TransferType != gousb.TransferTypeBulk {
		return nil, errors.New("RTL8814AU firmware requires bulk OUT endpoint 2")
	}
	ep, err := u.Out(2)
	if err != nil {
		return nil, err
	}
	if ep == nil {
		return nil, errors.New("RTL8814AU firmware endpoint 2 unavailable")
	}
	return func(ctx context.Context, p []byte) error {
		// gousb has no per-transfer timeout: an endpoint that keeps NAKing
		// would otherwise block the firmware download forever.
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		n, err := ep.WriteContext(ctx, p)
		if err == nil && n != len(p) {
			return io.ErrShortWrite
		}
		return err
	}, nil
}

func check8814AU(ctx context.Context, u *usr.USB, phy bool) (Board8814AU, uint16, uint16, error) {
	b, err := Inspect8814AU(ctx, u)
	if err != nil {
		return b, 0, 0, err
	}
	fw, err := loadFirmware8814()
	if err != nil {
		return b, 0, 0, err
	}
	send, err := openFirmwarePipe8814(u)
	if err != nil {
		return b, 0, 0, err
	}
	var board *Board8814AU
	if phy {
		board = &b
	}
	r := registerIO{ctx: ctx, usb: u, chip: rtl8814}
	err = r.checkFirmware8814(fw, send, board)
	return b, fw.version, fw.subversion, err
}
