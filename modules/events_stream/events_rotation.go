package events_stream

import (
	"fmt"
	"github.com/evilsocket/islazy/zip"
	"math"
	"os"
	"time"
)

// openOutput opens the output file and makes the module its owner.
func (mod *EventsStream) openOutput() error {
	fp, err := os.OpenFile(mod.outputName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	// a log left by a previous run counts from its own last write, so that it's
	// rotated if its period ended in the meantime
	mod.rotation.lastCheck = time.Now()
	if info, err := fp.Stat(); err == nil && info.Size() > 0 {
		mod.rotation.lastCheck = info.ModTime()
	}

	mod.output = fp
	mod.outputFile.Store(fp)
	return nil
}

// periodEnded returns true if a multiple of the rotation period went by since
// the last time it was called, or since the output file was opened.
func (r *rotation) periodEnded(now time.Time) bool {
	periods := func(t time.Time) float64 {
		return math.Floor(float64(t.UnixNano()) / float64(time.Second) / r.Period)
	}
	ended := periods(now) > periods(r.lastCheck)
	r.lastCheck = now
	return ended
}

// rotatedName returns a name that is not used by any previous log, compressed
// or not, as more than one rotation can have the same timestamp.
func (mod *EventsStream) rotatedName() string {
	exists := func(path string) bool {
		_, err := os.Lstat(path)
		return err == nil
	}

	base := fmt.Sprintf("%s-%s", mod.outputName, time.Now().Format(mod.rotation.Format))
	name := base
	for i := 1; exists(name) || exists(name+".zip"); i++ {
		name = fmt.Sprintf("%s.%d", base, i)
	}
	return name
}

func (mod *EventsStream) doRotation() {
	// rotate only a file the module owns, never os.Stdout
	output := mod.outputFile.Load()
	if output == nil {
		return
	} else if !mod.rotation.Enabled {
		return
	}

	mod.rotation.Lock()
	defer mod.rotation.Unlock()

	doRotate := false
	if info, err := output.Stat(); err == nil {
		if mod.rotation.How == "size" {
			doRotate = float64(info.Size()) >= float64(mod.rotation.Period*1024*1024)
		} else if mod.rotation.How == "time" {
			doRotate = mod.rotation.periodEnded(time.Now()) && info.Size() > 0
		}
	}

	if doRotate {
		var err error

		name := mod.rotatedName()

		if err := output.Close(); err != nil {
			mod.Printf("could not close log for rotation: %s\n", err)
			return
		}

		if err := os.Rename(mod.outputName, name); err != nil {
			mod.Printf("could not rename %s to %s: %s\n", mod.outputName, name, err)
		} else if mod.rotation.Compress {
			zipName := fmt.Sprintf("%s.zip", name)
			if err = zip.Files(zipName, []string{name}); err != nil {
				mod.Printf("error creating %s: %s", zipName, err)
			} else if err = os.Remove(name); err != nil {
				mod.Printf("error deleting %s: %s", name, err)
			}
		}

		if err = mod.openOutput(); err != nil {
			mod.Printf("could not open %s: %s", mod.outputName, err)
		}
	}
}
