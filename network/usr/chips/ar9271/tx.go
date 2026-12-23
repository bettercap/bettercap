package ar9271

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// HTC/WMI service IDs and monitor interface commands from Linux ath9k_htc.
const (
	wmi_mgmt_svc       = 0x0104
	wmi_data_be_svc    = 0x0107
	wmi_node_create    = 0x10
	wmi_node_remove    = 0x11
	wmi_vap_remove     = 0x12
	wmi_vap_create     = 0x13
	ath_usb_tx_tag     = 0x697e
	htc_m_monitor      = 8
	ath9k_txkey_inval  = 0xff
	ath9k_max_tx_frame = 1536
	monitor_ep_default = 5
	data_be_ep_default = 6
)

type writePipe interface {
	WriteContext(context.Context, []byte) (int, error)
}

// monitorVIF and monitorSTA are the packed firmware command structures used
// to create the monitor interface and its station table entry.
func monitorVIF() []byte {
	b := make([]byte, 12)
	b[0] = 0 // index
	b[1] = htc_m_monitor
	// myaddr is filled by the caller.
	return b
}

func monitorSTA(mac []byte) []byte {
	b := make([]byte, 22)
	copy(b[0:6], mac)
	// bssid is zeroed
	b[12] = 0 // sta_index
	b[13] = 0 // vif_index
	b[14] = 1 // is_vif_sta
	// flags and htcap are zero
	be.PutUint16(b[18:], 0xffff) // maxampdu
	return b
}

func (c *control) monitorInterfaceMAC(ctx context.Context, mac []byte) error {
	vif := monitorVIF()
	if len(mac) >= 6 {
		copy(vif[2:8], mac[:6])
	}
	if _, err := c.command(ctx, wmi_vap_create, vif); err != nil {
		return fmt.Errorf("AR9271 create monitor VAP: %w", err)
	}
	if _, err := c.command(ctx, wmi_node_create, monitorSTA(mac)); err != nil {
		return fmt.Errorf("AR9271 create monitor station: %w", err)
	}
	return nil
}

func (c *control) removeMonitorInterface(ctx context.Context) error {
	if _, err := c.command(ctx, wmi_node_remove, []byte{0}); err != nil {
		return fmt.Errorf("AR9271 remove monitor station: %w", err)
	}
	vif := monitorVIF()
	if _, err := c.command(ctx, wmi_vap_remove, vif); err != nil {
		return fmt.Errorf("AR9271 remove monitor VAP: %w", err)
	}
	return nil
}

// buildTXFrame emits one management frame in the exact USB stream used by
// Linux hif_usb_send_mgmt: [len][tag][HTC header][tx_mgmt_hdr][802.11].
func buildTXFrame(mpdu []byte, endpoint byte) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > ath9k_max_tx_frame {
		return nil, fmt.Errorf("AR9271 invalid frame length %d", len(mpdu))
	}
	htcLen := 8 + 8 + len(mpdu)
	if endpoint == 0 {
		endpoint = monitor_ep_default
	}
	buf := make([]byte, 4+htcLen)
	binary.LittleEndian.PutUint16(buf[0:2], uint16(htcLen))
	binary.LittleEndian.PutUint16(buf[2:4], ath_usb_tx_tag)
	buf[4] = endpoint
	buf[5] = 0
	be.PutUint16(buf[6:8], uint16(8+len(mpdu)))
	// buf[8:12] is the zero HTC control word.
	// tx_mgmt_hdr at offset 12.
	buf[12] = 0 // node_idx (monitor station 0)
	buf[13] = 0 // vif_idx (monitor VAP 0)
	buf[14] = 0 // tidno
	buf[15] = 0 // flags
	buf[16] = 0 // ATH9K_KEY_TYPE_CLEAR
	buf[17] = ath9k_txkey_inval
	buf[18] = 0 // cookie
	buf[19] = 0 // pad
	copy(buf[20:], mpdu)
	return buf, nil
}

// buildDataFrame emits a normal data frame with tx_frame_hdr and BE endpoint.
func buildDataFrame(mpdu []byte, endpoint byte) ([]byte, error) {
	if len(mpdu) == 0 || len(mpdu) > ath9k_max_tx_frame {
		return nil, fmt.Errorf("AR9271 invalid frame length %d", len(mpdu))
	}
	htcLen := 8 + 12 + len(mpdu)
	if endpoint == 0 {
		endpoint = data_be_ep_default
	}
	buf := make([]byte, 4+htcLen)
	binary.LittleEndian.PutUint16(buf[0:2], uint16(htcLen))
	binary.LittleEndian.PutUint16(buf[2:4], ath_usb_tx_tag)
	buf[4] = endpoint
	be.PutUint16(buf[6:8], uint16(12+len(mpdu)))
	// tx_frame_hdr at offset 12: data_type, node_idx, vif_idx, tidno.
	buf[12] = 2 // ATH9K_HTC_NORMAL
	buf[13] = 0
	buf[14] = 0
	buf[15] = 0
	// flags be32 zero at 16:20
	buf[20] = 0 // key type clear
	buf[21] = 0xff
	buf[22] = 0 // cookie
	buf[23] = 0 // pad
	copy(buf[24:], mpdu)
	return buf, nil
}

func (a *Adapter) inject(ctx context.Context, mpdu []byte) error {
	if len(mpdu) == 0 || len(mpdu) > ath9k_max_tx_frame {
		return fmt.Errorf("AR9271 invalid frame length %d", len(mpdu))
	}
	a.mu.Lock()
	active, pipe := a.active, a.tx
	a.mu.Unlock()
	if !active || pipe == nil {
		return errors.New("AR9271 transmitter is not open")
	}
	var frame []byte
	var err error
	isData := len(mpdu) >= 2 && (mpdu[0]>>2)&3 == 2
	mgmtEP, beEP := a.c.txEndpoints()
	if isData {
		frame, err = buildDataFrame(mpdu, beEP)
	} else {
		frame, err = buildTXFrame(mpdu, mgmtEP)
	}
	if err != nil {
		return err
	}
	n, err := pipe.WriteContext(ctx, frame)
	if err == nil && n != len(frame) {
		err = io.ErrShortWrite
	}
	return err
}
