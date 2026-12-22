package rtw88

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

//go:embed firmware/rtl8822bu_fw.bin
var nic8822B []byte

//go:embed firmware/rtl8821cu_fw_nic.bin
var nic8821C []byte

//go:embed firmware/rtl8822c_fw_nic.bin
var nic8822C []byte

const fwDescSize = 48

type segment struct {
	addr uint32
	data []byte
}
type microcode struct {
	syncClock        bool // 8821C and 8822B require a clock-sync pulse during CPU reset
	major, minor     uint16
	dmem, imem, emem segment
}

func parse8822B(b []byte) (microcode, error) { return parseMicrocode(b, 0x8822, false) }
func parse8821C(b []byte) (microcode, error) { return parseMicrocode(b, 0x8821, true) }

func parse8822C(b []byte) (microcode, error) { return parseMicrocode(b, 0x8822, true) }

// These NICs use the HALMAC 64-byte header. Segment sizes omit their eight
// checksum bytes. Restrict DMA to the memory windows of the selected chip.
func parseMicrocode(b []byte, signature uint16, hasEMEM bool) (microcode, error) {
	var fw microcode
	fw.syncClock = signature == 0x8821 || !hasEMEM
	if len(b) < 64 || binary.LittleEndian.Uint16(b) != signature || (b[24]&0x10 != 0) != hasEMEM {
		return fw, fmt.Errorf("unexpected RTL%04x firmware signature or segment layout", signature)
	}
	offset := uint64(64)
	take := func(addrField, sizeField int, base, limit uint32) (segment, error) {
		addr := binary.LittleEndian.Uint32(b[addrField:]) &^ (1 << 31)
		size := uint64(binary.LittleEndian.Uint32(b[sizeField:])) + 8
		if addr != base || size <= 8 || size > uint64(limit-base) || offset+size > uint64(len(b)) {
			return segment{}, fmt.Errorf("invalid RTL%04x firmware segment at %#x with size %d", signature, addr, size)
		}
		data := b[offset : offset+size]
		offset += size
		return segment{addr, data}, nil
	}
	var err error
	if fw.dmem, err = take(32, 36, 0x200000, 0x400000); err != nil {
		return microcode{}, err
	}
	imemBase, imemEnd := uint32(0), uint32(0x200000)
	if hasEMEM {
		imemBase, imemEnd = 0x30000, 0x100000
	}
	if fw.imem, err = take(60, 48, imemBase, imemEnd); err != nil {
		return microcode{}, err
	}
	if hasEMEM {
		if fw.emem, err = take(56, 52, 0x100000, 0x200000); err != nil {
			return microcode{}, err
		}
	}
	if offset != uint64(len(b)) {
		return microcode{}, errors.New("unexpected data after firmware segments")
	}
	fw.major = binary.LittleEndian.Uint16(b[4:])
	fw.minor = binary.LittleEndian.Uint16(b[6:])
	return fw, nil
}

// Firmware downloads use the internal reserved page. USB padding belongs to
// that page's descriptor length and is excluded from the MCU DMA copy.
func firmwarePage(data []byte) []byte {
	n := fwDescSize + len(data)
	if n%512 == 0 {
		n++
	}
	pkt := make([]byte, n)
	binary.LittleEndian.PutUint16(pkt, uint16(n-fwDescSize))
	pkt[2], pkt[5] = fwDescSize, 0x10
	checksumPage(pkt)
	copy(pkt[fwDescSize:], data)
	return pkt
}

func checksumPage(pkt []byte) {
	binary.LittleEndian.PutUint16(pkt[28:], 0)
	checksum := uint16(0)
	for off := 0; off < fwDescSize; off += 2 {
		checksum ^= binary.LittleEndian.Uint16(pkt[off:])
	}
	binary.LittleEndian.PutUint16(pkt[28:], checksum)
}

type sendFirmware func(context.Context, []byte) error

func firmwarePipe(u *usr.USB) (sendFirmware, error) {
	if u == nil || u.Intf == nil || u.Out == nil {
		return nil, errors.New("rtw88 firmware requires a claimed WLAN interface")
	}
	ep, ok := u.Intf.Setting.Endpoints[5]
	if !ok || ep.TransferType != gousb.TransferTypeBulk {
		return nil, errors.New("rtw88 firmware bulk OUT endpoint 5 is missing")
	}
	out, err := u.Out(5)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, data []byte) error {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		n, err := out.WriteContext(ctx, data)
		if err == nil && n != len(data) {
			return io.ErrShortWrite
		}
		return err
	}, nil
}

func (r *registers) cpu(on bool) {
	if on {
		r.update(reg_rsv_ctrl+1, 1, 1, 1)
		r.update(reg_sys_func_en+1, 1, 4, 4)
	} else {
		r.update(reg_sys_func_en+1, 1, 4, 0)
		r.update(reg_rsv_ctrl+1, 1, 1, 0)
	}
}

