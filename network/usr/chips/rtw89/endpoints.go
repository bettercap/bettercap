package rtw89

import (
	"fmt"

	"github.com/bettercap/bettercap/v2/network/usr"
)

func endpoints(u *usr.USB) (in, out []int, err error) {
	in, out, err = u.BulkEndpoints()
	if err == nil && (len(in) == 0 || len(out) < 3) {
		err = fmt.Errorf("RTL8922AU WLAN interface has %d bulk IN and %d bulk OUT endpoints", len(in), len(out))
	}
	return
}
