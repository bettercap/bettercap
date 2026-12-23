package ar9271

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

var be = binary.BigEndian

// All REG_IN/REG_OUT transactions have a single owner during board discovery.
type control struct {
	read, write    func(context.Context, []byte) (int, error)
	endpoint       byte
	mgmtEndpoint   byte
	dataBeEndpoint byte
	seq            uint16
}

func (c *control) txEndpoints() (byte, byte) {
	mgmt, be := c.mgmtEndpoint, c.dataBeEndpoint
	if mgmt == 0 {
		mgmt = monitor_ep_default
	}
	if be == 0 {
		be = data_be_ep_default
	}
	return mgmt, be
}

func openControl(u *usr.USB) (*control, error) {
	in, err := u.In(usb_reg_in_pipe)
	if err != nil {
		return nil, err
	}
	out, err := u.Out(usb_reg_out_pipe)
	if err != nil {
		return nil, err
	}
	return &control{read: in.ReadContext, write: out.WriteContext}, nil
}

func (c *control) send(ctx context.Context, ep byte, body []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	wire := make([]byte, 8+len(body))
	wire[0] = ep
	be.PutUint16(wire[2:], uint16(len(body)))
	copy(wire[8:], body)
	n, err := c.write(ctx, wire)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err == nil && n != len(wire) {
		err = io.ErrShortWrite
	}
	return err
}

func htcPayload(wire []byte) (byte, []byte, error) {
	if len(wire) > 0 && wire[0] == htc_panic_epid {
		return 0, nil, fmt.Errorf("AR9271 firmware panic: %x", wire[:min(16, len(wire))])
	}
	if len(wire) < 8 {
		return 0, nil, io.ErrUnexpectedEOF
	}
	length := int(be.Uint16(wire[2:]))
	if length > len(wire)-8 {
		return 0, nil, io.ErrUnexpectedEOF
	}
	if wire[1]&2 != 0 {
		trailer := int(wire[4])
		if trailer > length {
			return 0, nil, errors.New("invalid HTC trailer length")
		}
		length -= trailer
	}
	return wire[0], wire[8 : 8+length], nil
}

func (c *control) receive(ctx context.Context) (byte, []byte, error) {
	var buf [64]byte
	n, err := c.read(ctx, buf[:])
	if ctx.Err() != nil {
		return 0, nil, ctx.Err()
	}
	if err != nil {
		return 0, nil, err
	}
	wire := buf[:n]
	// The firmware sometimes prefixes a message on the interrupt pipe with its watchdog word.
	if bytes.HasPrefix(wire, []byte{0, 0xc6, 0, 0}) {
		wire = wire[4:]
	}
	return htcPayload(wire)
}

func (c *control) message(ctx context.Context, id uint16, size int) ([]byte, error) {
	ep, b, err := c.receive(ctx)
	if err != nil {
		return nil, err
	}
	if ep != 0 || len(b) < size || be.Uint16(b) != id {
		return nil, fmt.Errorf("expected HTC message %d on endpoint zero, received endpoint %d payload %x", id, ep, b)
	}
	return b, nil
}

func (c *control) handshake(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	ready, err := c.message(ctx, htc_msg_ready_id, 8)
	if err != nil {
		if disconnectedUSB(err) {
			return errors.Join(usr.ErrUSBRestart, err)
		}
		return fmt.Errorf("HTC ready: %w", err)
	}
	return c.connectServices(ctx, ready)
}

