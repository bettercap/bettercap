package rtw88

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/bettercap/bettercap/v2/network/usr"
)

type rtw88TxSink struct {
	writes [][]byte
	err    error
	short  bool
}

func (s *rtw88TxSink) WriteContext(_ context.Context, b []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	s.writes = append(s.writes, bytes.Clone(b))
	if s.short {
		return len(b) - 1, nil
	}
	return len(b), nil
}

func TestRTW88TXDescriptor(t *testing.T) {
	mgmt := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0, 0}
	unicast := []byte{0x08, 0x01, 0, 0, 2, 1, 2, 3, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	for _, tc := range []struct {
		frame    []byte
		ch       int
		mcast    bool
		rateID   uint32
		rate     uint32
		checksum int
	}{
		{mgmt, 1, true, rtwRateIDB20M, rtwDescRate1M, 16},
		{unicast, 6, false, rtwRateIDB20M, rtwDescRate1M, 16},
		{mgmt, 36, true, rtwRateIDG, rtwDescRate6M, 16},
		{unicast, 149, false, rtwRateIDG, rtwDescRate6M, 24},
	} {
		buf, err := buildTXFrame(tc.frame, tc.ch, tc.checksum)
		if err != nil {
			t.Fatal(err)
		}
		if len(buf) != rtwTXDescSize+len(tc.frame) || !bytes.Equal(buf[rtwTXDescSize:], tc.frame) {
			t.Fatalf("layout %d", len(buf))
		}
		d := buf[:rtwTXDescSize]
		w0 := binary.LittleEndian.Uint32(d)
		if w0&0xffff != uint32(len(tc.frame)) || (w0>>16)&0xff != rtwTXDescSize || w0&(1<<26) == 0 || w0&(1<<31) == 0 || (w0&(1<<24) != 0) != tc.mcast {
			t.Fatalf("chan %d w0=%#08x", tc.ch, w0)
		}
		w1 := binary.LittleEndian.Uint32(d[4:])
		if (w1>>8)&0x1f != rtwQSELMgnt || (w1>>16)&0x1f != tc.rateID {
			t.Fatalf("w1=%#08x", w1)
		}
		if w3 := binary.LittleEndian.Uint32(d[12:]); w3&(1<<8) == 0 || w3&(1<<10) == 0 {
			t.Fatalf("w3=%#08x", w3)
		}
		if binary.LittleEndian.Uint32(d[16:])&0x7f != tc.rate {
			t.Fatalf("rate %#x", binary.LittleEndian.Uint32(d[16:]))
		}
		if binary.LittleEndian.Uint32(d[32:])&(1<<15) == 0 {
			t.Fatal("missing hardware sequence")
		}
		stored := binary.LittleEndian.Uint16(d[28:])
		binary.LittleEndian.PutUint16(d[28:], 0)
		var sum uint16
		for i := 0; i < tc.checksum; i++ {
			sum ^= binary.LittleEndian.Uint16(d[2*i:])
		}
		if stored != sum {
			t.Fatalf("checksum %#x want %#x", stored, sum)
		}
		if _, err := buildTXFrame(nil, 1, tc.checksum); err == nil {
			t.Fatal("accepted empty TX frame")
		}
		if _, err := buildTXFrame(make([]byte, rtwMaxTXFrame+1), 1, tc.checksum); err == nil {
			t.Fatal("accepted oversized TX frame")
		}
	}
	if _, err := buildTXFrame(mgmt, 1, 15); err == nil {
		t.Fatal("accepted invalid checksum width")
	}
}

func TestRTW88TXInjection(t *testing.T) {
	f := newMonitorFixture(t)
	sink := &rtw88TxSink{}
	f.driver.sender = func(*usr.USB) (bulkWrite, error) { return sink, nil }
	f.open()
	t.Cleanup(func() { _ = f.driver.Close() })
	f.waitRead()
	if f.regs[reg_cr]&macTX == 0 || f.regs[reg_cr]&macRX == 0 {
		t.Fatalf("MAC gates %#x", f.regs[reg_cr])
	}
	frame := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0, 0}
	if err := f.driver.InjectFrame(frame); err != nil {
		t.Fatal(err)
	}
	if len(sink.writes) != 1 || len(sink.writes[0]) != rtwTXDescSize+len(frame) {
		t.Fatalf("writes %d", len(sink.writes))
	}
	if err := f.driver.InjectFrame(nil); err == nil {
		t.Fatal("accepted empty TX frame")
	}
	sink.err = errors.New("failed")
	if err := f.driver.InjectFrame(frame); err == nil {
		t.Fatal("lost TX error")
	}
	sink.err = nil
	sink.short = true
	if err := f.driver.InjectFrame(frame); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
	sink.short = false
	if err := f.driver.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.driver.InjectFrame(frame); err == nil {
		t.Fatal("transmit after close")
	}
}

func TestRTW88TXInjection8821C(t *testing.T) {
	f := monitor8821C(t, false)
	sink := &rtw88TxSink{}
	f.driver.sender = func(*usr.USB) (bulkWrite, error) { return sink, nil }
	f.open()
	t.Cleanup(func() { _ = f.driver.Close() })
	if f.regs[reg_cr]&macTX == 0 {
		t.Fatal("missing TX gate")
	}
	frame := []byte{0x80, 0, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 6, 0, 0}
	if err := f.driver.InjectFrame(frame); err != nil {
		t.Fatal(err)
	}
	if len(sink.writes) != 1 || len(sink.writes[0]) != rtwTXDescSize+len(frame) {
		t.Fatal("missing 8821C TX write")
	}
	// 8822C uses the expanded 24-word descriptor checksum.
	dev, _ := usr.Lookup(ids8822CU[0][0], ids8822CU[0][1])
	if got := dev.New().(*driver8822C).checksumWords; got != 24 {
		t.Fatalf("8822C checksum words %d", got)
	}
}
