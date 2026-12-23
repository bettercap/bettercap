package rtw89

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/bettercap/bettercap/v2/network/usr"
)

const (
	rtw89TXBodySize    = 32
	rtw89TXInfoSize    = 32
	rtw89MaxTXFrame    = 4096
	rtw89QSELMgmt      = 0x12
	rtw89DMAB0Mgmt     = 8
	rtw89HWRateCCK1    = 0
	rtw89HWRateOFDM6   = 4
	rtw89MgmtHwSSNSel  = 1
	rtw89MgmtHwSeqMode = 1
)

func openTX(u *usr.USB) (writeFirmware, error) {
	in, out, err := endpoints(u)
	if err != nil {
		return nil, err
	}
	_ = in
	if u.Out == nil {
		return nil, errors.New("RTL8922AU requires WLAN bulk endpoints")
	}
	ep, err := u.Out(out[0])
	if err != nil {
		return nil, err
	}
	if ep == nil {
		return nil, errors.New("RTL8922AU management bulk OUT endpoint is unavailable")
	}
	return ep.WriteContext, nil
}

// buildTXFrame emits the RTL8922A (BE) v2 TX body followed by the v2 TX info
// record and the raw MPDU. Field placement follows rtw89/core.c's
// rtw89_core_fill_txdesc_v2 and rtw89_usb_ops_tx_write.
func buildTXFrame(mpdu []byte, channel int) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > rtw89MaxTXFrame {
		return nil, fmt.Errorf("RTL8922AU invalid frame length %d", len(mpdu))
	}
	buf := make([]byte, rtw89TXBodySize+rtw89TXInfoSize+len(mpdu))
	body := buf[:rtw89TXBodySize]
	info := buf[rtw89TXBodySize : rtw89TXBodySize+rtw89TXInfoSize]
	multicast := len(mpdu) >= 4 && mpdu[4]&1 != 0

	// Body DWORD 0: WDINFO_EN | CH_DMA. Management queue maps to TXCH_CH8 and
	// bulk OUT pipe index 0. The hardware sequence mode is encoded by the
	// management queue path.
	binary.LittleEndian.PutUint32(body[0:], 1<<22|uint32(rtw89DMAB0Mgmt)<<16)
	// Body DWORD 2: TXPKTSIZE | QSEL.
	binary.LittleEndian.PutUint32(body[8:], uint32(len(mpdu)&0x3fff)|uint32(rtw89QSELMgmt)<<17)
	// Body DWORD 7: USERATE_SEL | DATARATE.
	rate := uint32(rtw89HWRateCCK1)
	if channel > 14 {
		rate = rtw89HWRateOFDM6
	}
	binary.LittleEndian.PutUint32(body[28:], 1<<31|rate<<16)
	// Info DWORD 0: disable data rate fallback.
	binary.LittleEndian.PutUint32(info[0:], 1<<10)
	// Info DWORD 4: RTS enable for unicast with hardware RTS; multicast skips RTS.
	w4 := uint32(1 << 31)
	if !multicast {
		w4 |= 1 << 27
	}
	binary.LittleEndian.PutUint32(info[16:], w4)
	copy(buf[rtw89TXBodySize+rtw89TXInfoSize:], mpdu)
	return buf, nil
}

func (d *driver) InjectFrame(mpdu []byte) error {
	d.mu.Lock()
	var channel int
	if d.rx != nil {
		if ch := d.rx.channel.Load(); ch != nil {
			channel = int(ch.number)
		}
	}
	ctx, tx := d.ctx, d.tx
	d.mu.Unlock()
	if channel == 0 || tx == nil || ctx == nil {
		return errors.New("RTL8922AU transmitter is not open")
	}
	buf, err := buildTXFrame(mpdu, channel)
	if err != nil {
		return err
	}
	d.txMu.Lock()
	defer d.txMu.Unlock()
	n, err := tx(ctx, buf)
	if err == nil && n != len(buf) {
		err = io.ErrShortWrite
	}
	return err
}