func (c *control) connectServices(ctx context.Context, ready []byte) error {
	if len(ready) < 8 || be.Uint16(ready) != htc_msg_ready_id {
		return fmt.Errorf("invalid AR9271 HTC ready %x", ready)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	maxEndpoints := min(int(ready[6]), endpoint_max)
	if credits := be.Uint16(ready[2:]); credits < htc_credits_ar9271 || be.Uint16(ready[4:]) == 0 || maxEndpoints <= len(serviceOrder) {
		return fmt.Errorf("invalid AR9271 HTC capabilities %x", ready)
	}
	var assigned [endpoint_max]bool
	for _, svc := range serviceOrder {
		var connect [10]byte
		be.PutUint16(connect[:], htc_msg_connect_service_id)
		be.PutUint16(connect[2:], svc)
		connect[6], connect[7] = usb_wlan_rx_pipe, usb_wlan_tx_pipe
		if svc == wmi_control_svc {
			connect[6], connect[7] = usb_reg_in_pipe, usb_reg_out_pipe
		}
		if err := c.send(ctx, 0, connect[:]); err != nil {
			return err
		}
		response, err := c.message(ctx, htc_msg_connect_service_response_id, 10)
		if err != nil {
			return err
		}
		ep := response[5]
		if be.Uint16(response[2:]) != svc || response[4] != 0 || ep == 0 || int(ep) >= maxEndpoints || assigned[ep] || be.Uint16(response[6:]) == 0 {
			return fmt.Errorf("invalid HTC service %#04x response %x", svc, response)
		}
		assigned[ep] = true
		switch svc {
		case wmi_control_svc:
			c.endpoint = ep
		case wmi_mgmt_svc:
			c.mgmtEndpoint = ep
		case wmi_data_be_svc:
			c.dataBeEndpoint = ep
		}
	}
	if err := c.send(ctx, 0, []byte{0, htc_msg_config_pipe_id, usb_wlan_tx_pipe, htc_credits_ar9271}); err != nil {
		return err
	}
	config, err := c.message(ctx, htc_msg_config_pipe_response_id, 4)
	if err != nil {
		return err
	}
	if config[2] != usb_wlan_tx_pipe || config[3] != 0 {
		return fmt.Errorf("AR9271 credit configuration rejected: %x", config)
	}
	return c.send(ctx, 0, []byte{0, htc_msg_setup_complete_id})
}

func (c *control) command(ctx context.Context, id uint16, data []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	c.seq++
	hdr := make([]byte, 4, len(data)+4)
	be.PutUint16(hdr, id)
	be.PutUint16(hdr[2:], c.seq)
	if err := c.send(ctx, c.endpoint, append(hdr, data...)); err != nil {
		return nil, err
	}
	for ctx.Err() == nil {
		ep, body, err := c.receive(ctx)
		if err != nil {
			return nil, fmt.Errorf("WMI %#04x sequence %d: %w", id, c.seq, err)
		}
		if ep == c.endpoint && len(body) >= 4 && be.Uint16(body) == id && be.Uint16(body[2:]) == c.seq {
			return body[4:], nil
		}
	}
	return nil, ctx.Err()
}

func (c *control) readRegs(ctx context.Context, addrs []uint32) ([]uint32, error) {
	if len(addrs) == 0 || len(addrs) > 8 {
		return nil, errors.New("AR9271 register reads take 1 to 8 addresses")
	}
	req := make([]byte, 0, len(addrs)*4)
	for _, addr := range addrs {
		req = be.AppendUint32(req, addr)
	}
	rsp, err := c.command(ctx, wmi_reg_read_cmdid, req)
	if err != nil {
		return nil, err
	}
	if len(rsp) != len(req) {
		return nil, fmt.Errorf("AR9271 register %#x: expected %d bytes, got %d", addrs[0], len(req), len(rsp))
	}
	values := make([]uint32, len(addrs))
	for i := range values {
		values[i] = be.Uint32(rsp[4*i:])
	}
	return values, nil
}

func (c *control) reg(ctx context.Context, addr uint32) (uint32, error) {
	v, err := c.readRegs(ctx, []uint32{addr})
	if err != nil {
		return 0, err
	}
	return v[0], nil
}

type setting struct{ addr, value uint32 }

func (c *control) set(ctx context.Context, regs ...setting) error {
	for len(regs) > 0 {
		n := min(len(regs), max_cmd_number)
		data := make([]byte, 0, n*8)
		for _, r := range regs[:n] {
			data = be.AppendUint32(data, r.addr)
			data = be.AppendUint32(data, r.value)
		}
		if _, err := c.command(ctx, wmi_reg_write_cmdid, data); err != nil {
			return fmt.Errorf("AR9271 register write starting at %#x: %w", regs[0].addr, err)
		}
		regs = regs[n:]
	}
	return nil
}
