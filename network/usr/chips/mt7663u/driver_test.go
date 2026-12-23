package mt7663u

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

type fakeBus struct {
	usb          usr.USB
	regs         map[uint32]uint32
	eeprom       []byte
	efuseAddr    uint32
	efuseWritten bool
	powered      bool
	n9Ready      bool
	writes       []uint32
	failIn       bool
	failOut      bool
}

func newFakeBus() *fakeBus {
	f := &fakeBus{
		regs:   map[uint32]uint32{mt7663HWChipID: 0x7663, mt7663HWRev: 2},
		eeprom: make([]byte, mt7663EepromSize),
	}
	binary.LittleEndian.PutUint16(f.eeprom, 0x7663)
	copy(f.eeprom[4:], []byte{2, 1, 2, 3, 4, 5})
	f.usb.ControlIn = f.controlIn
	f.usb.ControlOut = f.controlOut
	return f
}

func putLE(p []byte, v uint32) {
	for i := range p {
		p[i] = byte(v >> (8 * i))
	}
}
func getLE(p []byte) uint32 {
	var v uint32
	for i := range p {
		v |= uint32(p[i]) << (8 * i)
	}
	return v
}

func (f *fakeBus) controlIn(req byte, value, index uint16, p []byte) error {
	if f.failIn {
		return errors.New("usb read failed")
	}
	if req != mt7663ReadExt {
		return errors.New("bad vendor read")
	}
	addr := uint32(value)<<16 | uint32(index)
	if addr >= mt7663EfuseBase+mt7663EfuseRData0 && addr < mt7663EfuseBase+mt7663EfuseRData0+16 {
		off := int(addr-(mt7663EfuseBase+mt7663EfuseRData0)) + int(f.efuseAddr)
		var b [4]byte
		for i := range 4 {
			if off+i < len(f.eeprom) {
				b[i] = f.eeprom[off+i]
			}
		}
		putLE(p, binary.LittleEndian.Uint32(b[:]))
		return nil
	}
	v := f.regs[addr]
	switch addr {
	case mt7663EfuseBase + 0:
		v = 0 // not empty
	case mt7663EfuseBase + mt7663EfuseCtrl:
		if f.efuseWritten {
			v = mt7663EfuseValid
		} else {
			v = 0
		}
	case mt7663ConnOnMisc:
		if f.powered {
			v |= mt7663FWPwrOn
		}
		if f.n9Ready {
			v |= mt7663FWN9Ready
		}
	}
	putLE(p, v)
	return nil
}

func (f *fakeBus) controlOut(req byte, value, index uint16, p []byte) error {
	if f.failOut {
		return errors.New("usb write failed")
	}
	if req == mt7663PowerOn {
		f.powered = true
		return nil
	}
	if req != mt7663WriteExt {
		return errors.New("bad vendor write")
	}
	addr := uint32(value)<<16 | uint32(index)
	v := getLE(p)
	if addr == mt7663EfuseBase+mt7663EfuseCtrl {
		f.efuseAddr = (v & mt7663EfuseAin) >> 16
		if v&mt7663EfuseKick != 0 {
			f.efuseWritten = true
		}
		return nil
	}
	if addr >= mt7663EfuseBase+mt7663EfuseRData0 && addr < mt7663EfuseBase+mt7663EfuseRData0+16 {
		return nil
	}
	f.regs[addr] = v
	f.writes = append(f.writes, addr)
	return nil
}

type txSink struct {
	writes [][]byte
	err    error
	short  bool
	ctxErr error
}

func (s *txSink) WriteContext(_ context.Context, p []byte) (int, error) {
	if s.ctxErr != nil {
		return 0, s.ctxErr
	}
	if s.err != nil {
		return 0, s.err
	}
	s.writes = append(s.writes, bytes.Clone(p))
	if s.short {
		return len(p) - 1, nil
	}
	return len(p), nil
}
func (s *txSink) write(_ context.Context, p []byte) (int, error) { return s.WriteContext(nil, p) }

type cmdRecord struct {
	cmd     uint32
	payload []byte
	seq     byte
}

