//go:build usbwifi

package wifi

// Register the userland chip drivers when bettercap is built with
// -tags usbwifi. Without the tag, "wifi.interface usb0" reports that no
// userland backend is available and the kernel/libpcap path is untouched.
import (
	_ "github.com/bettercap/bettercap/v2/network/usr/chips/all"
)
