package wifi

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bettercap/bettercap/v2/network"

	"github.com/gopacket/gopacket"

	"github.com/evilsocket/islazy/async"
	"github.com/evilsocket/islazy/ops"
	"github.com/evilsocket/islazy/str"
)

var (
	errRecon          = errors.New("turn off wifi.recon first")
	errAlreadyRunning = errors.New("bruteforce already running")
	errNotRunning     = errors.New("bruteforce not running")
)

const (
	// bruteforceBackendRaw performs pure Go raw 802.11 authentication from
	// the monitor interface.
	bruteforceBackendRaw = "raw"
	// bruteforceBackendSupplicant spawns the system wpa_supplicant on a
	// managed interface.
	bruteforceBackendSupplicant = "wpa_supplicant"
)

type bruteforceJob struct {
	running  *atomic.Bool
	done     *atomic.Uint64
	iface    string
	essid    string
	password string
	timeout  time.Duration
	raw      *rawTarget
}

type BruteforceSuccess struct {
	Iface    string
	Target   string
	Password string
	Elapsed  time.Duration
}

type bruteforceConfig struct {
	running       atomic.Bool
	queue         *async.WorkQueue
	done          atomic.Uint64
	todo          uint64
	target        string
	wordlist      string
	workers       int
	timeout       int
	wide          bool
	stop_at_first bool
	backend       string

	passwords  []string
	targets    []string
	rawTargets []*rawTarget
	rawOnce    sync.Once
	startTime  time.Time
}

func NewBruteForceConfig() *bruteforceConfig {
	return &bruteforceConfig{
		wordlist:      "/usr/share/dict/words",
		backend:       bruteforceBackendRaw,
		passwords:     make([]string, 0),
		targets:       make([]string, 0),
		workers:       1,
		wide:          false,
		stop_at_first: true,
		timeout:       15,
		queue:         nil,
		done:          atomic.Uint64{},
		todo:          0,
	}
}

func (bruteforce *bruteforceConfig) setup(mod *WiFiModule) (err error) {
	if bruteforce.running.Load() {
		return errAlreadyRunning
	} else if err, bruteforce.target = mod.StringParam("wifi.bruteforce.target"); err != nil {
		return err
	} else if err, bruteforce.wordlist = mod.StringParam("wifi.bruteforce.wordlist"); err != nil {
		return err
	} else if err, bruteforce.workers = mod.IntParam("wifi.bruteforce.workers"); err != nil {
		return err
	} else if err, bruteforce.timeout = mod.IntParam("wifi.bruteforce.timeout"); err != nil {
		return err
	} else if err, bruteforce.wide = mod.BoolParam("wifi.bruteforce.wide"); err != nil {
		return err
	} else if err, bruteforce.stop_at_first = mod.BoolParam("wifi.bruteforce.stop_at_first"); err != nil {
		return err
	} else if err, bruteforce.backend = mod.StringParam("wifi.bruteforce.backend"); err != nil {
		return err
	}

	// load targets
	bruteforce.targets = make([]string, 0)

	if bruteforce.target == "" {
		// all visible APs
		for _, ap := range mod.Session.WiFi.List() {
			if !ap.IsOpen() {
				target := ap.ESSID()
				if target == "<hidden>" || target == "" {
					target = ap.BSSID()
				}
				bruteforce.targets = append(bruteforce.targets, target)
			}
		}
	} else {
		bruteforce.targets = str.Comma(bruteforce.target)
	}

	nTargets := len(bruteforce.targets)
	if nTargets == 0 {
		return fmt.Errorf("no target selected with wifi.bruteforce.target='%s'", bruteforce.target)
	}

	mod.Info("selected %d target%s to bruteforce", nTargets, ops.Ternary(nTargets > 1, "s", ""))

	if bruteforce.backend == bruteforceBackendRaw {
		if err := mod.setupRawBruteforce(); err != nil {
			return err
		}
	}

	// load wordlist
	bruteforce.passwords = make([]string, 0)
	fp, err := os.Open(bruteforce.wordlist)
	if err != nil {
		return err
	}
	defer fp.Close()

	scanner := bufio.NewScanner(fp)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		line := str.Trim(scanner.Text())
		if line != "" {
			bruteforce.passwords = append(bruteforce.passwords, line)
		}
	}

	mod.Info("loaded %d passwords from %s", len(bruteforce.passwords), bruteforce.wordlist)

	mod.Info("starting %d workers ...", mod.bruteforce.workers)

	bruteforce.queue = async.NewQueue(mod.bruteforce.workers, mod.bruteforceWorker)

	bruteforce.running.Store(true)

	return
}

