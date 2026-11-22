package rtl8812au

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"testing"
)

func Test8814Firmware(t *testing.T) {
	fw, err := parseFirmware8814(nic8814)
	if err != nil || fw.version != 33 || fw.subversion != 6 || len(fw.dmem) != 5792 || len(fw.imem) != 62464 {
		t.Fatalf("firmware header: %v", err)
	}
	for _, failure := range []string{"", "checksum", "bulk", "cancel", "timeout"} {
		t.Run("boot"+failure, func(t *testing.T) {
			f := new8812()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var page []byte
			var copied [2]int
			var pages, shutdown int
			var started bool
			hash := sha256.New()
			read32 := func(reg uint16) uint32 { return binary.LittleEndian.Uint32(f.reg[reg:]) }
			f.usb.ControlOut = func(req byte, reg, idx uint16, p []byte) error {
				if req != 5 || idx != 0 {
					t.Fatal("wrong USB request")
				}
				copy(f.reg[reg:], p)
				switch reg {
				case 5:
					f.reg[5] &^= 3 // power state machine accepted on/off request
					if p[0]&8 != 0 {
						shutdown++
					}
				case 0x100:
					if p[0]&0xc0 != 0 {
						t.Fatal("MAC receive or transmit enabled during firmware staging")
					}
				case 0x208:
					f.reg[0x208] &^= 1
				case 0x205:
					f.reg[reg] &^= 0x80 // W1C
				case 0x1208:
					ctrl := read32(reg)
					dest := read32(0x1204)
					region, base, mem := 0, uint32(0x200000), fw.dmem
					if dest < base {
						region, base, mem = 1, 0, fw.imem
					}
					offset := copied[region]
					n := int(ctrl & 0x1ffff)
					if len(page) < 40 || int(dest-base) != offset || n != len(page)-40 || offset+n > len(mem) || !bytes.Equal(page[40:], mem[offset:offset+n]) {
						t.Fatal("incorrect DMA target or payload")
					}
					if read32(0x1200) != 0x187bfb28 || ctrl&(1<<31|1<<29) != 1<<31|1<<29 || (ctrl&(1<<24) != 0) != (offset != 0) {
						t.Fatalf("invalid DMA flags %#x or source %#x", ctrl, read32(0x1200))
					}
					hash.Write(binary.LittleEndian.AppendUint32(nil, dest))
					hash.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(page))))
					hash.Write(page)
					page = nil
					copied[region] += n
					f.reg[reg+3] &^= 0x80
					if failure == "checksum" && copied[region] == len(mem) {
						f.reg[reg+3] |= 8
					}
				case 3:
					if p[0]&4 != 0 {
						if read32(0x80)&0x4078 != 0x4078 || copied != [2]int{5792, 62464} {
							t.Fatal("started MCU before both checksums passed")
						}
						started = true
						f.reg[0x81] |= 0x80
					}
				}
				return nil
			}
			r := registerIO{ctx: ctx, usb: &f.usb, chip: rtl8814}
			err := r.checkFirmware8814(fw, func(ctx context.Context, data []byte) error {
				if page != nil || f.reg[0x100]&0xc0 != 0 || f.reg[0x101]&1 == 0 || f.reg[0x550]&8 != 0 || f.reg[0x422]&0x40 != 0 || f.reg[0x80]&1 == 0 {
					t.Fatal("invalid internal firmware staging state")
				}
				pages++
				if failure == "bulk" {
					return io.ErrShortWrite
				}
				if failure == "cancel" {
					cancel()
					return ctx.Err()
				}
				page = bytes.Clone(data)
				if failure != "timeout" {
					f.reg[0x205] |= 0x80
				}
				return nil
			}, nil)
			if (err != nil) != (failure != "") || shutdown != 1 || started != (failure == "") || f.reg[3]&4 != 0 || f.reg[0x100]&0xc0 != 0 {
				t.Fatalf("boot failure %q: %v, powered down %d, MCU started %v", failure, err, shutdown, started)
			}
			if failure == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			// Independent digest over all destinations, lengths and page bytes from wifit3.
			if failure == "" && (pages != 46 || fmt.Sprintf("%x", hash.Sum(nil)) != "b9b1ce50e9956378f7527f64fbbfdb569148875541e9eac3c34757bceea78d27") {
				t.Fatalf("%d pages, digest %x", pages, hash.Sum(nil))
			}
		})
	}
}

func Test8814FirmwareHeaderBounds(t *testing.T) {
	for _, offset := range []int{0, 36, 48} {
		p := bytes.Clone(nic8814)
		binary.LittleEndian.PutUint32(p[offset:], 0xffffffff)
		if _, err := parseFirmware8814(p); err == nil {
			t.Fatalf("accepted malformed field at %d", offset)
		}
	}
	if _, err := parseFirmware8814(nic8814[:63]); err == nil {
		t.Fatal("accepted truncated header")
	}
}
