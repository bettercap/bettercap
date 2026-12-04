package mt792x

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixtureImages(f Family) (patch, ram []byte) {
	le, be := binary.LittleEndian, binary.BigEndian
	patch = make([]byte, 160+1016)
	be.PutUint32(patch[44:], 1)
	for i, v := range []uint32{2, 160, 1016, 0x900000, 1016, 0x01000002} {
		be.PutUint32(patch[96+4*i:], v)
	}
	for i := 160; i < len(patch); i++ {
		patch[i] = byte(i)
	}
	ram = make([]byte, 4120+36+80)
	for i := range 4120 {
		ram[i] = byte(i >> 5)
	}
	d := ram[4120:]
	le.PutUint32(d[16:], 0x904000)
	le.PutUint32(d[20:], 4116)
	d[24] = 0x21
	le.PutUint32(d[60:], 4)
	d[64] = 0x40
	tr := d[80:]
	tr[0], tr[2] = 0x0d, 2
	if f == MT7925AU {
		tr[0] = 0x18
	}
	le.PutUint32(tr[32:], crc32.ChecksumIEEE(ram[:len(ram)-4]))
	return
}

func TestImageValidation(t *testing.T) {
	for _, f := range []Family{MT7921AU, MT7925AU} {
		patch, ram := fixtureImages(f)
		files, err := parseImages(f, patch, ram)
		if err != nil || len(files.ram) != 1 || files.start != 0x904000 || !bytes.Equal(files.ram[0].data, ram[:4116]) {
			t.Fatal(f, files.start, err)
		}
		if f == MT7925AU && (files.patch[0].mode != 0x8000000d || files.ram[0].mode != 0x80000009) {
			t.Fatal(files.patch[0].mode, files.ram[0].mode)
		}
		for _, modify := range []func([]byte, []byte){
			func(p, r []byte) { p[47] = 17 }, func(p, r []byte) { p[103] = 0 }, func(p, r []byte) { p[108] = 255; p[109] = 255; p[110] = 255; p[111] = 255 },
			func(p, r []byte) { r[len(r)-36] = 0 }, func(p, r []byte) { r[0] ^= 1 }, func(p, r []byte) {
				r[4120+20] = 0xff
				binary.LittleEndian.PutUint32(r[len(r)-4:], crc32.ChecksumIEEE(r[:len(r)-4]))
			},
		} {
			p, r := bytes.Clone(patch), bytes.Clone(ram)
			modify(p, r)
			if _, err := parseImages(f, p, r); err == nil {
				t.Fatal("invalid image accepted", f)
			}
		}
	}
}

func TestDMAWire(t *testing.T) {
	for _, f := range []Family{MT7921AU, MT7925AU} {
		for _, resume := range []bool{false, true} {
			mem := map[uint32]uint32{}
			h := sha256.New()
			r := registers{ctx: context.Background(), ctrl: func(typ, req byte, hi, lo uint16, data []byte) (int, error) {
				reg := uint32(hi)<<16 | uint32(lo)
				v, ok := mem[reg]
				if !ok {
					v = 0x40302010
				}
				if typ&128 != 0 {
					binary.LittleEndian.PutUint32(data, v)
				} else {
					v = binary.LittleEndian.Uint32(data)
					mem[reg] = v
				}
				h.Write([]byte{typ})
				h.Write(words32(reg, v))
				return 4, nil
			}}
			r.dma(f, resume)
			want := "65413d2761340524ee5246a1fa5f32b346e62287112fef28f0b8ed48833a0fa3"
			if f == MT7925AU {
				want = "302e8d07d9abb464fc194a9870ca892201e74f95d791f9aab5218db7e46ada93"
			}
			if resume {
				want = "950848da4e1b57230751717c78f89e782164fa24f0889cae3433bc63de72c25e"
			}
			if got := fmt.Sprintf("%x", h.Sum(nil)); got != want || r.err != nil {
				t.Fatal(f, resume, got, r.err)
			}
		}
	}
}

type bootROM struct {
	f                            Family
	events                       chan []byte
	digest                       hash.Hash
	commands                     []byte
	chunks, bytes, zero, release int
	pending                      uint32
	already, short, reject       bool
}

func newROM(f Family) *bootROM {
	return &bootROM{f: f, events: make(chan []byte, 8), digest: sha256.New()}
}
func (b *bootROM) read(ctx context.Context, out []byte) (int, error) {
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case e := <-b.events:
		return copy(out, e), nil
	}
}

