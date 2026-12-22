//go:build !freebsd && !openbsd && !netbsd
// +build !freebsd,!openbsd,!netbsd

package ble

import (
	"encoding/hex"
	"fmt"
	"time"

	"github.com/bettercap/bettercap/v2/modules/utils"
	"github.com/bettercap/bettercap/v2/network"
	"github.com/bettercap/bettercap/v2/session"
	"tinygo.org/x/bluetooth"
)

var (
	// bleRestartDelay is how long to wait before starting again a discovery
	// that the Bluetooth stack terminated.
	bleRestartDelay = time.Second
	// bleStopScanTimeout is how long to wait for a discovery to stop.
	bleStopScanTimeout = 3 * time.Second
	// bleScanRetryInterval is how often the adapter is asked to stop a
	// discovery while it is still being started.
	bleScanRetryInterval = 50 * time.Millisecond
	// bleConnectGrace is how much longer than ble.timeout the stack is given
	// to report the outcome of a connection attempt, so that the timeout of
	// the module always fires first.
	bleConnectGrace = 2 * time.Second
)

type BLERecon struct {
	session.SessionModule

	deviceId int
	adapter  *bluetooth.Adapter
	scanner  bleScanner
	client   bleClient
	powerOn  func(id int) error
	// refresh redraws the prompt, a no-op in the tests
	refresh func()

	// enumeration in progress, if any
	enum bleEnumState

	connTimeout int
	devTTL      int
	quit        chan struct{}
	done        chan struct{}
	selector    *utils.ViewSelector
}

func NewBLERecon(s *session.Session) *BLERecon {
	mod := &BLERecon{
		SessionModule: session.NewSessionModule("ble.recon", s),
		deviceId:      -1,
		connTimeout:   15,
		devTTL:        30,
		powerOn:       blePowerOn,
		refresh:       s.Refresh,
	}

	mod.InitState("scanning")

	mod.selector = utils.ViewSelectorFor(&mod.SessionModule,
		"ble.show",
		[]string{"rssi", "mac", "seen"}, "rssi desc")

	mod.AddHandler(session.NewModuleHandler("ble.recon on", "",
		"Start Bluetooth Low Energy devices discovery.",
		func(args []string) error {
			return mod.Start()
		}))

	mod.AddHandler(session.NewModuleHandler("ble.recon off", "",
		"Stop Bluetooth Low Energy devices discovery.",
		func(args []string) error {
			return mod.Stop()
		}))

	mod.AddHandler(session.NewModuleHandler("ble.clear", "",
		"Clear all devices collected by the BLE discovery module.",
		func(args []string) error {
			mod.Session.BLE.Clear()
			return nil
		}))

	mod.AddHandler(session.NewModuleHandler("ble.show", "",
		"Show discovered Bluetooth Low Energy devices.",
		func(args []string) error {
			return mod.Show()
		}))

	enum := session.NewModuleHandler("ble.enum MAC", "ble.enum "+network.BLEMacValidator,
		"Enumerate services and characteristics for the given BLE device.",
		func(args []string) error {
			return mod.startEnumeration(network.NormalizeBLEAddress(args[0]), nil)
		})

	enum.Complete("ble.enum", s.BLECompleter)

	mod.AddHandler(enum)

	write := session.NewModuleHandler("ble.write MAC UUID HEX_DATA", "ble.write "+network.BLEMacValidator+" "+network.BLEUUIDValidator+" ([a-fA-F0-9]+)",
		"Write the HEX_DATA buffer to the BLE device with the specified MAC address, to the characteristics with the given UUID.",
		func(args []string) error {
			data, err := hex.DecodeString(args[2])
			if err != nil {
				return fmt.Errorf("error parsing %s: %s", args[2], err)
			}

			return mod.startEnumeration(network.NormalizeBLEAddress(args[0]), &bleWrite{
				uuid: network.NormalizeBLEUUID(args[1]),
				data: data,
			})
		})

	write.Complete("ble.write", s.BLECompleter)

	mod.AddHandler(write)

	mod.AddParam(session.NewIntParameter("ble.device",
		fmt.Sprintf("%d", mod.deviceId),
		"Index of the HCI device to use, -1 to select the default one (ignored on macOS)."))

	mod.AddParam(session.NewIntParameter("ble.timeout",
		fmt.Sprintf("%d", mod.connTimeout),
		"Connection timeout in seconds."))

	mod.AddParam(session.NewIntParameter("ble.ttl",
		fmt.Sprintf("%d", mod.devTTL),
		"Seconds of inactivity for a device to be pruned."))

	return mod
}

func (mod *BLERecon) Name() string {
	return "ble.recon"
}

