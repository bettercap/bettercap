package mt792x

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type download struct {
	m         *mcu
	out       bulkTransfer
	maxPacket int
}

func (d download) region(ctx context.Context, r region, patch bool) error {
	id := uint32(MCU_CMD_TARGET_ADDRESS_LEN_REQ)
	if (d.m.f == MT7921AU && patch) || (d.m.f == MT7925AU && (r.addr == 0x900000 || r.addr == 0xe0002800)) {
		id = MCU_CMD_PATCH_START_REQ
	}
	if _, err := d.m.send(ctx, command{id, words32(r.addr, uint32(len(r.data)), r.mode)}, true, 1); err != nil {
		return err
	}
	for offset := 0; offset < len(r.data); {
		n := min(MAX_FW_CHUNK, len(r.data)-offset)
		wire := make([]byte, 8+((n+3)&^3))
		binary.LittleEndian.PutUint32(wire, uint32(n))
		copy(wire[4:], r.data[offset:offset+n])
		deadline, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := writeFull(deadline, d.out, wire)
		if err == nil && d.maxPacket > 0 && len(wire)%d.maxPacket == 0 {
			err = writeFull(deadline, d.out, nil)
		}
		cancel()
		if err != nil {
			return fmt.Errorf("downloading %#x at byte %d: %w", r.addr, offset, err)
		}
		offset += n
	}
	return nil
}

func (d download) semaphore(ctx context.Context, op uint32) (byte, error) {
	resp, err := d.m.send(ctx, command{MCU_CMD_PATCH_SEM_CONTROL, words32(op)}, true, 4)
	if err != nil {
		return 0, err
	}
	return resp[d.m.f.eventHeader()-4], nil
}

func (d download) patch(ctx context.Context, rs []region) (err error) {
	state, err := d.semaphore(ctx, 1)
	if err != nil {
		return err
	}
	if state == PATCH_IS_DL {
		return nil
	}
	if state != PATCH_NOT_DL_SEM_SUCCESS {
		return fmt.Errorf("patch semaphore acquisition status %#02x", state)
	}
	defer func() {
		status, releaseErr := d.semaphore(context.WithoutCancel(ctx), 0)
		if releaseErr == nil && status != PATCH_REL_SEM_SUCCESS {
			releaseErr = fmt.Errorf("patch semaphore release status %#02x", status)
		}
		err = errors.Join(err, releaseErr)
	}()
	for _, r := range rs {
		if err = d.region(ctx, r, true); err != nil {
			return err
		}
	}
	resp, err := d.m.send(ctx, command{MCU_CMD_PATCH_FINISH_REQ, words32(0)}, true, 1)
	if err != nil {
		return err
	}
	if status := resp[d.m.f.eventHeader()-4]; status != 0 {
		return fmt.Errorf("ROM patch rejected with status %#02x", status)
	}
	return nil
}

func (d download) upload(ctx context.Context, i images) error {
	if err := d.patch(ctx, i.patch); err != nil {
		return err
	}
	for _, r := range i.ram {
		if err := d.region(ctx, r, false); err != nil {
			return err
		}
	}
	var override uint32
	if i.start != 0 {
		override = 1
	}
	_, err := d.m.send(ctx, command{MCU_CMD_FW_START_REQ, words32(override, i.start)}, true, 1)
	return err
}

func coldFirmware(ctx context.Context, r *registers, d download, i images) (Capabilities, error) {
	r.xfer(MT_REQ_OUT_VENDOR, MT_VEND_POWER_ON, 1, nil)
	r.poll(MT_CONN_ON_MISC, MT_TOP_MISC2_FW_PWR_ON, MT_TOP_MISC2_FW_PWR_ON, 50, 10*time.Millisecond)
	r.dma(d.m.f, false)
	if d.m.f == MT7921AU {
		r.write(MT_SWDEF_MODE, 0)
	}
	r.update(MT_UDMA_TX_QSEL, 0, MT_FW_DL_EN)
	if r.err != nil {
		return Capabilities{}, r.err
	}
	if err := d.upload(ctx, i); err != nil {
		return Capabilities{}, err
	}
	// The firmware start event is authoritative. EP0 may stop answering during
	// the handoff. A subsequent firmware capability reply verifies execution.
	resp, err := d.m.send(ctx, capabilityCommand(d.m.f), true, 0)
	if err != nil {
		return Capabilities{}, err
	}
	return parseCapabilities(d.m.f, resp)
}

// Boot verifies a selected adapter through firmware startup and a factory
// capability query. A cold probe resets WLAN on exit; resident firmware is
// queried in place without loading either firmware file.
func Boot(ctx context.Context, u *usr.USB) (board Board, caps Capabilities, version string, err error) {
	board, err = Inspect(u)
	if err != nil {
		return
	}
	if board.PowerState == MT_TOP_MISC2_FW_N9_RDY {
		caps, err = QueryCapabilities(ctx, u, board)
		return
	}
	if board.PowerState != 0 {
		err = fmt.Errorf("%s: MCU is partly powered (state %d)", board.Family, board.PowerState)
		return
	}
	files, err := loadImages(board.Family)
	if err != nil {
		return
	}
	read, write, err := receiverEndpoints(u)
	if err != nil {
		return
	}
	fw, err := u.Out(EP_OUT_FW)
	if err != nil {
		return
	}
	if err = ctx.Err(); err != nil {
		return
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		r := registers{ctx: cleanup, ctrl: u.Dev.Control}
		if resetErr := r.resetWLAN(board.Family); resetErr != nil {
			err = errors.Join(err, fmt.Errorf("resetting WLAN: %w", resetErr))
		}
	}()
	m := startMCU(ctx, board.Family, read, write, nil)
	defer m.close()
	r := registers{ctx: ctx, ctrl: u.Dev.Control}
	d := download{m, fw.WriteContext, fw.Desc.MaxPacketSize}
	caps, err = coldFirmware(ctx, &r, d, files)
	if err == nil {
		version = files.version + " " + files.date
	}
	return
}
