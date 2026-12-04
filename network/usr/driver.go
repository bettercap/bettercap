// Package usr implements the userland (USB) radio backend: instead of asking
// the operating system to put an interface in monitor mode, it drives the
// wireless chip directly over USB bulk and control transfers.
//
// The layering is deliberately thin, because all the 802.11 knowledge lives
// elsewhere (packets/, network.WiFi, modules/wifi):
//
//	network.Radio  <-- this package (device + radiotap + network.Handle)
//	     |
//	  Driver       <-- one per chip family (network/usr/chips/*)
//	     |
//	   gousb       <-- libusb, already a bettercap dependency
//
// A driver only has to bring the chip up, tune it, hand up MPDUs without FCS
// and accept MPDUs for transmission. Everything above sees a normal radio.
package usr

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/google/gousb"
)

// ProgressFunc reports bring-up progress (0..1) and a human readable step,
// which is useful because some of these chips need seconds of firmware load +
// calibration and the user needs to know it is not hung.
type ProgressFunc func(fraction float64, message string)

// Frame is one received 802.11 frame as the driver decodes it from the chip's
// DMA ring. MPDU never includes the FCS: the radiotap synthesizer takes care of
// telling gopacket that the checksum has to be recomputed. The driver transfers
// ownership of MPDU to the receiver and must not reuse its backing storage.
type Frame struct {
	MPDU          []byte
	Timestamp     time.Time // host capture time, assigned by the packet handle
	Freq          int       // MHz
	RSSI          int8
	Noise         int8
	Rate          uint8 // in 500 Kbit/s units, radiotap encoding
	ShortPreamble bool
	L2Pad         bool // 802.11 header padded to a 32-bit boundary
	BadFCS        bool
}

// Capabilities mirrors network.FakeMacSupport without importing it, so chip
// drivers do not need to know about the rest of bettercap.
type ActiveMonitor int

const (
	ActiveMonitorUnimplemented ActiveMonitor = iota
	ActiveMonitorNone
	ActiveMonitorFixedMAC
	ActiveMonitorSpoofable
)

// Info is what a driver declares about the device it handles. It is static
// data (plus what Prepare() learns from the ROM) that the app needs in order
// to behave correctly around the hardware.
type Info struct {
	// Name is a human readable chip family name, e.g. "Ralink RT3070".
	Name string
	// Bands lists the bands this chip can tune, in MHz (2 for 2.4GHz).
	Bands []int
	// ConflictingModules are Linux kernel modules that must not own the
	// device. Used to produce an actionable error instead of a mystery.
	ConflictingModules []string
	// NeedsFirmware reports that Prepare/Open requires a firmware image.
	NeedsFirmware bool
	// FirmwareName is the expected file name, for diagnostics.
	FirmwareName string
	// FakeCDROM reports that some devices of this family enumerate as a
	// mass storage "driver CD" first and need a SCSI eject.
	FakeCDROM bool
	// Reenumerates reports that bring-up can make the USB device disappear
	// and come back at a different address.
	Reenumerates bool
	// ActiveMonitor reports hardware ACK support for forged source MACs.
	ActiveMonitor ActiveMonitor
	// ProbeRequestsOnly limits transmission to a factory-address diagnostic probe.
	ProbeRequestsOnly bool
	// ReceiveOnly marks a driver with no transmit path.
	ReceiveOnly bool
}

// USB is the slice of the USB device a driver is allowed to touch. It exists
// so chip packages never import gousb directly and can be tested with a fake.
type USB struct {
	Dev  *gousb.Device
	Intf *gousb.Interface

	// device-level control requests (used by these Ralink/Realtek parts for
	// register windows, EEPROM and firmware)
	ControlOut func(request uint8, val, idx uint16, data []byte) error
	ClassOut   func(request uint8, val, idx uint16, data []byte) error
	ControlIn  func(request uint8, val, idx uint16, data []byte) error

	// bulk endpoints, lazily opened by the driver
	In  func(num int) (*gousb.InEndpoint, error)
	Out func(num int) (*gousb.OutEndpoint, error)
}

