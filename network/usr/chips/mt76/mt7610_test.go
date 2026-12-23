package mt76

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/bettercap/bettercap/v2/network/usr/firmware"
	"github.com/google/gousb"
)

type read7610Func func(context.Context, []byte) (int, error)

func (f read7610Func) ReadContext(c context.Context, p []byte) (int, error) { return f(c, p) }

type write7610Func func(context.Context, []byte) (int, error)

func (f write7610Func) WriteContext(c context.Context, p []byte) (int, error) { return f(c, p) }

type emulated7610 struct {
	regs     map[uint32]uint32
	rom      [512]byte
	reply    []byte
	commands []byte
	fw       [][]byte
	fce      map[uint16]uint16
	dest     []uint32
	ivb      []byte
	boot     bool
	probe    []byte
	bus      *usb7610
}

func emulate7610(t *testing.T) *emulated7610 {
	t.Helper()
	e := &emulated7610{regs: map[uint32]uint32{MTW_MAC_VER_ID: 0x76502000, MTW_CMB_CTRL: 3 << 22, 0x2000: 1}, fce: make(map[uint16]uint16), boot: true}
	binary.LittleEndian.PutUint16(e.rom[:], 0x7650)
	copy(e.rom[4:], []byte{2, 1, 2, 3, 4, 5})
	e.rom[0x35] = 0x33
	e.bus = &usb7610{mt76x02USB: mt76x02USB{USB: &usr.USB{}}}
	e.bus.ControlIn = func(req uint8, val, reg uint16, p []byte) error {
		if req != MTW_READ_REGION_1 {
			return errors.New("bad control read")
		}
		putLE32(p, e.regs[uint32(reg)])
		if reg == MTW_TX_STA_CNT1 {
			e.regs[uint32(reg)] = 0
		}
		return nil
	}
	e.bus.ControlOut = func(req uint8, val, reg uint16, p []byte) error {
		switch req {
		case 0x42:
			e.fce[reg] = val
		case 1:
			if val == 0x12 {
				e.ivb = bytes.Clone(p)
				if e.boot {
					e.regs[MTW_MCU_COM_REG0] = 1
				}
			}
		case MTW_WRITE_REGION_1:
			v := binary.LittleEndian.Uint32(p)
			if reg == MTW_EFUSE_CTRL && v&MTW_EFSROM_KICK != 0 {
				off := (v & MTW_EFSROM_AIN_MASK) >> MTW_EFSROM_AIN_SHIFT
				for i := uint32(0); i < 16; i += 4 {
					e.regs[MTW_EFUSE_DATA0+i] = binary.LittleEndian.Uint32(e.rom[off+i:])
				}
				v &^= MTW_EFSROM_KICK
			}
			e.regs[uint32(reg)] = v
		default:
			t.Fatalf("unrecognized control request %x", req)
		}
		return nil
	}
	e.bus.command = write7610Func(func(_ context.Context, p []byte) (int, error) {
		h := binary.LittleEndian.Uint32(p)
		size := int(uint16(h))
		if size+8 > len(p) {
			return 0, io.ErrUnexpectedEOF
		}
		cmd := byte(h >> 20 & 127)
		seq := h >> 16 & 15
		payload := p[4 : 4+size]
		e.commands = append(e.commands, cmd)
		var response []byte
		switch cmd {
		case 0:
			e.fw = append(e.fw, bytes.Clone(payload))
			e.dest = append(e.dest, uint32(e.fce[MTW_MCU_DMA_ADDR])|uint32(e.fce[MTW_MCU_DMA_ADDR+2])<<16)
			if uint32(e.fce[MTW_MCU_DMA_LEN+2]) != uint32((size+3)&^3) {
				t.Fatalf("bad FCE length for %d", size)
			}
		case 10:
			addr := binary.LittleEndian.Uint32(payload)
			response = mcuPair(addr, e.regs[addr])
		case 12:
			for len(payload) >= 8 {
				addr := binary.LittleEndian.Uint32(payload)
				if addr >= mcuWLAN && addr < mcuRF {
					addr -= mcuWLAN
				}
				e.regs[addr] = binary.LittleEndian.Uint32(payload[4:])
				payload = payload[8:]
			}
		}
		if seq != 0 {
			e.reply = make([]byte, 8+len(response))
			putLE32(e.reply, seq<<16)
			copy(e.reply[4:], response)
		}
		return len(p), nil
	})
	e.bus.response = read7610Func(func(_ context.Context, p []byte) (int, error) {
		if len(e.reply) == 0 {
			return 0, errors.New("missing MCU response")
		}
		n := copy(p, e.reply)
		e.reply = nil
		return n, nil
	})
	e.bus.rx = read7610Func(func(ctx context.Context, p []byte) (int, error) { <-ctx.Done(); return 0, ctx.Err() })
	e.bus.probe = write7610Func(func(_ context.Context, p []byte) (int, error) {
		e.probe = bytes.Clone(p)
		e.regs[MTW_TX_STA_CNT1]++
		return len(p), nil
	})
	return e
}

