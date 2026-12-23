package rtl8852

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"
)

type secSpec struct {
	addr     uint32
	kind     byte
	data     []byte
	checksum bool
	mssc     uint32
}

func makeFirmware(hdrVer byte, secs []secSpec, dyn bool) []byte {
	base := 32
	if hdrVer == 1 {
		base = 48
	}
	baseLen := base + 16*len(secs)
	hdrLen := baseLen
	if dyn {
		hdrLen += 8
	}
	header := make([]byte, hdrLen)
	header[15] = hdrVer
	header[25] = byte(len(secs))
	if dyn {
		header[30] = 1
		if hdrVer == 0 {
			header[14] = byte(hdrLen)
		} else {
			binary.LittleEndian.PutUint16(header[22:], uint16(hdrLen))
		}
		binary.LittleEndian.PutUint32(header[baseLen:], 8)
		binary.LittleEndian.PutUint32(header[baseLen+4:], 1)
	}
	// Build section content first.
	var content []byte
	for i, s := range secs {
		off := base + i*16
		binary.LittleEndian.PutUint32(header[off:], s.addr)
		w1 := uint32(len(s.data)&0xffffff) | uint32(s.kind)<<24
		if s.checksum {
			w1 |= 1 << 28
		}
		binary.LittleEndian.PutUint32(header[off+4:], w1)
		binary.LittleEndian.PutUint32(header[off+8:], s.mssc)
		content = append(content, s.data...)
		if s.checksum {
			content = append(content, make([]byte, 8)...)
		}
	}
	return append(header, content...)
}

func TestRTL8852ParseFirmwareLegacy(t *testing.T) {
	sec1 := bytes.Repeat([]byte{0x11}, 64)
	sec2 := bytes.Repeat([]byte{0x22}, 80)
	for _, ver := range []byte{0, 1} {
		data := makeFirmware(ver, []secSpec{{0x200000, 0, sec1, true, 0}, {0x400000, 1, sec2, false, 0}}, false)
		img, err := parseFirmware(data, 0)
		if err != nil {
			t.Fatalf("ver %d: %v", ver, err)
		}
		if img.hdrVer != ver || len(img.header) == 0 || len(img.sections) != 2 {
			t.Fatalf("ver %d image %+v", ver, img)
		}
		if !bytes.Equal(img.sections[0].data, append(bytes.Clone(sec1), make([]byte, 8)...)) || !bytes.Equal(img.sections[1].data, sec2) || img.sections[1].addr != 0x400000 || img.sections[1].kind != 1 {
			t.Fatalf("ver %d sections %+v", ver, img.sections)
		}
		if binary.LittleEndian.Uint16(img.header[28:]) != fwdlChunkSize {
			t.Fatalf("ver %d part size not patched: %x", ver, img.header[28:30])
		}
		// The checksum flag appends eight bytes to section 0.
		if len(img.sections[0].data) != 64+8 || len(img.sections[1].data) != 80 {
			t.Fatalf("ver %d sizes %d %d", ver, len(img.sections[0].data), len(img.sections[1].data))
		}
	}
}