type fakeTarget struct {
	bus           *fakeBus
	responses     chan []byte
	commands      []cmdRecord
	data          [][]byte
	patchState    []byte // result bytes for patch sem get, then release
	patchGet      byte
	patchRel      byte
	chanSeen      []int
	macEnabled    []bool
	skuEnabled    []bool
	eepromSent    []byte
	fwWrites      [][]byte
	failOn        uint32
	failWrite     error
	cmdClosed     bool
	suppressReady bool
}

func newFakeTarget() *fakeTarget {
	return &fakeTarget{
		bus:       newFakeBus(),
		responses: make(chan []byte, 128),
		patchGet:  mcuPatchNotDLSucc,
		patchRel:  mcuPatchRelSucc,
	}
}

func (t *fakeTarget) response(seq byte, body []byte, patchSem bool) []byte {
	total := 28 + len(body)
	if patchSem && total < 28 {
		total = 28
	}
	pkt := make([]byte, total)
	binary.LittleEndian.PutUint32(pkt, uint32(total)|uint32(7)<<29)
	pkt[21] = seq
	if patchSem {
		if len(body) > 0 {
			pkt[24] = body[0]
		}
	} else {
		copy(pkt[28:], body)
	}
	return pkt
}

func (t *fakeTarget) writeCommand(ctx context.Context, p []byte) (int, error) {
	if t.failWrite != nil {
		return 0, t.failWrite
	}
	if len(p) < 4+mcuCmdHeaderLen {
		return 0, errors.New("short MCU packet")
	}
	msgLen := int(binary.LittleEndian.Uint32(p[:4]))
	if msgLen > len(p)-4 || msgLen < mcuCmdHeaderLen {
		return 0, errors.New("bad MCU length")
	}
	txd := p[4 : 4+mcuCmdHeaderLen]
	payload := bytes.Clone(p[4+mcuCmdHeaderLen : 4+msgLen])
	cmd := uint32(txd[36]) | uint32(txd[41])<<8
	seq := txd[39]
	rec := cmdRecord{cmd: cmd, payload: payload, seq: seq}
	t.commands = append(t.commands, rec)
	if t.failOn != 0 && cmd == t.failOn {
		return 0, errors.New("command failure")
	}
	var body []byte
	patchSem := false
	switch cmd {
	case mcuBasePatchSem:
		patchSem = true
		op := binary.LittleEndian.Uint32(payload)
		if op == mcuPatchSemGet {
			body = []byte{t.patchGet}
		} else {
			body = []byte{t.patchRel}
		}
	case mcuBaseFWStartReq:
		if !t.suppressReady {
			t.bus.n9Ready = true
		}
	case mcuExtCmd(mcuExtEfuseBuffer):
		t.eepromSent = bytes.Clone(payload[4:])
	case mcuExtCmd(mcuExtMacInit):
		t.macEnabled = append(t.macEnabled, payload[0] != 0)
	case mcuExtCmd(mcuExtTxPowerFeat):
		t.skuEnabled = append(t.skuEnabled, payload[1] != 0)
	case mcuExtCmd(mcuExtChannelSwitch), mcuExtCmd(mcuExtSetRxPath):
		t.chanSeen = append(t.chanSeen, int(payload[0]))
	}
	if t.responses != nil {
		select {
		case t.responses <- t.response(seq, body, patchSem):
		default:
		}
	}
	return len(p), nil
}

func (t *fakeTarget) writeData(ctx context.Context, p []byte) (int, error) {
	if t.failWrite != nil {
		return 0, t.failWrite
	}
	t.data = append(t.data, bytes.Clone(p))
	if len(p) >= 4+mcuCmdHeaderLen && p[4+36] == mcuCmdFWScatter && p[4+37] == mcuPacketID {
		msgLen := int(binary.LittleEndian.Uint32(p[:4]))
		t.fwWrites = append(t.fwWrites, bytes.Clone(p[4+mcuCmdHeaderLen:4+msgLen]))
	}
	return len(p), nil
}

