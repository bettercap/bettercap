package usr

import (
	"fmt"

	"github.com/google/gousb"
)

// ClaimWLANInterface claims the wireless function selected by the USB profile.
func (d Device) ClaimWLANInterface(cfg *gousb.Config) (*gousb.Interface, error) {
	number, alternate, err := d.wlanInterface(cfg.Desc)
	if err != nil {
		return nil, err
	}
	return cfg.Interface(number, alternate)
}

func (d Device) wlanInterface(desc gousb.ConfigDesc) (int, int, error) {
	if d.InterfaceClass == 0 && d.MatchInterface == nil {
		return 0, 0, nil
	}
	for _, intf := range desc.Interfaces {
		for _, alt := range intf.AltSettings {
			if (d.InterfaceClass != 0 && alt.Class != d.InterfaceClass) || (d.MatchInterface != nil && !d.MatchInterface(alt)) {
				continue
			}
			for addr, ep := range alt.Endpoints {
				if addr&0x80 != 0 && ep.TransferType == gousb.TransferTypeBulk {
					return intf.Number, alt.Alternate, nil
				}
			}
		}
	}
	return 0, 0, fmt.Errorf("%04x:%04x has no class %#02x WLAN interface with bulk IN", d.VID, d.PID, byte(d.InterfaceClass))
}