// newJob builds the job for the target at index targetIdx and the given
// password, attaching the resolved raw target when the raw backend is used.
func (bruteforce *bruteforceConfig) newJob(iface string, targetIdx int, password string) bruteforceJob {
	job := bruteforceJob{
		running:  &bruteforce.running,
		done:     &bruteforce.done,
		iface:    iface,
		essid:    bruteforce.targets[targetIdx],
		password: password,
		timeout:  time.Second * time.Duration(bruteforce.timeout),
	}
	if targetIdx < len(bruteforce.rawTargets) {
		job.raw = bruteforce.rawTargets[targetIdx]
	}
	return job
}

func (mod *WiFiModule) bruteforceWorker(arg async.Job) {
	job := arg.(bruteforceJob)
	defer job.done.Add(1)

	mod.Debug("got job %+v", job)

	if job.running.Load() {
		start := time.Now()

		if authenticated, err := wifiBruteforce(mod, job); err != nil {
			mod.Error("%v", err)
			// stop on error
			job.running.Store(false)
		} else if authenticated {
			// send event
			mod.Session.Events.Add("wifi.bruteforce.success", BruteforceSuccess{
				Elapsed:  time.Since(start),
				Iface:    job.iface,
				Target:   job.essid,
				Password: job.password,
			})
			if mod.bruteforce.stop_at_first {
				// stop if stop_at_first==true
				job.running.Store(false)
			}
		}
	}
}

// formatETA renders a duration as dd:hh:mm:ss for the bruteforce ETA.
func formatETA(d time.Duration) string {
	d = d.Round(time.Second)
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	mins := d / time.Minute
	d -= mins * time.Minute
	secs := d / time.Second
	return fmt.Sprintf("%d:%02d:%02d:%02d", days, hours, mins, secs)
}

func (mod *WiFiModule) showBruteforceProgress() {
	done := mod.bruteforce.done.Load()
	progress := 100.0 * (float64(done) / float64(mod.bruteforce.todo))
	mod.State.Store("bruteforce.progress", progress)

	if mod.bruteforce.running.Load() {
		// average rate since the run started
		rate := float64(0)
		if elapsed := time.Since(mod.bruteforce.startTime).Seconds(); elapsed > 0 {
			rate = float64(done) / elapsed
		}
		mod.State.Store("bruteforce.rate", rate)

		eta := ""
		if rate > 0 {
			remaining := time.Duration(float64(mod.bruteforce.todo-done) / rate * float64(time.Second))
			eta = fmt.Sprintf(", ETA ~%s", formatETA(remaining))
			mod.State.Store("bruteforce.eta", formatETA(remaining))
		}

		mod.Info("[%.2f%%] performed %d of %d bruteforcing attempts (%.2f attempts/s%s)",
			progress,
			done,
			mod.bruteforce.todo,
			rate,
			eta)
	}
}