func Test7610EndpointRoles(t *testing.T) {
	eps := make(map[gousb.EndpointAddress]gousb.EndpointDesc)
	for _, a := range []gousb.EndpointAddress{0x09, 0x05, 0x85, 0x04, 0x08, 0x84} {
		eps[a] = gousb.EndpointDesc{TransferType: gousb.TransferTypeBulk}
	}
	u := &usr.USB{Intf: &gousb.Interface{Setting: gousb.InterfaceSetting{Endpoints: eps}}}
	var opened []int
	u.In = func(n int) (*gousb.InEndpoint, error) { opened = append(opened, n|0x80); return nil, nil }
	u.Out = func(n int) (*gousb.OutEndpoint, error) { opened = append(opened, n); return nil, nil }
	if _, err := open7610USB(u); err != nil || !slices.Equal(opened, []int{0x84, 0x85, 8, 9}) {
		t.Fatalf("opened %v: %v", opened, err)
	}
	delete(eps, ep7610Probe)
	opened = nil
	if _, err := open7610USB(u); err == nil {
		t.Fatal("accepted missing transmit endpoint")
	}
	delete(eps, 0x85)
	if _, err := open7610USB(u); err == nil {
		t.Fatal("accepted missing response endpoint")
	}
}

func Test7610FirmwareSections(t *testing.T) {
	e := emulate7610(t)
	img := make([]byte, 32+64+0x38f0+3+5)
	putLE32(img, 64+0x38f0+3)
	putLE32(img[4:], 5)
	for i := range img[32:] {
		img[32+i] = byte(i + 1)
	}
	source := &firmware.Image{Source: "fixture", Data: img}
	if err := e.bus.upload7610(t.Context(), source); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(e.dest, []uint32{64, 64 + 0x38f0, 0x80000}) || !bytes.Equal(e.ivb, img[32:96]) || !bytes.Equal(bytes.Join(e.fw, nil), img[96:]) {
		t.Fatalf("invalid upload to %x", e.dest)
	}
	source.Data = img[:len(img)-1]
	if err := e.bus.upload7610(t.Context(), source); err == nil {
		t.Fatal("accepted truncated DLM")
	}
	e.boot = false
	e.regs[MTW_MCU_COM_REG0] = 0
	source.Data = img
	if err := e.bus.upload7610(t.Context(), source); err == nil {
		t.Fatal("reported success before FW_READY")
	}
}