func (mod *BLERecon) Description() string {
	return "Bluetooth Low Energy devices discovery."
}

func (mod *BLERecon) Author() string {
	return "Simone Margaritelli <evilsocket@gmail.com>"
}

func (mod *BLERecon) Configure() (err error) {
	if mod.Running() {
		return session.ErrAlreadyStarted(mod.Name())
	} else if mod.adapter == nil {
		if err, mod.deviceId = mod.IntParam("ble.device"); err != nil {
			return err
		}

		if mod.adapter, err = bleAdapter(mod.deviceId); err != nil {
			return err
		}

		mod.Debug("enabling adapter ...")
		if err = mod.adapter.Enable(); err != nil {
			mod.adapter = nil
			return err
		}

		mod.scanner = mod.adapter
		mod.client = &tinygoClient{adapter: mod.adapter}
	}

	if err, mod.connTimeout = mod.IntParam("ble.timeout"); err != nil {
		return err
	} else if err, mod.devTTL = mod.IntParam("ble.ttl"); err != nil {
		return err
	}

	return nil
}

const blePrompt = "{blb}{fw}BLE {fb}{reset} {bold}» {reset}"

func (mod *BLERecon) Start() error {
	if err := mod.Configure(); err != nil {
		return err
	}

	mod.quit = make(chan struct{})
	mod.done = make(chan struct{})

	mod.SetPrompt(blePrompt)

	return mod.SetRunning(true, func() {
		// the pruner only runs while the module does
		prunerDone := make(chan struct{})
		go func() {
			defer close(prunerDone)
			mod.pruner()
		}()

		defer close(mod.done)

		if err := mod.powerOn(mod.deviceId); err != nil {
			mod.Warning("error while powering on the adapter: %v", err)
		}

		mod.scan()
		<-prunerDone
	})
}

func (mod *BLERecon) Stop() error {
	mod.SetPrompt(session.DefaultPrompt)

	return mod.SetRunning(false, func() {
		if mod.adapter == nil {
			return
		}

		mod.Debug("stopping scan ...")
		close(mod.quit)
		<-mod.done

		mod.Debug("module stopped, cleaning state")
		mod.endEnumeration()
		mod.ResetState()
	})
}

// scan discovers devices until the module is stopped. A discovery that the
// Bluetooth stack terminated on its own is started again.
func (mod *BLERecon) scan() {
	for mod.scanOnce() {
		mod.Warning("the discovery has been terminated, starting it again in %s ...", bleRestartDelay)

		select {
		case <-mod.quit:
			return
		case <-time.After(bleRestartDelay):
		}

		if err := mod.powerOn(mod.deviceId); err != nil {
			mod.Warning("error while powering on the adapter: %v", err)
		}
	}
}

// scanOnce runs a discovery until it is stopped, returning true if the
// Bluetooth stack terminated it while the module was still running.
func (mod *BLERecon) scanOnce() (terminated bool) {
	scanDone := make(chan error, 1)
	go func() {
		scanDone <- mod.scanner.Scan(mod.onDevice)
	}()

	select {
	case <-scanDone:
		terminated = true

		select {
		case <-mod.quit:
			// we are the ones who stopped it
			terminated = false
		default:
		}
	case <-mod.quit:
		mod.stopScan(scanDone)
	}

	return terminated
}

// stopScan stops the running discovery, waiting for it to start if it is still
// being brought up: until then the Bluetooth stacks report it as not running.
func (mod *BLERecon) stopScan(scanDone <-chan error) {
	deadline := time.After(bleStopScanTimeout)

	for {
		if err := mod.scanner.StopScan(); err != nil {
			mod.Debug("error while stopping the scan: %v", err)
		}

		select {
		case <-scanDone:
			return
		case <-deadline:
			mod.Warning("the discovery did not stop in time")
			return
		case <-time.After(bleScanRetryInterval):
		}
	}
}

func (mod *BLERecon) onDevice(adapter *bluetooth.Adapter, scanResult bluetooth.ScanResult) {
	mod.Session.BLE.AddIfNew(scanResult)
}

func (mod *BLERecon) pruner() {
	presentInterval := time.Duration(mod.devTTL) * time.Second
	ticker := time.NewTicker(bleAliveInterval)
	defer ticker.Stop()

	mod.Debug("started devices pruner with ttl %s", presentInterval)

	for {
		select {
		case <-mod.quit:
			return
		case <-ticker.C:
			// do not prune the device that is being enumerated, since many
			// devices stop advertising while they are connected
			current := mod.enum.current()

			for _, dev := range mod.Session.BLE.Devices() {
				if dev != current && time.Since(dev.LastSeen) > presentInterval {
					mod.Session.BLE.Remove(dev.Address)
				}
			}
		}
	}
}