func (mod *WiFiModule) startBruteforce() (err error) {
	var ifName string

	if mod.Running() {
		return errRecon
	} else if err = mod.bruteforce.setup(mod); err != nil {
		return err
	} else if mod.bruteforce.backend == bruteforceBackendRaw {
		// the raw backend needs the monitor mode handle for both injection
		// and reception, with fast frame delivery to beat the AP's EAPOL
		// retransmission timers
		mod.pcapTimeout = 50 * time.Millisecond

		// resolve the interface early so it can be prepared
		if err, ifName = mod.StringParam("wifi.interface"); err != nil {
			return err
		} else if ifName == "" {
			ifName = mod.Session.Interface.Name()
		}

		// APs that require acknowledged associations only talk to stations
		// whose frames are ACKed at the PHY level: prefer a native active
		// monitor interface when the phy supports it, otherwise we'll rely
		// on the IBSS shadow interface
		if phy := network.InterfacePhy(ifName); network.SupportsActiveMonitor(phy) {
			mod.Info("creating active monitor interface ...")
			if vif, verr := mod.setupActiveMonitor(phy); verr != nil {
				mod.Warning("could not create an active monitor interface: %v", verr)
			} else {
				mod.Debug("using active monitor interface %s", vif)
				mod.Session.Env.Set("wifi.interface", vif)
				mod.activeMon = true
			}
		}

		if err = mod.Configure(); err != nil {
			return err
		}
		ifName = mod.iface.Name()

		// keep NetworkManager away from the interface, best effort
		mod.unmanageNetworkManager(ifName)

		mod.rawRx = make(chan gopacket.Packet, 1024)
		mod.rawTransport = &rawTransport{mod: mod, rx: mod.rawRx}
		mod.bruteforce.rawOnce = sync.Once{}
		mod.startRawReader(mod.bruteforce.running.Load)

		// create the IBSS shadow interface so that the AP's frames get
		// acknowledged at the PHY level (see wifi_ibss_linux.go)
		if !mod.activeMon {
			if err := mod.setupIBSSShadow(); err != nil {
				mod.Warning("could not create the IBSS shadow interface: %v", err)
				mod.Warning("APs that require acknowledged associations will not respond; use an ath9k_htc/mt76 adapter or the wpa_supplicant backend")
			} else {
				mod.ibssShadow = true
			}
		}
	} else if err, ifName = mod.StringParam("wifi.interface"); err != nil {
		return err
	} else if ifName == "" {
		mod.iface = mod.Session.Interface
		ifName = mod.iface.Name()
	} else if mod.iface, err = network.FindInterface(ifName); err != nil {
		return fmt.Errorf("could not find interface %s: %v", ifName, err)
	} else if mod.iface == nil {
		return fmt.Errorf("could not find interface %s", ifName)
	}

	mod.Info("using interface %s with the %s backend", ifName, mod.bruteforce.backend)

	mod.bruteforce.todo = uint64(len(mod.bruteforce.passwords) * len(mod.bruteforce.targets))
	mod.bruteforce.done.Store(0)
	mod.bruteforce.startTime = time.Now()

	// Mark the module as running so a SIGINT/SIGTERM (session.Close) or an
	// explicit stop reaches stopLocked and tears the interface back down.
	// recon and bruteforce are mutually exclusive (see the errRecon guard), so
	// this never races a running recon.
	if err := mod.SetRunning(true, nil); err != nil {
		mod.stopRawBruteforce()
		return err
	}

	mod.Info("bruteforce running ...")

	go func() {
		go func() {
			if mod.bruteforce.wide {
				for _, password := range mod.bruteforce.passwords {
					for i := range mod.bruteforce.targets {
						if mod.bruteforce.running.Load() {
							mod.bruteforce.queue.Add(async.Job(mod.bruteforce.newJob(mod.iface.Name(), i, password)))
						}
					}
				}
			} else {
				for i := range mod.bruteforce.targets {
					for _, password := range mod.bruteforce.passwords {
						if mod.bruteforce.running.Load() {
							mod.bruteforce.queue.Add(async.Job(mod.bruteforce.newJob(mod.iface.Name(), i, password)))
						}
					}
				}
			}
		}()

		for mod.bruteforce.running.Load() && mod.bruteforce.done.Load() < mod.bruteforce.todo {
			time.Sleep(time.Second * time.Duration(mod.bruteforce.timeout))
			mod.showBruteforceProgress()
		}

		mod.bruteforce.running.Store(false)

		if mod.bruteforce.backend == bruteforceBackendRaw {
			mod.stopRawBruteforce()
		}
		// clear the module running flag set at start (best effort: it may
		// already be clear if a concurrent Stop got here first).
		mod.SetRunning(false, nil)

		if mod.bruteforce.done.Load() == mod.bruteforce.todo {
			mod.Info("bruteforcing completed")
		} else {
			mod.Info("bruteforcing stopped")
		}
	}()

	return nil
}

func (mod *WiFiModule) stopBruteforce() error {
	if !mod.bruteforce.running.Load() {
		return errNotRunning
	}

	mod.Info("stopping bruteforcing ...")

	mod.bruteforce.running.Store(false)

	if mod.bruteforce.backend == bruteforceBackendRaw {
		mod.stopRawBruteforce()
	}

	mod.SetRunning(false, nil)

	return nil
}