// The second RTL8822C boot and its PHY programs use the expanded internal
// reserved-page descriptor. Only the MCU consumes these pages.
func page8822C(data []byte, pad bool) []byte {
	n := fwDescSize + len(data)
	if pad && n%512 == 0 {
		n++
	}
	pkt := make([]byte, n)
	binary.LittleEndian.PutUint16(pkt, uint16(n-fwDescSize))
	pkt[2], pkt[3], pkt[4], pkt[5], pkt[6] = fwDescSize, 0x84, 1, 0x10, 8
	if len(data) > 4 && data[4]&1 != 0 {
		pkt[3] |= 1
		pkt[11] = 0x3f
	}
	pkt[13], pkt[18], pkt[24], pkt[33] = 1, 0x1a, 1, 0x80
	checksumPage(pkt)
	copy(pkt[fwDescSize:], data)
	return pkt
}

func (r *registers) stagePage(send sendFirmware, packet []byte, boundary uint32) {
	r.write(reg_fifopage_ctrl_2, 2, 1<<15)
	cr := r.read(reg_cr+1, 1)
	queue := r.read(reg_fwhw_txq_ctrl+2, 1)
	if r.err != nil {
		return
	}
	r.write(reg_cr+1, 1, cr|1)
	r.write(reg_fwhw_txq_ctrl+2, 1, queue&^0x40)
	if r.err == nil {
		if err := send(r.ctx, packet); err != nil {
			r.err = fmt.Errorf("rtw88 internal reserved page: %w", err)
		}
	}
	r.poll(reg_fifopage_ctrl_2+1, 1, 0x80, 0x80, 500*time.Millisecond)
	restore := registers{ctx: context.Background(), usb: r.usb}
	restore.write(reg_fifopage_ctrl_2, 2, 1<<15|boundary)
	restore.write(reg_fwhw_txq_ctrl+2, 1, queue)
	restore.write(reg_cr+1, 1, cr)
	r.err = errors.Join(r.err, restore.err)
}

func (r *registers) copyFirmware(send sendFirmware, s segment, boundary uint32) {
	const own = 1 << 31
	r.update(reg_ddma_ch0ctrl, 4, 1<<25, 1<<25)
	for offset := 0; offset < len(s.data) && r.err == nil; offset += 4096 {
		block := s.data[offset:min(offset+4096, len(s.data))]
		var pkt []byte
		if boundary != 0 {
			pkt = page8822C(block, true)
		} else {
			pkt = firmwarePage(block)
		}
		r.stagePage(send, pkt, boundary)

		r.poll(reg_ddma_ch0ctrl, 4, own, 0, 500*time.Millisecond)
		r.write(reg_ddma_ch0sa, 4, 0x18780000+fwDescSize)
		r.write(reg_ddma_ch0da, 4, s.addr+uint32(offset))
		control := uint32(own|1<<29) | uint32(len(block))
		if offset != 0 {
			control |= 1 << 24
		}
		r.write(reg_ddma_ch0ctrl, 4, control)
		r.poll(reg_ddma_ch0ctrl, 4, own, 0, 500*time.Millisecond)
	}
	status := r.read(reg_ddma_ch0ctrl, 4)
	if r.err != nil {
		return
	}
	if status&(1<<27) != 0 {
		r.err = fmt.Errorf("rtw88 MCU checksum failed at %#x", s.addr)
		return
	}
	ok := uint32(0x18)
	if s.addr >= 0x200000 {
		ok = 0x60
	}
	r.update(reg_mcufw_ctrl, 1, ok, ok)
}

func (r *registers) download(fw microcode, send sendFirmware) {
	r.downloadAt(fw, send, 0)
}