func (t *fakeTarget) readResponse(ctx context.Context, p []byte) (int, error) {
	if t.cmdClosed {
		return 0, io.EOF
	}
	select {
	case b := <-t.responses:
		if b == nil {
			return 0, io.EOF
		}
		return copy(p, b), nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func writeFirmwareFiles(t *testing.T) (patch, n9 []byte) {
	t.Helper()
	dir := t.TempDir()
	patch = make([]byte, patchHeaderSize+70)
	copy(patch, "test-patch")
	n9 = makeN9Firmware(bytes.Repeat([]byte{0x22}, 90))
	if err := os.WriteFile(filepath.Join(dir, "mt7663pr2h_rebb.bin"), patch, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mt7663_n9_rebb.bin"), n9, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", dir)
	return patch, n9
}

func TestMT7663TXDescriptor(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	unicast := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, tc := range []struct {
		frame []byte
		ch    int
		mcast bool
		rate  uint32
	}{{mgmt, 1, true, 0}, {unicast, 6, false, 0}, {mgmt, 36, true, 1<<6 | 11}, {unicast, 149, false, 1<<6 | 11}} {
		buf, err := buildTXFrame(tc.frame, tc.ch)
		if err != nil {
			t.Fatal(err)
		}
		if len(buf) < 4+64+len(tc.frame)+4 || len(buf)%4 != 0 || !bytes.Equal(buf[68:68+len(tc.frame)], tc.frame) {
			t.Fatalf("layout %d", len(buf))
		}
		if binary.LittleEndian.Uint32(buf[:4]) != uint32(64+len(tc.frame)) {
			t.Fatalf("usb header %x", buf[:4])
		}
		txwi := buf[4:68]
		if w0 := binary.LittleEndian.Uint32(txwi); w0&0xffff != uint32(64+len(tc.frame)) || (w0>>26)&0x1f != lmacACBE {
			t.Fatalf("txd0 %#08x", w0)
		}
		if w1 := binary.LittleEndian.Uint32(txwi[4:]); w1&(1<<15) == 0 || (w1>>13)&3 != hdrFormat80211 || (w1>>8)&0x1f != 12 || (w1>>24)&3 != txTypeSF {
			t.Fatalf("txd1 %#08x", w1)
		}
		if w2 := binary.LittleEndian.Uint32(txwi[8:]); w2&(1<<29) == 0 || ((w2&(1<<10) != 0) != tc.mcast) {
			t.Fatalf("txd2 %#08x", w2)
		}
		if w3 := binary.LittleEndian.Uint32(txwi[12:]); w3&(1<<31) == 0 || (w3>>11)&0x1f != basicTxRetry {
			t.Fatalf("txd3 %#08x", w3)
		}
		if w5 := binary.LittleEndian.Uint32(txwi[20:]); w5&(1<<10) == 0 || w5&(1<<13) == 0 {
			t.Fatalf("txd5 %#08x", w5)
		}
		if w6 := binary.LittleEndian.Uint32(txwi[24:]); w6&(1<<2) == 0 || (w6>>16)&0xfff != tc.rate {
			t.Fatalf("txd6 %#08x", w6)
		}
		fcv := binary.LittleEndian.Uint16(tc.frame)
		fcType, fcSub := (fcv>>2)&3, (fcv>>4)&0xf
		if w7 := binary.LittleEndian.Uint32(txwi[28:]); (w7>>11)&0x1f != 0x18 || w7>>20&3 != uint32(fcType) || w7>>16&0xf != uint32(fcSub) {
			t.Fatalf("txd7 %#08x", w7)
		}
		if w8 := binary.LittleEndian.Uint32(txwi[32:]); w8 != uint32(fcType<<4|fcSub) {
			t.Fatalf("txd8 %#08x", w8)
		}
	}
	if _, err := buildTXFrame(nil, 1); err == nil {
		t.Fatal("accepted empty TX")
	}
	if _, err := buildTXFrame(make([]byte, txMaxFrame+1), 1); err == nil {
		t.Fatal("accepted oversized TX")
	}
	if _, err := buildTXFrame([]byte{0x80, 0}, 1); err == nil {
		t.Fatal("accepted truncated header")
	}
}

func TestMT7663FirmwareParser(t *testing.T) {
	makeFW := func(nregion byte, region []byte) []byte {
		buf := make([]byte, 0, len(region)+int(nregion)*40+36)
		buf = append(buf, region...)
		for i := int(nregion) - 1; i >= 0; i-- {
			tail := make([]byte, 40)
			binary.LittleEndian.PutUint32(tail[16:], 0x200000+uint32(i)*0x1000)
			binary.LittleEndian.PutUint32(tail[20:], uint32(len(region)))
			buf = append(buf, tail...)
		}
		common := make([]byte, 36)
		common[2] = nregion
		copy(common[8:], "fw-version")
		buf = append(buf, common...)
		return buf
	}
	fw := makeFW(1, bytes.Repeat([]byte{0x5a}, 120))
	regions, err := parseN9Regions(fw)
	if err != nil || len(regions) != 1 || regions[0].addr != 0x200000 || len(regions[0].data) != 120 {
		t.Fatalf("regions %+v err %v", regions, err)
	}
	if _, err := parseN9Regions(nil); err == nil {
		t.Fatal("accepted truncated firmware")
	}
	bad := makeFW(1, []byte{1, 2, 3})
	bad[len(bad)-36+2] = 0
	if _, err := parseN9Regions(bad); err == nil {
		t.Fatal("accepted zero region count")
	}
	bad = makeFW(1, []byte{1, 2, 3})
	bad[len(bad)-76+20] = 0xff // oversized img_size
	if _, err := parseN9Regions(bad); err == nil {
		t.Fatal("accepted oversized region")
	}
	bad = makeFW(1, []byte{1, 2, 3})
	binary.LittleEndian.PutUint32(bad[len(bad)-76+20:], 10) // size larger than region data
	if _, err := parseN9Regions(bad); err == nil {
		t.Fatal("accepted region outside image")
	}
	if _, err := parsePatch(nil); err == nil {
		t.Fatal("accepted empty patch")
	}
	if _, err := parsePatch(make([]byte, patchHeaderSize)); err == nil {
		t.Fatal("accepted patch without body")
	}
	p, err := parsePatch(make([]byte, patchHeaderSize+5))
	if err != nil || len(p) != 5 {
		t.Fatalf("patch %x %v", p, err)
	}
	if got := nextMCUSeq(0); got != 1 || nextMCUSeq(15) != 1 || nextMCUSeq(14) != 15 {
		t.Fatalf("seq wrap %d %d %d", nextMCUSeq(0), nextMCUSeq(15), nextMCUSeq(14))
	}
}

func TestMT7663MCUPackets(t *testing.T) {
	pkt, err := buildMCUCommand(mcuCmdFWScatter, []byte{1, 2, 3}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(pkt) != 64+3 || pkt[4+36] != mcuCmdFWScatter || pkt[4+37] != mcuPacketID || pkt[4+39] != 7 || !bytes.Equal(pkt[68:71], []byte{1, 2, 3}) {
		t.Fatalf("scatter %x", pkt)
	}
	if binary.LittleEndian.Uint16(pkt[4+32:]) != 3+32 {
		t.Fatalf("mcu len field %d", binary.LittleEndian.Uint16(pkt[4+32:]))
	}
	if binary.LittleEndian.Uint16(pkt[4+34:]) != uint16(mcuTxPortMCU<<15|mcuQueueFWDL<<10) {
		t.Fatalf("pq id %#x", binary.LittleEndian.Uint16(pkt[4+34:]))
	}
	if pkt[4+38] != 3 || pkt[4+41] != 0 || pkt[4+43] != 0 {
		t.Fatalf("scatter header %x", pkt[4+36:4+44])
	}
	if len(pkt) != 4+64+3+((4-67%4)%4+4) {
		t.Fatalf("padding len %d", len(pkt))
	}
	cmd := uint32(mcuCmdExtCID) | uint32(mcuExtChannelSwitch)<<8
	pkt, err = buildMCUCommand(cmd, []byte{36}, 9)
	if err != nil {
		t.Fatal(err)
	}
	if pkt[4+36] != mcuCmdExtCID || pkt[4+38] != 1 || pkt[4+41] != mcuExtChannelSwitch || pkt[4+43] != 1 {
		t.Fatalf("ext cmd header %x", pkt[4+36:4+44])
	}
	if binary.LittleEndian.Uint16(pkt[4+32:]) != 1+32 {
		t.Fatal("command mcu len field")
	}
	if _, err := buildMCUCommand(0, make([]byte, 0x10000), 1); err == nil {
		t.Fatal("accepted oversized MCU payload")
	}
	if _, err := buildMCUFWScatter(nil, 1); err == nil {
		t.Fatal("accepted empty scatter")
	}
	// Response parsing: RX_EVENT with flag 0 and matching seq.
	resp := make([]byte, 32)
	binary.LittleEndian.PutUint32(resp, 32|uint32(7)<<29)
	resp[21] = 5
	copy(resp[28:], []byte{0xaa, 0xbb, 0xcc, 0xdd})
	seq, body, ok := mcuRespPrefix(resp)
	if !ok || seq != 5 || len(body) != 8 || !bytes.Equal(body[4:], []byte{0xaa, 0xbb, 0xcc, 0xdd}) {
		t.Fatalf("resp %d %x ok=%v", seq, body, ok)
	}
	if _, _, ok := mcuRespPrefix(resp[:27]); ok {
		t.Fatal("accepted short response")
	}
	if _, _, ok := mcuRespPrefix(nil); ok {
		t.Fatal("accepted nil response")
	}
	bad := bytes.Clone(resp)
	binary.LittleEndian.PutUint32(bad, 32|uint32(0)<<29)
	if _, _, ok := mcuRespPrefix(bad); ok {
		t.Fatal("accepted non-event response")
	}
	bad = bytes.Clone(resp)
	binary.LittleEndian.PutUint32(bad, 32|uint32(7)<<29|1<<16)
	if _, _, ok := mcuRespPrefix(bad); ok {
		t.Fatal("accepted NORMAL_MCU frame as event")
	}
	bad = bytes.Clone(resp)
	binary.LittleEndian.PutUint32(bad, 100|uint32(7)<<29)
	if _, _, ok := mcuRespPrefix(bad); ok {
		t.Fatal("accepted truncated event length")
	}
}

func makeN9Firmware(region []byte) []byte {
	buf := append([]byte{}, region...)
	reg := make([]byte, 40)
	binary.LittleEndian.PutUint32(reg[16:], 0x200000)
	binary.LittleEndian.PutUint32(reg[20:], uint32(len(region)))
	buf = append(buf, reg...)
	common := make([]byte, 36)
	common[2] = 1
	copy(common[8:], "v9")
	buf = append(buf, common...)
	return buf
}

func TestMT7663Prepare(t *testing.T) {
	f := newFakeBus()
	dev, ok := usr.Lookup(0x0e8d, 0x7663)
	if !ok || dev.Info.ReceiveOnly || !dev.Info.NeedsFirmware || dev.InterfaceClass != gousb.ClassVendorSpec {
		t.Fatalf("profile %+v", dev)
	}
	d := dev.New().(*driver)
	progressed := false
	if err := d.Prepare(context.Background(), &f.usb, func(float64, string) { progressed = true }); err != nil {
		t.Fatal(err)
	}
	if !progressed || d.MAC().String() != "02:01:02:03:04:05" || d.revision != 2 || len(d.eeprom) != mt7663EepromSize || !slices.Contains(d.Channels(), 165) {
		t.Fatalf("prepared %s rev=%d eeprom=%d", d.MAC(), d.revision, len(d.eeprom))
	}
	if err := d.Prepare(context.Background(), &f.usb, nil); err == nil {
		t.Fatal("double prepare accepted")
	}
	// Errors: nil USB, wrong chip, bad eFuse signature/MAC/empty, I/O error.
	if err := (&driver{}).Prepare(context.Background(), nil, nil); err == nil {
		t.Fatal("accepted nil device")
	}
	bad := newFakeBus()
	bad.regs[mt7663HWChipID] = 0x7615
	if err := (&driver{}).Prepare(context.Background(), &bad.usb, nil); err == nil {
		t.Fatal("accepted wrong chip")
	}
	bad = newFakeBus()
	copy(bad.eeprom, make([]byte, 16))
	if err := (&driver{}).Prepare(context.Background(), &bad.usb, nil); err == nil {
		t.Fatal("accepted invalid eFuse signature")
	}
	bad = newFakeBus()
	copy(bad.eeprom[4:], []byte{1, 2, 3, 4, 5, 6})
	if err := (&driver{}).Prepare(context.Background(), &bad.usb, nil); err == nil {
		t.Fatal("accepted multicast MAC")
	}
	bad = newFakeBus()
	bad.usb.ControlIn = func(req byte, v, i uint16, p []byte) error {
		addr := uint32(v)<<16 | uint32(i)
		if addr == mt7663EfuseBase {
			putLE(p, 1<<30)
			return nil
		}
		return bad.controlIn(req, v, i, p)
	}
	if err := (&driver{}).Prepare(context.Background(), &bad.usb, nil); err == nil {
		t.Fatal("accepted empty eFuse")
	}
	bad = newFakeBus()
	bad.failIn = true
	if err := (&driver{}).Prepare(context.Background(), &bad.usb, nil); err == nil {
		t.Fatal("lost I/O error")
	}
	// Both registered IDs work.
	if dev2, ok := usr.Lookup(0x043e, 0x310c); !ok || dev2.Info.Name != "MediaTek MT7663U" {
		t.Fatalf("second ID missing: %+v", dev2)
	}
}

func TestMT7663DriverOpenFlow(t *testing.T) {
	patch, _ := writeFirmwareFiles(t)
	target := newFakeTarget()
	readCh := make(chan []byte, 2)
	d := &driver{
		open: func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
			return func(ctx context.Context, p []byte) (int, error) {
				select {
				case data := <-readCh:
					if data == nil {
						return 0, errors.New("unplugged")
					}
					return copy(p, data), nil
				case <-ctx.Done():
					return 0, ctx.Err()
				}
			}, target.writeCommand, target.writeData, nil
		},
		openCmd: func(*usr.USB) (bulkRead, error) { return target.readResponse, nil },
	}
	ctx := context.Background()
	if err := d.Open(ctx); err == nil {
		t.Fatal("opened before prepare")
	}
	if err := d.Prepare(ctx, &target.bus.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := d.Open(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })

	// Verify firmware sequence: patch body then N9 region payloads, and
	// the MCU command flow (semaphore, downloads, start, eeprom, mac, rx path,
	// channel switch, sku).
	wantFW := append(bytes.Clone(patch[patchHeaderSize:]), bytes.Repeat([]byte{0x22}, 90)...)
	var got []byte
	for _, w := range target.fwWrites {
		got = append(got, w...)
	}
	if !bytes.Equal(got, wantFW) {
		t.Fatalf("firmware payload %d want %d", len(got), len(wantFW))
	}
	if !target.bus.powered || !target.bus.n9Ready {
		t.Fatalf("power/n9 ready powered=%v n9=%v", target.bus.powered, target.bus.n9Ready)
	}
	var cmds []uint32
	var initDownloads int
	for _, c := range target.commands {
		cmds = append(cmds, c.cmd)
		if c.cmd == mcuBaseTargetReq {
			if len(c.payload) != 12 {
				t.Fatalf("init download payload %d", len(c.payload))
			}
			initDownloads++
		}
	}
	if initDownloads != 2 { // patch + 1 N9 region
		t.Fatalf("init downloads %d cmds %x", initDownloads, cmds)
	}
	if target.bus.regs[mt7663UdmaTXQsel]&mt7663FwDLEna != 0 {
		t.Fatal("FW_DL_EN not cleared")
	}
	if target.bus.regs[mt7663UdmaWLCfg0]&(mt7663WLRxEn|mt7663WLTxEn) != mt7663WLRxEn|mt7663WLTxEn {
		t.Fatalf("UDMA disabled %#x", target.bus.regs[mt7663UdmaWLCfg0])
	}
	if target.bus.regs[mt7663DmaShdlBase+0x0d0] != 0x42104210 || target.bus.regs[mt7663UdmaWLCfg1] != 80000<<8|1 {
		t.Fatal("DMA scheduler registers missing")
	}
	if !bytes.Equal(target.eepromSent, d.eeprom) {
		t.Fatalf("eeprom upload mismatch (len %d)", len(target.eepromSent))
	}
	if len(target.macEnabled) == 0 || !target.macEnabled[0] || len(target.skuEnabled) == 0 || !target.skuEnabled[0] {
		t.Fatalf("mac/sku enable %v %v", target.macEnabled, target.skuEnabled)
	}
	if len(target.chanSeen) != 2 || target.chanSeen[0] != 1 || target.chanSeen[1] != 1 {
		t.Fatalf("initial channels %v", target.chanSeen)
	}

	// TX injection over data endpoint.
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 2, 1, 2, 3, 4, 5, 2, 1, 2, 3, 4, 5, 0, 0}
	dataBefore := len(target.data)
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if len(target.data) != dataBefore+1 || len(target.data[dataBefore]) != 4+64+24+4 {
		t.Fatalf("TX write len %d", len(target.data[dataBefore]))
	}
	if err := d.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX")
	}
	target.failWrite = errors.New("bus down")
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("lost TX write error")
	}
	target.failWrite = nil
	// Short TX write.
	short := &txSink{short: true}
	d.txMu.Lock()
	oldTx := d.tx
	d.tx = short.write
	d.txMu.Unlock()
	if err := d.InjectFrame(mgmt); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
	d.txMu.Lock()
	d.tx = oldTx
	d.txMu.Unlock()

	// Channel switch sends MCU channel-switch/sku commands and updates state.
	if err := d.SetChannel(15, false); err == nil {
		t.Fatal("accepted invalid channel")
	}
	before := len(target.commands)
	if err := d.SetChannel(36, false); err != nil {
		t.Fatal(err)
	}
	if d.channel != 36 || d.tuned.Load() != 36 || len(target.commands) != before+2 {
		t.Fatalf("channel %d tuned=%d cmds=%d", d.channel, d.tuned.Load(), len(target.commands)-before)
	}
	last := target.commands[len(target.commands)-2]
	if last.cmd != mcuExtCmd(mcuExtChannelSwitch) || last.payload[0] != 36 {
		t.Fatalf("channel command %+v", last)
	}
	if err := d.SetChannel(36, false); err != nil {
		t.Fatal("same channel error")
	}
	if err := d.InjectFrame(mgmt); err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(target.data[len(target.data)-1][4+24:])&(0xfff<<16) != uint32(1<<6|11)<<16 {
		t.Fatal("5 GHz TX rate not selected")
	}
	// Tune command failure preserves previous channel.
	target.failOn = mcuExtCmd(mcuExtChannelSwitch)
	if err := d.SetChannel(6, false); err == nil {
		t.Fatal("lost tune error")
	}
	if d.channel != 36 || d.tuned.Load() != 36 {
		t.Fatalf("channel corrupted after tune error: %d/%d", d.channel, d.tuned.Load())
	}
	target.failOn = 0

	// Disconnect and close lifecycle.
	readCh <- nil
	select {
	case <-d.Disconnected():
	case <-time.After(time.Second):
		t.Fatal("disconnect not reported")
	}
	if err := d.SetChannel(1, false); err == nil {
		t.Fatal("tuned after disconnect")
	}
	// Close sends monitor disable commands and clears UDMA gates.
	beforeMAC := len(target.macEnabled)
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if len(target.macEnabled) != beforeMAC+1 || target.macEnabled[len(target.macEnabled)-1] {
		t.Fatalf("stop monitor MAC commands %v", target.macEnabled)
	}
	if target.bus.regs[mt7663UdmaWLCfg0]&(mt7663WLRxEn|mt7663WLTxEn) != 0 {
		t.Fatal("UDMA still enabled after close")
	}
	if err := d.InjectFrame(mgmt); err == nil {
		t.Fatal("transmit after close")
	}
}

