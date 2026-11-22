// Package firmware implements the lookup policy every userland chip driver
// uses for its firmware and other binary assets.
//
// Each driver embeds its assets (go:embed) so a stock build works out of the
// box, but a user can override any of them, which matters when a card needs a
// different revision of a blob or when a distro already ships one:
//
//	BETTERCAP_WIFI_FIRMWARE=/path/to/file.bin   (single file override)
//	BETTERCAP_WIFI_FIRMWARE_DIR=/some/dir        (directory searched first)
//	./<name>, ./<vendor>/<name>
//	/lib/firmware[/<vendor>]/<name>
//	/usr/lib/firmware[/<vendor>]/<name>
//	/usr/local/share/bettercap[/<vendor>]/<name>
//	<user config>/bettercap[/<vendor>]/<name>
//	~/.bettercap[/<vendor>]/<name>
//	embedded copy (last resort)
package firmware

import (
	"fmt"
	"os"
	"path/filepath"
)

// Image is a resolved asset.
type Image struct {
	// Name is the file name, e.g. "rt2870.bin".
	Name string
	// Data is the asset contents.
	Data []byte
	// Source describes where Data came from, for logs: a path or "embedded".
	Source string
}

// Load resolves name using the policy above. embedded may be nil for assets
// that are not shipped in the binary, in which case a missing file is an
// error. vendor is an optional subdirectory (e.g. "ralink").
func Load(name string, embedded []byte, vendor string) (*Image, error) {
	var dirs []string
	if override := os.Getenv("BETTERCAP_WIFI_FIRMWARE"); override != "" {
		if filepath.Base(override) == name {
			if img, err := readImage(override); err == nil {
				return img, nil
			}
		} else {
			dirs = append(dirs, override)
		}
	}
	for _, path := range searchPaths(dirs, vendor, []string{name}) {
		if img, err := readImage(path); err == nil {
			return img, nil
		}
	}
	if len(embedded) > 0 {
		return &Image{Name: name, Data: embedded, Source: "embedded"}, nil
	}
	return nil, fmt.Errorf("%q not found; set BETTERCAP_WIFI_FIRMWARE=/path/to/%s or BETTERCAP_WIFI_FIRMWARE_DIR", name, name)
}

// LoadExternal searches each firmware location for an ordered list of compatible images.
// An explicit file override may have any name.
func LoadExternal(vendor, preferred string, alternatives ...string) (*Image, error) {
	names := append([]string{preferred}, alternatives...)
	var dirs []string
	if override := os.Getenv("BETTERCAP_WIFI_FIRMWARE"); override != "" {
		info, err := os.Stat(override)
		if err != nil {
			return nil, fmt.Errorf("firmware override: %w", err)
		}
		if !info.IsDir() {
			return readImage(override)
		}
		dirs = append(dirs, override)
	}
	return findExternal(dirs, vendor, names)
}

func findExternal(dirs []string, vendor string, names []string) (*Image, error) {
	for _, path := range searchPaths(dirs, vendor, names) {
		img, err := readImage(path)
		if err == nil {
			return img, nil
		}
		if !os.IsNotExist(err) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("firmware %v not found; set BETTERCAP_WIFI_FIRMWARE or BETTERCAP_WIFI_FIRMWARE_DIR", names)
}

func readImage(path string) (*Image, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return &Image{Name: filepath.Base(path), Data: data, Source: path}, nil
}

func searchPaths(dirs []string, vendor string, names []string) []string {
	if dir := os.Getenv("BETTERCAP_WIFI_FIRMWARE_DIR"); dir != "" {
		dirs = append(dirs, dir)
	}
	dirs = append(dirs, ".", "/lib/firmware", "/usr/lib/firmware", "/usr/local/share/bettercap")
	if dir, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, filepath.Join(dir, "bettercap"))
	}
	if dir, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(dir, ".bettercap"))
	}
	var paths []string
	for _, dir := range dirs {
		for _, name := range names {
			paths = append(paths, filepath.Join(dir, name))
			if vendor != "" {
				paths = append(paths, filepath.Join(dir, vendor, name))
			}
		}
	}
	return paths
}

// LoadExternalPair resolves two distinct images using the firmware search path.
// An explicit file override identifies one of the two by name. Its directory
// is also searched first for the companion image.
func LoadExternalPair(vendor, first, second string) (*Image, *Image, error) {
	var dirs []string
	if override := os.Getenv("BETTERCAP_WIFI_FIRMWARE"); override != "" {
		st, err := os.Stat(override)
		if err != nil {
			return nil, nil, fmt.Errorf("firmware override: %w", err)
		}
		if !st.IsDir() {
			if name := filepath.Base(override); name != first && name != second {
				return nil, nil, fmt.Errorf("firmware override must identify %s, %s, or a firmware directory", first, second)
			}
			override = filepath.Dir(override)
		}
		dirs = []string{override}
	}

	a, err := findExternal(dirs, vendor, []string{first})
	if err != nil {
		return nil, nil, err
	}
	b, err := findExternal(dirs, vendor, []string{second})
	if err != nil {
		return nil, nil, err
	}
	return a, b, nil
}
