package rtw88

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"

	"github.com/bettercap/bettercap/v2/network/usr"
	"github.com/google/gousb"
)

const (
	rtwTXDescSize = 48
	rtwMaxTXFrame = 4096
	rtwQSELMgnt   = 18
	rtwRateIDB20M = 8
	rtwRateIDG    = 7
	rtwDescRate1M = 0
	rtwDescRate6M = 4
)

type bulkWrite interface {
	WriteContext(context.Context, []byte) (int, error)
}

// openTX selects the first bulk OUT endpoint in descriptor order. Linux rtw88
// maps the management queue to dma_map_mg, which is pipe 0 (HIGH) for the
// three-bulk-OUT layouts supported here.
func openTX(u *usr.USB) (bulkWrite, error) {
	if u == nil || u.Intf == nil || u.Out == nil {
		return nil, errors.New("rtw88 transmitter requires a claimed WLAN interface")
	}
	var addrs []int
	for addr, ep := range u.Intf.Setting.Endpoints {
		if addr&0x80 == 0 && ep.TransferType == gousb.TransferTypeBulk {
			addrs = append(addrs, int(addr&15))
		}
	}
	slices.Sort(addrs)
	if len(addrs) == 0 {
		return nil, errors.New("rtw88 bulk OUT endpoint is missing")
	}
	out, err := u.Out(addrs[0])
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, errors.New("rtw88 bulk OUT endpoint is unavailable")
	}
	return out, nil
}

// buildTXFrame fills struct rtw_tx_desc as rtw_tx_fill_tx_desc does for a
// management injection frame. checksumWords is 16 for 8822B/8821C and 24
// (the complete 48-byte descriptor) for 8822C.
func buildTXFrame(mpdu []byte, channel, checksumWords int) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > rtwMaxTXFrame {
		return nil, fmt.Errorf("rtw88 invalid frame length %d", len(mpdu))
	}
	buf := make([]byte, rtwTXDescSize+len(mpdu))
	d := buf[:rtwTXDescSize]
	w0 := uint32(len(mpdu)) | uint32(rtwTXDescSize)<<16 | 1<<26 | 1<<31
	if len(mpdu) >= 4 && mpdu[4]&1 != 0 {
		w0 |= 1 << 24
	}
	binary.LittleEndian.PutUint32(d[0:], w0)
	rateID := uint32(rtwRateIDB20M)
	rate := uint32(rtwDescRate1M)
	if channel > 14 {
		rateID = rtwRateIDG
		rate = rtwDescRate6M
	}
	// mac_id 0, management queue, rate id.
	binary.LittleEndian.PutUint32(d[4:], uint32(rtwQSELMgnt)<<8|rateID<<16)
	// use_rate + disable data rate fallback.
	binary.LittleEndian.PutUint32(d[12:], 1<<8|1<<10)
	binary.LittleEndian.PutUint32(d[16:], rate)
	// Hardware sequence number.
	binary.LittleEndian.PutUint32(d[32:], 1<<15)
	if checksumWords < 16 || checksumWords > 24 {
		return nil, fmt.Errorf("rtw88 invalid descriptor checksum width %d", checksumWords)
	}
	var sum uint16
	for i := 0; i < checksumWords; i++ {
		sum ^= binary.LittleEndian.Uint16(d[2*i:])
	}
	binary.LittleEndian.PutUint16(d[28:], sum)
	copy(buf[rtwTXDescSize:], mpdu)
	return buf, nil
}

func injectTX(ctx context.Context, mu *sync.Mutex, tx bulkWrite, mpdu []byte, channel, checksumWords int) error {
	if tx == nil || ctx == nil {
		return errors.New("rtw88 transmitter is not open")
	}
	buf, err := buildTXFrame(mpdu, channel, checksumWords)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	n, err := tx.WriteContext(ctx, buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	return err
}
