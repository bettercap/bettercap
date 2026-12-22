package rtl8812au

import "github.com/google/gousb"

type usbID struct{ vid, pid uint16 }
type chip uint8

const (
	rtl8812 chip = iota
	rtl8821
	rtl8188
	rtl8192cu
	rtl8188ftv
	rtl8192eu
	rtl8192fu
	rtl8814
)

type chipConfig struct {
	bands                  []int
	name, firmwareName     string
	image                  []byte
	signature              uint16 // high 12 bits of the firmware header
	pageBoundary, mcuReset byte
	ids                    []usbID
	interfaceClass         gousb.Class
	modules                []string
	mac, bb, agc           []tableRow
	radios                 [][]tableRow
	crystalShift           uint
	lnaMode, lnaOff, lnaOn uint32
}

var chips = [...]chipConfig{
	rtl8814: {bands: []int{2, 5}, name: "RTL8814AU", firmwareName: "rtl8814au_fw.bin", ids: ids8814AU[:], modules: []string{"rtw88_8814au", "8814au", "88XXau"}},
	rtl8812: {
		bands: []int{2, 5}, name: "RTL8812AU", firmwareName: firmwareName, image: nicImage, signature: 0x950,
		pageBoundary: 0xf7, mcuReset: 8, ids: usbIDs[:], modules: []string{"rtw88_8812au", "8812au", "88XXau", "rtl8812au"},
		mac: macTable, bb: bbTable, agc: agcTable, radios: [][]tableRow{rfTableA, rfTableB}, crystalShift: R12A_MAC_PHY_CRYSTALCAP_S,
		lnaMode: 0x3f7ff, lnaOff: 0xc22bf, lnaOn: 0xc26bf,
	},
	rtl8821: {
		bands: []int{2, 5}, name: "RTL8821AU", firmwareName: "rtl8821au_fw.bin", image: nicImage8821, signature: 0x210,
		pageBoundary: 0xf8, mcuReset: 1, ids: usbIDs8821[:], interfaceClass: gousb.ClassVendorSpec,
		modules: []string{"rtw88_8821au", "8821au", "8812au", "88XXau"},
		mac:     macTable8821, bb: bbTable8821, agc: agcTable8821, radios: [][]tableRow{rfTableA8821}, crystalShift: R21A_MAC_PHY_CRYSTALCAP_S,
		lnaMode: 0x2f, lnaOff: 0xfb09b, lnaOn: 0xfb0bb,
	},
	rtl8188: {
		bands: []int{2}, name: "RTL8188EUS", firmwareName: "rtl8188eufw.bin", image: nicImage8188, signature: 0x88e,
		pageBoundary: 0xa8, mcuReset: 8, ids: usbIDs8188[:],
		modules: []string{"rtl8xxxu", "r8188eu", "8188eu"},
	},
	rtl8188ftv: {
		bands: []int{2}, name: "RTL8188FTV", firmwareName: "rtl8188fufw.bin", image: nicImage88F, signature: 0x88f,
		pageBoundary: 0xf8, mcuReset: 1, ids: usbIDs88F[:], modules: []string{"rtl8xxxu", "rtl8188fu"},
	},
	rtl8192fu: {
		bands: []int{2}, name: "RTL8192FU", firmwareName: "rtl8192fufw.bin", image: nicImage92F, signature: 0x92f,
		pageBoundary: 0xf8, mcuReset: 1, ids: usbIDs92F[:], modules: []string{"rtl8xxxu", "rtl8192fu"},
	},
	rtl8192eu: {
		bands: []int{2}, name: "RTL8192EU/RTL8191EU", firmwareName: "rtl8192eu_nic.bin", image: nicImage92E, signature: 0x92e,
		pageBoundary: 0xf4, mcuReset: 1, ids: usbIDs92E[:], modules: []string{"rtl8xxxu", "8192eu"},
	},
	rtl8192cu: {
		bands: []int{2}, name: "RTL8192CU/RTL8188CU", firmwareName: "rtl8192cufw_TMSC.bin, rtl8192cufw_A.bin or rtl8192cufw_B.bin", signature: 0x88c,
		pageBoundary: 0xf9, ids: usbIDs92C[:], modules: []string{"rtl8192cu", "rtl8xxxu"},
	},
}

func (c chip) is92EF() bool { return c == rtl8192eu || c == rtl8192fu }

func (c chip) String() string { return chips[c].name }
