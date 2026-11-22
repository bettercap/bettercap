package run

import (
	"errors"
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func (d *Driver) txPowerSupport() error {
	if d.usb == nil {
		return errors.New("run: radio not prepared")
	}
	if d.receiveOnly || d.monitorMAC != 0 || d.macVer == 0x3572 {
		return fmt.Errorf("run: TX power control: %w", errors.ErrUnsupported)
	}
	return nil
}

// The ROM supplies per-channel and per-rate settings. It does not give this
// driver an absolute dBm reference for the board, antenna or selected rate.
func (d *Driver) TxPower() (usr.TxPowerInfo, error) {
	if err := d.txPowerSupport(); err != nil {
		return usr.TxPowerInfo{}, err
	}
	return usr.TxPowerInfo{Mode: "auto", AutoOnly: true}, nil
}

func (d *Driver) SetTxPower(dbm int) error {
	if err := d.txPowerSupport(); err != nil {
		return err
	}
	return fmt.Errorf("run: cannot establish an absolute %d dBm target from factory calibration: %w", dbm, errors.ErrUnsupported)
}

func (d *Driver) SetTxPowerAuto() error {
	// initChip already installs the factory settings, including vendor BBP
	// attenuation. There is no manual override to undo.
	return d.txPowerSupport()
}

var _ usr.TxPowerController = (*Driver)(nil)