func TestRTL8852ParseFirmwareDynamicAndSecurity(t *testing.T) {
	// Dynamic header is trimmed to the base header.
	data := makeFirmware(1, []secSpec{{0x1000, 0, []byte{1, 2, 3}, false, 0}}, true)
	img, err := parseFirmware(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(img.header) != 48+16 {
		t.Fatalf("dynamic header len %d", len(img.header))
	}
	// Unformatted MSS security section: section data plus mssc*512 bytes.
	sec := bytes.Repeat([]byte{0x33}, 32)
	extra := make([]byte, fwdlSecuritySize)
	data = makeFirmware(1, []secSpec{{0x2000, fwdlSecurityType, sec, false, 1}}, false)
	data = append(data, extra...)
	img, err = parseFirmware(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(img.sections) != 1 || !bytes.Equal(img.sections[0].data, sec) {
		t.Fatalf("security section %+v", img.sections)
	}
	// Formatted MSS pool: 62-byte section data plus MSS pool header (32 bytes
	// + 8-byte bitmask table) and one 512-byte key signature.
	secData := make([]byte, 62)
	binary.LittleEndian.PutUint16(secData[60:], uint16(512<<2))
	pool := make([]byte, 32+1)
	copy(pool, mssSignature)
	pool[16] = 0 // defen off: remap table is one byte (8*1*1/8)
	pool[20] = 0 // bitmask
	pool[21] = 1 // mssdev_max
	binary.LittleEndian.PutUint16(pool[22:], 1)
	binary.LittleEndian.PutUint16(pool[24:], 1)
	binary.LittleEndian.PutUint16(pool[26:], 8)
	binary.LittleEndian.PutUint32(pool[12:], 33)
	content := append(append(append([]byte{}, secData...), pool...), bytes.Repeat([]byte{0x55}, 512)...)
	fw := makeFirmware(1, []secSpec{{0x3000, fwdlSecurityType, secData, false, 0xff}}, false)
	fw = append(fw, content[len(secData):]...)
	img, err = parseFirmware(fw, 0)
	if err != nil {
		t.Fatalf("formatted MSS: %v", err)
	}
	if len(img.sections) != 1 || !bytes.Equal(img.sections[0].data, secData) {
		t.Fatal("missing formatted security section")
	}
}

func TestRTL8852ParseFirmwareMFW(t *testing.T) {
	fw0 := makeFirmware(1, []secSpec{{0x1000, 0, []byte("old"), false, 0}}, false)
	fw1 := makeFirmware(1, []secSpec{{0x2000, 0, []byte("new"), false, 0}}, false)
	off0 := 16 + 2*16
	off1 := off0 + len(fw0)
	container := make([]byte, off1+len(fw1))
	container[0] = 0xff
	container[1] = 2
	for i, e := range []struct {
		cv   byte
		off  int
		size int
		typ  byte
		mp   byte
	}{{0, off0, len(fw0), 1, 0}, {2, off1, len(fw1), 1, 0}} {
		p := 16 + i*16
		container[p] = e.cv
		container[p+1] = e.typ
		container[p+2] = e.mp
		binary.LittleEndian.PutUint32(container[p+4:], uint32(e.off))
		binary.LittleEndian.PutUint32(container[p+8:], uint32(e.size))
	}
	copy(container[off0:], fw0)
	copy(container[off1:], fw1)
	img, err := parseFirmware(container, 1)
	if err != nil || len(img.sections) != 1 || string(img.sections[0].data) != "old" {
		t.Fatalf("cut 1: %+v %v", img, err)
	}
	img, err = parseFirmware(container, 2)
	if err != nil || string(img.sections[0].data) != "new" {
		t.Fatalf("cut 2: %+v %v", img, err)
	}
	// No matching normal type / malformed container.
	container[16+1] = 9
	container[16+16+1] = 9
	if _, err := parseFirmware(container, 2); err == nil {
		t.Fatal("accepted container without normal firmware")
	}
}

func TestRTL8852ParseFirmwareErrors(t *testing.T) {
	valid := makeFirmware(1, []secSpec{{0x1000, 0, []byte{1, 2, 3, 4}, false, 0}}, false)
	cases := map[string][]byte{
		"short":       valid[:31],
		"bad version": append([]byte{}, valid...),
		"zero sec":    append([]byte{}, valid...),
		"trailing":    append(append([]byte{}, valid...), 0xaa),
		"bad mfw":     {0xff, 0},
		"bad mss sig": nil,
	}
	cases["bad version"][15] = 7
	cases["zero sec"][25] = 0
	for name, data := range cases {
		if name == "bad mss sig" {
			s := bytes.Repeat([]byte{0xaa}, 16)
			s[8] = 0x99
			// section kind 9, mssc formatted (0xff), oversized content
			fw := makeFirmware(1, []secSpec{{0, fwdlSecurityType, s, false, 0xff}}, false)
			binary.LittleEndian.PutUint32(fw[48+8:], 0xff)
			fw = append(fw, make([]byte, 120)...)
			data = fw
		}
		if _, err := parseFirmware(data, 2); err == nil {
			t.Fatalf("accepted malformed %s", name)
		}
	}
	// Dynamic header length mismatch.
	dyn := makeFirmware(1, []secSpec{{0, 0, []byte{1}, false, 0}}, true)
	binary.LittleEndian.PutUint32(dyn[48+16:], 12)
	if _, err := parseFirmware(dyn, 0); err == nil {
		t.Fatal("accepted bad dynamic header")
	}
	// Formatted MSS checks.
	bad := make([]byte, 120)
	if _, err := parseFormattedMSS(bad, 0, false); err == nil {
		t.Fatal("accepted bad MSS signature")
	}
	copy(bad, mssSignature)
	bad[20] = 1
	if _, err := parseFormattedMSS(bad, 0, false); err == nil {
		t.Fatal("accepted bad MSS format")
	}
	bad[20] = 0
	bad[21] = 1
	bad[16] = 0
	binary.LittleEndian.PutUint16(bad[22:], 1)
	binary.LittleEndian.PutUint16(bad[24:], 1)
	binary.LittleEndian.PutUint16(bad[26:], 8)
	binary.LittleEndian.PutUint32(bad[12:], 33)
	if n, err := parseFormattedMSS(bad, 0, false); err != nil || n != 32+1+512 {
		t.Fatalf("formatted MSS len %d err %v", n, err)
	}
	if _, err := parseFormattedMSS(bad[:20], 0, false); err == nil {
		t.Fatal("accepted truncated MSS header")
	}
}

func TestRTL8852FirmwarePackets(t *testing.T) {
	sec := bytes.Repeat([]byte{0x5a}, 2100)
	img := &fwImage{hdrVer: 1, header: bytes.Repeat([]byte{0x7a}, 48), sections: []fwSection{{addr: 0x1000, data: sec}}}
	hdr := buildFirmwareHeaderPacket(img)
	if len(hdr) != h2cDescSize+h2cHeaderSize+48 {
		t.Fatalf("header packet length %d", len(hdr))
	}
	if w0 := binary.LittleEndian.Uint32(hdr); w0 != uint32(fwdlRtw89DMAH2C)<<16 {
		t.Fatalf("body0 %#x", w0)
	}
	if sz := binary.LittleEndian.Uint32(hdr[8:]) & 0x3fff; sz != uint32(h2cHeaderSize+48) {
		t.Fatalf("body2 size %d", sz)
	}
	if h2cHdr := binary.LittleEndian.Uint32(hdr[h2cDescSize:]); h2cHdr&0x3 != 1 || (h2cHdr>>2)&0x3f != 3 || (h2cHdr>>8)&0xff != 0 {
		t.Fatalf("fwcmd header0 %#x", h2cHdr)
	}
	if total := binary.LittleEndian.Uint32(hdr[h2cDescSize+4:]) & 0x3fff; total != uint32(h2cHeaderSize+48) {
		t.Fatalf("fwcmd header1 len %d", total)
	}
	chunk := buildFirmwareChunkPacket(bytes.Repeat([]byte{0x42}, 100))
	if binary.LittleEndian.Uint32(chunk)&(1<<20) == 0 || binary.LittleEndian.Uint32(chunk[8:])&0x3fff != 100 {
		t.Fatalf("chunk descriptor %x", chunk[:16])
	}
	// Padding when descriptor+payload is a multiple of 512 bytes.
	pad := buildH2CPacket(make([]byte, 512-h2cDescSize), false, 0)
	if len(pad) != 512+4 || binary.LittleEndian.Uint32(pad[8:])&0x3fff != 512-h2cDescSize+4 {
		t.Fatalf("padding packet len %d", len(pad))
	}
	// uploadFirmware sends header then two chunks in order.
	var writes [][]byte
	w := func(_ context.Context, p []byte) (int, error) {
		writes = append(writes, bytes.Clone(p))
		return len(p), nil
	}
	if err := uploadFirmware(context.Background(), w, img); err != nil {
		t.Fatal(err)
	}
	if len(writes) != 3 || binary.LittleEndian.Uint32(writes[1])&(1<<20) == 0 || len(writes[1])-h2cDescSize != fwdlChunkSize || len(writes[2])-h2cDescSize != len(sec)-fwdlChunkSize {
		t.Fatalf("writes %d", len(writes))
	}
	if err := uploadFirmware(context.Background(), func(context.Context, []byte) (int, error) { return 0, io.ErrShortWrite }, img); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write %v", err)
	}
	if err := uploadFirmware(context.Background(), w, nil); err == nil {
		t.Fatal("accepted nil image")
	}
}
