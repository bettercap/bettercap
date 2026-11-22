package mt76

import (
	"context"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/network/usr"
)

// Both USB device tables contain 148f:760a. Their register-read request is
// identical, so identify the silicon before picking endpoints or uploading firmware.
type monitorDriver interface {
	usr.Driver
	usr.Disconnecter
}

type shared760a struct{ monitorDriver }

func init() {
	usr.Register(usr.Device{
		VID: 0x148f, PID: 0x760a,
		Info: usr.Info{Name: "MediaTek MT7601U / MT7610U", Bands: []int{2, 5}, NeedsFirmware: true,
			FirmwareName:       "mt7601u.bin or mt7610e.bin / mt7610u.bin (by silicon)",
			ConflictingModules: []string{"mt7601u", "mt76x0u"}, ActiveMonitor: usr.ActiveMonitorNone, ReceiveOnly: true},
		New: func() usr.Driver { return &shared760a{monitorDriver: &Driver{receiveOnly: true, chanGroup: -1}} },
	})
}

func identify760a(ctx context.Context, u *usr.USB) (monitorDriver, error) {
	b := &mt76x02USB{USB: u}
	id, err := b.poll(ctx, MTW_ASIC_VER, func(v uint32) bool { return v != 0 && v != 0xffffffff }, time.Second)
	if err != nil {
		return nil, err
	}
	chip := uint16(id >> 16)
	switch {
	case chip == 0x7601:
		return &Driver{receiveOnly: true, chanGroup: -1}, nil
	case isMT76x0(chip):
		return &mt7610{receiveOnly: true, combo7630: chip == 0x7630}, nil
	default:
		return nil, fmt.Errorf("148f:760a reported unsupported ASIC %#04x", chip)
	}
}

func (d *shared760a) Prepare(ctx context.Context, u *usr.USB, progress usr.ProgressFunc) error {
	chip, err := identify760a(ctx, u)
	if err != nil {
		return err
	}
	d.monitorDriver = chip
	return chip.Prepare(ctx, u, progress)
}