func (r *registers) downloadAt(fw microcode, send sendFirmware, boundary uint32) {
	const coex = 0x1700
	for range 10 {
		r.poll(reg_txpkt_empty, 1, 0xff, 0xff, 100*time.Millisecond)
		r.poll(reg_txpkt_empty+1, 1, 6, 6, 100*time.Millisecond)
	}
	r.poll(coex+3, 1, 0x20, 0x20, 100*time.Millisecond)
	r.write(coex, 4, 0x800f0038)
	lte := r.read(reg_ltecoex_read_data, 4)
	r.cpu(false)
	queue := r.read(reg_txdma_pq_map+1, 1)
	r.write(reg_txdma_pq_map+1, 1, 0xc0)
	cr := r.read(reg_cr, 1)
	r.write(reg_cr, 1, 5)
	r.write(reg_h2cq_csr, 4, 1<<31)
	pages := r.read(reg_fifopage_info_1, 2)
	rqpn := r.read(reg_rqpn_ctrl_2, 4) | 1<<31
	r.write(reg_fifopage_info_1, 2, 0x200)
	r.write(reg_rqpn_ctrl_2, 4, rqpn)
	beacon := r.read(reg_bcn_ctrl, 1)
	r.write(reg_bcn_ctrl, 1, (beacon&^8)|16)
	r.update(reg_cpu_dmem_con+2, 1, 1, 0)
	if fw.syncClock {
		r.update(reg_sys_clk_ctrl+1, 1, 0x40, 0)
	}
	r.update(reg_cpu_dmem_con+2, 1, 1, 1)
	if fw.syncClock {
		r.update(reg_sys_clk_ctrl+1, 1, 0x40, 0x40)
	}
	r.write(reg_mcufw_ctrl, 2, r.read(reg_mcufw_ctrl, 2)&0x3800|1)
	r.copyFirmware(send, fw.dmem, boundary)
	r.copyFirmware(send, fw.imem, boundary)
	if len(fw.emem.data) != 0 {
		r.copyFirmware(send, fw.emem, boundary)
	}

	r.write(reg_txdma_pq_map+1, 1, queue)
	r.write(reg_cr, 1, cr)
	r.write(reg_h2cq_csr, 4, 1<<31)
	r.write(reg_fifopage_info_1, 2, pages)
	r.write(reg_rqpn_ctrl_2, 4, rqpn)
	r.write(reg_bcn_ctrl, 1, beacon)
	r.write(reg_txdma_status, 4, 4)
	ctrl := r.read(reg_mcufw_ctrl, 2)
	if r.err != nil {
		return
	}
	if ctrl&0x50 != 0x50 {
		r.err = errors.New("rtw88 MCU did not accept the firmware checksums")
		return
	}
	r.write(reg_mcufw_ctrl, 2, (ctrl|1<<14)&^1)
	r.cpu(true)
	r.poll(reg_mcufw_ctrl, 2, 0xffff, 0xc078, time.Second)
	r.poll(coex+3, 1, 0x20, 0x20, 100*time.Millisecond)
	r.write(reg_ltecoex_write_data, 4, lte)
	r.write(coex, 4, 0xc00f0038)
}

func boot8822B(ctx context.Context, u *usr.USB, fw microcode, send sendFirmware, checkPHY bool) (Board, error) {
	b, err := Inspect8822BU(ctx, u)
	if err != nil {
		return Board{}, err
	}
	var tables radioTables
	if checkPHY {
		tables, err = b.radioTables()
		if err != nil {
			return Board{}, err
		}
	}
	if err := ctx.Err(); err != nil {
		return Board{}, err
	}
	r := registers{ctx: ctx, usb: u}
	r.powerOn(b.Cut)
	r.write(reg_c2hevt_msg_normal, 1, 0xfd)
	r.download(fw, send)
	if checkPHY {
		r.initMAC()
		r.initPHY(b, tables)
		r.usbRX()
	}
	// Leave the card in its disabled state, including after a failed transfer.
	cleanup := registers{ctx: context.Background(), usb: u}
	cleanup.powerOff(b.Cut)
	return b, errors.Join(r.err, cleanup.err)
}

// CheckFirmware8822BU powers the card, verifies both firmware segments and
// waits for MCU ready. It powers down before releasing the claimed interface.
func CheckFirmware8822BU(ctx context.Context, u *usr.USB) (Board, uint16, uint16, error) {
	return check8822BU(ctx, u, false)
}

// CheckPHY8822BU also loads the MAC, baseband, gain and RF programs and reads
// the synthesizer setting back from both RF paths before powering down.
func CheckPHY8822BU(ctx context.Context, u *usr.USB) (Board, uint16, uint16, error) {
	if err := checkLayout(u); err != nil {
		return Board{}, 0, 0, err
	}
	return check8822BU(ctx, u, true)
}

func checkLayout(u *usr.USB) error {
	if u == nil || u.Intf == nil {
		return errors.New("rtw88 requires a claimed WLAN interface")
	}
	outputs := 0
	for addr, ep := range u.Intf.Setting.Endpoints {
		if addr&0x80 == 0 && ep.TransferType == gousb.TransferTypeBulk {
			outputs++
		}
	}
	if outputs != 3 {
		return fmt.Errorf("rtw88 requires the three-bulk-OUT queue layout, found %d", outputs)
	}
	return nil
}

func load8822B() (microcode, error) {
	img, err := firmware.Load("rtl8822bu_fw.bin", nic8822B, "rtw88")
	if err != nil {
		return microcode{}, err
	}
	return parse8822B(img.Data)
}

func check8822BU(ctx context.Context, u *usr.USB, checkPHY bool) (Board, uint16, uint16, error) {
	fw, err := load8822B()
	if err != nil {
		return Board{}, 0, 0, err
	}
	send, err := firmwarePipe(u)
	if err != nil {
		return Board{}, 0, 0, err
	}
	b, err := boot8822B(ctx, u, fw, send, checkPHY)
	return b, fw.major, fw.minor, err
}