func (b *bootROM) command(ctx context.Context, w []byte) (int, error) {
	if len(w) < 52 {
		return 0, io.ErrUnexpectedEOF
	}
	txd := w[4:]
	seq := txd[39]
	id := txd[36]
	if txd[43] == 6 {
		id = byte(binary.LittleEndian.Uint16(txd[34:]))
	}
	b.commands = append(b.commands, id)
	h := b.f.eventHeader()
	e := make([]byte, h)
	eid := byte(1)
	le := binary.LittleEndian
	switch id {
	case 0x10:
		eid = 4
		e[h-4] = 2
		if le.Uint32(txd[64:]) == 0 {
			e[h-4] = 3
			b.release++
		} else if b.already {
			e[h-4] = 1
		}
	case 1, 5:
		if b.pending != 0 {
			return 0, errors.New("overlapping downloads")
		}
		b.pending = le.Uint32(txd[68:])
	case 7:
		if b.reject {
			e[h-4] = 8
		}
	case 2:
		if b.pending != 0 {
			return 0, errors.New("firmware started mid-region")
		}
	case 0x8a, 0x0e:
		e = append(e, 2, 0, 0, 0)
		for tag, v := range []([]byte){{2, 3, 4, 5, 6, 7}, {0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 3}} {
			if b.f == MT7925AU {
				e = le.AppendUint16(e, uint16(tag+7))
				e = le.AppendUint16(e, uint16(len(v)+4))
			} else {
				e = le.AppendUint32(e, uint32(tag+7))
				e = le.AppendUint32(e, uint32(len(v)))
			}
			e = append(e, v...)
		}
	default:
		return 0, fmt.Errorf("unexpected command %#x", id)
	}
	le.PutUint32(e, uint32(len(e))|7<<27)
	e[h-8], e[h-7] = eid, seq
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case b.events <- e:
	}
	return len(w), nil
}

func (b *bootROM) scatter(_ context.Context, w []byte) (int, error) {
	if b.short {
		return len(w) - 1, nil
	}
	if len(w) == 0 {
		b.zero++
		return 0, nil
	}
	n := binary.LittleEndian.Uint32(w)
	if n > b.pending || n > 4096 || len(w) != 8+(int(n)+3)&^3 || !bytes.Equal(w[4+n:], make([]byte, len(w)-4-int(n))) {
		return 0, errors.New("bad scatter frame")
	}
	b.pending -= n
	b.bytes += int(n)
	b.chunks++
	b.digest.Write(w)
	return len(w), nil
}

func runROM(t *testing.T, b *bootROM, i images) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	m := startMCU(ctx, b.f, b.read, b.command, nil)
	defer m.close()
	regs := map[uint32]uint32{}
	r := registers{ctx: ctx, ctrl: func(typ, req byte, hi, lo uint16, p []byte) (int, error) {
		reg := uint32(hi)<<16 | uint32(lo)
		if req == 4 {
			regs[MT_CONN_ON_MISC] = 1
			return 0, nil
		}
		if typ&128 != 0 {
			binary.LittleEndian.PutUint32(p, regs[reg])
		} else {
			regs[reg] = binary.LittleEndian.Uint32(p)
		}
		return len(p), nil
	}}
	caps, err := coldFirmware(ctx, &r, download{m, b.scatter, 1024}, i)
	if err == nil && (caps.MAC.String() != "02:03:04:05:06:07" || regs[MT_WFDMA_HOST_CONFIG]&64 == 0) {
		t.Fatal(caps, regs)
	}
	return err
}

func TestROMDownload(t *testing.T) {
	for _, f := range []Family{MT7921AU, MT7925AU} {
		p, r := fixtureImages(f)
		i, err := parseImages(f, p, r)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"cold", "resident patch", "short scatter", "rejected patch"} {
			b := newROM(f)
			b.already = mode == "resident patch"
			b.short = mode == "short scatter"
			b.reject = mode == "rejected patch"
			err := runROM(t, b, i)
			switch mode {
			case "cold":
				if err != nil || b.release != 1 || b.zero != 1 || b.chunks != 3 || b.bytes != 5132 {
					t.Fatal(mode, f, b, err)
				}
			case "resident patch":
				if err != nil || b.release != 0 || b.bytes != 4116 {
					t.Fatal(mode, f, b, err)
				}
			case "short scatter":
				if !errors.Is(err, io.ErrShortWrite) || b.release != 1 {
					t.Fatal(mode, f, err)
				}
			case "rejected patch":
				if err == nil || !strings.Contains(err.Error(), "rejected") || b.release != 1 || b.bytes != 1016 {
					t.Fatal(mode, f, err)
				}
			}
		}
	}
}

// The firmware belongs to linux-firmware. An optional checkout lets this
// regression exercise every byte of the reference downloads without vendoring it.
func TestReferenceFirmware(t *testing.T) {
	root := os.Getenv("BETTERCAP_TEST_WIFIT3_CHIPS")
	if root == "" {
		t.Skip("set BETTERCAP_TEST_WIFIT3_CHIPS to the wifit3 chips directory")
	}
	for _, tc := range []struct {
		f             Family
		chunks, bytes int
		sum           string
	}{
		{MT7921AU, 196, 794816, "fc0d84ba3ef50fb856fa053c949242b4b5b0f8fdb5846a6cd6475114d1ce1291"},
		{MT7925AU, 313, 1275072, "558c94a3eaa1edde89b56e88171ea65e02e8fe0a78959a6b4388a2835bb055df"},
	} {
		t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(root, strings.ToLower(tc.f.String()), "assets"))
		i, err := loadImages(tc.f)
		if err != nil {
			t.Fatal(err)
		}
		b := newROM(tc.f)
		if err := runROM(t, b, i); err != nil {
			t.Fatal(err)
		}
		got := fmt.Sprintf("%x", b.digest.Sum(nil))
		if got != tc.sum || b.chunks != tc.chunks || b.bytes != tc.bytes {
			t.Fatal(tc.f, got, b.chunks, b.bytes)
		}
	}
}