// NewUSB builds the accessor for an opened device. A nil interface gives
// board identification tools access to device control transfers only.
func NewUSB(dev *gousb.Device, intf *gousb.Interface) *USB {
	controlOut := func(kind uint8) func(uint8, uint16, uint16, []byte) error {
		return func(request uint8, val, idx uint16, data []byte) error {
			n, err := dev.Control(kind, request, val, idx, data)
			if err != nil {
				return fmt.Errorf("control out 0x%02x: %w", request, err)
			}
			if n != len(data) {
				return fmt.Errorf("control out 0x%02x: transferred %d of %d bytes", request, n, len(data))
			}
			return nil
		}
	}
	u := &USB{
		Dev: dev, Intf: intf,
		ControlOut: controlOut(0x40),
		ClassOut:   controlOut(0x20),
		ControlIn: func(request uint8, val, idx uint16, data []byte) error {
			if n, err := dev.Control(0xc0, request, val, idx, data); err != nil {
				return fmt.Errorf("control in 0x%02x: %w", request, err)
			} else if n != len(data) {
				return fmt.Errorf("control in 0x%02x: transferred %d of %d bytes", request, n, len(data))
			}
			return nil
		},
	}
	if intf != nil {
		u.In, u.Out = intf.InEndpoint, intf.OutEndpoint
	}
	return u
}

// Driver is the contract every chip family implements. Keep it small: the
// moment a driver needs something more, add an optional interface instead of
// growing this one.
type Driver interface {
	// Prepare claims the device, identifies the chip and reads the ROM
	// (MAC address, RF revision, per channel TX power). It must leave the
	// chip usable by Open().
	Prepare(ctx context.Context, usb *USB, progress ProgressFunc) error
	// Open loads firmware if needed, runs the init path, enters monitor
	// mode and starts the RX path.
	Open(ctx context.Context) error
	// MAC is the hardware address read from the ROM by Prepare.
	MAC() net.HardwareAddr
	// Channels returns the tunable 802.11 channel numbers.
	Channels() []int
	// SetChannel tunes the chip. scan=true means a transient hop, which
	// lets drivers take a lighter path.
	SetChannel(channel int, scan bool) error
	// InjectFrame transmits one MPDU (no FCS, no radiotap). The chip's own
	// hardware retry is the only retransmission.
	InjectFrame(mpdu []byte) error
	// Frames is the RX stream. It is closed when the device goes away.
	Frames() <-chan Frame
	// Close stops RX/TX and releases the device.
	Close() error
}

// Disconnecter is implemented by drivers that can report a fatal RX error
// (device unplugged) separately from the frames channel closing.
type Disconnecter interface {
	Disconnected() <-chan struct{}
}

// Statser is implemented by drivers that expose hardware counters.
type Statser interface {
	TXCount() (uint64, error)
}

// TxPowerInfo describes the configured transmitter power mode. DBM is nil in
// auto mode, when the driver uses its factory-calibrated per-rate tables.
type TxPowerInfo struct {
	Mode     string `json:"mode"`
	DBM      *int   `json:"tx_power_dbm"`
	AutoOnly bool   `json:"auto_only,omitempty"` // hardware has no absolute power control
}

// TxPowerController is implemented by drivers with runtime TX power control.
// SetTxPower and SetTxPowerAuto must also work after Prepare but before Open;
// in that case the configuration is applied during Open.
type TxPowerController interface {
	TxPower() (TxPowerInfo, error)
	SetTxPower(dbm int) error
	SetTxPowerAuto() error
}

// AckInjector is implemented by radios able to tell whether a frame was ACKed
// by the receiver, which is what makes deauth/CSA actually reliable.
type AckInjector interface {
	InjectAndWaitAck(mpdu []byte, timeoutMS int) error
}

// Device registers a VID:PID pair to a driver factory.
type Device struct {
	VID, PID uint16
	// InterfaceClass selects the WLAN function on composite devices. Zero uses interface 0.
	InterfaceClass gousb.Class
	// MatchInterface further restricts the WLAN function on composite adapters.
	MatchInterface func(gousb.InterfaceSetting) bool
	// MatchConfig distinguishes chipsets sold with the same VID and PID.
	MatchConfig func(gousb.ConfigDesc) bool
	Info        Info
	New         func() Driver
}

var registry []Device

// Register adds a device profile. Chip packages call this from init().
func Register(d Device) {
	registry = append(registry, d)
}

// Devices returns the registered device profiles.
func Devices() []Device {
	return registry
}

// Lookup finds a registered device for a VID:PID.
func Lookup(vid, pid uint16) (Device, bool) {
	for _, d := range registry {
		if d.VID == vid && d.PID == pid {
			return d, true
		}
	}
	return Device{}, false
}

// Named is an optional interface a Driver can implement to report the exact
// retail model once the ROM has been parsed.
type Named interface {
	ProductName() string
}

var ErrNotSupported = errors.New("no userland driver supports this USB device")