func Test7610MonitorLifecycle(t *testing.T) {
	e := emulate7610(t)
	d := &mt7610{usb7610: e.bus}
	chip, err := d.powerOn(t.Context())
	if err != nil || chip != 0x7650 {
		t.Fatalf("silicon %x: %v", chip, err)
	}
	if err := d.startMCU(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(e.commands, []byte{1}) {
		t.Fatalf("first MCU command %v", e.commands)
	}
	e.rom[0x45], e.rom[0x49], e.rom[0x4d] = 5, 6, 0xff
	if err := d.readROM(t.Context()); err != nil {
		t.Fatal(err)
	}
	if d.MAC().String() != "02:01:02:03:04:05" || d.lnaGain(36) != 5 || d.lnaGain(100) != 6 || d.lnaGain(157) != 5 {
		t.Fatal("bad factory calibration")
	}
	if err := d.Open(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := d.SetChannel(36, false); err != nil {
		t.Fatal(err)
	}
	if d.channel.Load() != 36 || (e.regs[0x2320]>>8)&255 != 0x54-2*5 || e.regs[mcuRF+0x60000] != 0x45 {
		t.Fatalf("unexpected 5 GHz settings: AGC=%x", e.regs[0x2320])
	}
	if err := d.SetChannel(-1, false); err == nil || d.channel.Load() != 36 {
		t.Fatal("invalid tune changed channel")
	}
	mpdu := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02, 1, 2, 3, 4, 5, 0x02, 1, 2, 3, 4, 5, 0, 0}
	if err := d.InjectFrame(mpdu); err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint32(e.probe); got&0xffff != uint32((20+len(mpdu)+3)&^3) || got&(1<<19) == 0 || got&(1<<24) == 0 || got&(3<<25) != 0 {
		t.Fatalf("bad 2.4 GHz management TXD %#08x", got)
	}
	if !bytes.Equal(e.probe[24:24+len(mpdu)], mpdu) || binary.LittleEndian.Uint16(e.probe[10:12]) != uint16(len(mpdu)) {
		t.Fatalf("bad TX packet %x", e.probe)
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty frame")
	}
	if err := d.SendDiagnosticProbe(); err != nil {
		t.Fatal(err)
	}
	frame := e.probe[24:]
	if frame[0] != 0x40 || !bytes.Equal(frame[10:16], d.MAC()) || !bytes.Equal(frame[4:10], bytes.Repeat([]byte{0xff}, 6)) {
		t.Fatalf("wrong diagnostic probe %x", frame[:24])
	}
	for range 2 {
		if n, err := d.TXCount(); err != nil || n != 2 {
			t.Fatalf("clear-on-read TX counter %d %v", n, err)
		}
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, ok := <-d.Frames(); ok {
		t.Fatal("receive stream open after close")
	}
	if err := d.SendDiagnosticProbe(); err == nil {
		t.Fatal("sent on closed device")
	}
}

func Test7610BoardBands(t *testing.T) {
	for _, tc := range []struct {
		board     uint16
		two, five bool
	}{{1, true, false}, {2, false, true}, {3, true, true}} {
		d := &mt7610{}
		binary.LittleEndian.PutUint16(d.rom[0x34:], tc.board<<12)
		ch := d.Channels()
		if slices.Contains(ch, 1) != tc.two || slices.Contains(ch, 165) != tc.five || slices.Contains(ch, 42) {
			t.Errorf("board %d channels %v", tc.board, ch)
		}
	}
}
func padded7610ReceiveRecord() []byte {
	// A QoS header followed by two bytes of hardware padding.
	data := make([]byte, 4+32+32+4)
	binary.LittleEndian.PutUint16(data, 64)
	putLE32(data[4:], MTW_RX_L2PAD)
	binary.LittleEndian.PutUint16(data[10:], 30)
	binary.LittleEndian.PutUint16(data[14:], 1<<13|2)
	data[16] = 214
	body := data[36:]
	body[0] = 0x88
	copy(body[26:], []byte{0, 0, 1, 2, 3, 4})
	return data
}

func Test7610ReceiveBoundsAndOwnership(t *testing.T) {
	data := padded7610ReceiveRecord()
	f, ok := frame7610(data, 36)
	if !ok || len(f.MPDU) != 30 || !slices.Equal(f.MPDU[26:], []byte{1, 2, 3, 4}) || f.RSSI != -42 || f.Freq != 5180 || f.Rate != 24 {
		t.Fatalf("decoded %+v", f)
	}
	data[36+28] = 99
	if f.MPDU[26] != 1 {
		t.Fatal("MPDU aliases recycled USB buffer")
	}
	for _, mutate := range []func([]byte){func(b []byte) { b[0] = 63 }, func(b []byte) { b[10] = 35 }, func(b []byte) { putLE32(b[4:], MTW_RX_CRCERR) }, func(b []byte) { b[len(b)-1] = 0x40 }} {
		b := bytes.Clone(data)
		mutate(b)
		if _, ok := frame7610(b, 36); ok {
			t.Fatal("accepted malformed receive record")
		}
	}
	for i := 0; i < 36; i++ {
		if _, ok := frame7610(data[:i], 36); ok {
			t.Fatal("accepted short header")
		}
	}
}

// Exercise the host's USB receive decoder entirely in memory. A successful
// decode must honor the descriptor length and survive reuse of the USB buffer.
func Fuzz7610ReceiveRecord(f *testing.F) {
	seed := padded7610ReceiveRecord()
	f.Add(seed)
	f.Add(seed[:36])
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16384 { // maximum transfer read by receive()
			return
		}
		record := bytes.Clone(input)
		frame, ok := frame7610(record, 36)
		if !ok {
			return
		}
		if len(input) < 40 {
			t.Fatalf("accepted a %d-byte record without a complete descriptor", len(input))
		}
		length := int(binary.LittleEndian.Uint16(input[10:]) & 0x3fff)
		if len(frame.MPDU) != length || length < 10 || length > len(input)-40 {
			t.Fatalf("decoded %d bytes from declared length %d, transfer size %d", len(frame.MPDU), length, len(input))
		}
		snapshot := bytes.Clone(frame.MPDU)
		for i := range record {
			record[i] ^= 0xff
		}
		if !bytes.Equal(snapshot, frame.MPDU) {
			t.Fatal("capture changed after the USB buffer was reused")
		}
	})
}