func TestMT7663FirmwareAndCommandErrors(t *testing.T) {
	// Missing firmware assets.
	writeFirmwareFiles(t)
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(t.TempDir(), "missing"))
	f := newFakeBus()
	d := &driver{open: func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
		return func(ctx context.Context, p []byte) (int, error) { <-ctx.Done(); return 0, ctx.Err() }, (&txSink{}).write, (&txSink{}).write, nil
	}, openCmd: func(*usr.USB) (bulkRead, error) { return nil, nil }}
	if err := d.Prepare(context.Background(), &f.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := d.Open(context.Background()); err == nil {
		t.Fatal("opened without firmware")
	}

	// Boot error cases via a prepared driver and controllable targets.
	cases := []struct {
		name   string
		mutate func(*fakeTarget)
		ctx    func() (context.Context, context.CancelFunc)
		want   string
	}{
		{"patch sem fail", func(t *fakeTarget) { t.patchGet = 0 }, nil, "semaphore get"},
		{"patch sem already", func(t *fakeTarget) { t.patchGet = mcuPatchISDL }, nil, ""},
		{"patch rel fail", func(t *fakeTarget) { t.patchRel = 0 }, nil, "release"},
		{"patch finish fail", func(t *fakeTarget) { t.failOn = mcuBasePatchFinish }, nil, "command failure"},
		{"start fail", func(t *fakeTarget) { t.failOn = mcuBaseFWStartReq }, nil, "command failure"},
		{"n9 timeout", func(t *fakeTarget) { t.mutateStartNoReady() }, func() (context.Context, context.CancelFunc) {
			return context.WithTimeout(context.Background(), 5*time.Millisecond)
		}, "deadline"},
		{"eeprom command fail", func(t *fakeTarget) { t.failOn = mcuExtCmd(mcuExtEfuseBuffer) }, nil, "command failure"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writeFirmwareFiles(t)
			target := newFakeTarget()
			tc.mutate(target)
			drv := &driver{
				open: func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
					return func(ctx context.Context, p []byte) (int, error) { <-ctx.Done(); return 0, ctx.Err() }, target.writeCommand, target.writeData, nil
				},
				openCmd: func(*usr.USB) (bulkRead, error) { return target.readResponse, nil },
			}
			if err := drv.Prepare(context.Background(), &target.bus.usb, nil); err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			if tc.ctx != nil {
				var cancel context.CancelFunc
				ctx, cancel = tc.ctx()
				defer cancel()
			}
			err := drv.Open(ctx)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("already-downloaded patch should open: %v", err)
				}
				_ = drv.Close()
				return
			}
			if err == nil || !bytes.Contains([]byte(err.Error()), []byte(tc.want)) {
				t.Fatalf("error %v want %q", err, tc.want)
			}
		})
	}
	// Truncated patch and bad N9 trailer fail before touching the target.
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "mt7663pr2h_rebb.bin"), []byte("short"), 0600)
	os.WriteFile(filepath.Join(dir, "mt7663_n9_rebb.bin"), []byte("short"), 0600)
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", dir)
	target := newFakeTarget()
	drv := &driver{
		open: func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
			return func(ctx context.Context, p []byte) (int, error) { <-ctx.Done(); return 0, ctx.Err() }, target.writeCommand, target.writeData, nil
		},
		openCmd: func(*usr.USB) (bulkRead, error) { return target.readResponse, nil },
	}
	if err := drv.Prepare(context.Background(), &target.bus.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := drv.Open(context.Background()); err == nil {
		t.Fatal("accepted truncated firmware")
	}
	// Command timeout without responses.
	writeFirmwareFiles(t)
	target2 := newFakeTarget()
	target2.responses = make(chan []byte) // never receives
	drv2 := &driver{
		open: func(*usr.USB) (bulkRead, bulkWrite, bulkWrite, error) {
			return func(ctx context.Context, p []byte) (int, error) { <-ctx.Done(); return 0, ctx.Err() }, target2.writeCommand, target2.writeData, nil
		},
		openCmd: func(*usr.USB) (bulkRead, error) {
			return func(ctx context.Context, p []byte) (int, error) { <-ctx.Done(); return 0, ctx.Err() }, nil
		},
	}
	if err := drv2.Prepare(context.Background(), &target2.bus.usb, nil); err != nil {
		t.Fatal(err)
	}
	if err := drv2.Open(context.Background()); err == nil {
		t.Fatal("accepted missing MCU response")
	}
	// Missing command opener / open failure.
	drv3 := &driver{openCmd: nil}
	if err := drv3.Open(context.Background()); err == nil {
		t.Fatal("opened without command opener")
	}
}

func (t *fakeTarget) mutateStartNoReady() {
	t.suppressReady = true
}
