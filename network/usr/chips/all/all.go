// Package all pulls in every userland WiFi chip driver. Import it (blank) to
// register them; bettercap does so from modules/wifi.
package all

import (
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/ar7010"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/ar9271"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/mt76"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/mt7663u"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/mt792x"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/rt2500usb"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/rt73usb"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/rtl8187"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/rtl8812au"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/rtl8852"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/rtw88"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/rtw89"
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/run"
)
