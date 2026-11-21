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
	for _, candidate := range candidates(name, vendor) {
		data, err := os.ReadFile(candidate)
		if err == nil {
			return &Image{Name: name, Data: data, Source: candidate}, nil
		}
	}

	if len(embedded) > 0 {
		return &Image{Name: name, Data: embedded, Source: "embedded"}, nil
	}

	return nil, fmt.Errorf("%q not found; set BETTERCAP_WIFI_FIRMWARE=/path/to/%s or BETTERCAP_WIFI_FIRMWARE_DIR", name, name)
}

func candidates(name, vendor string) []string {
	var paths []string

	withVendor := func(dir string) {
		paths = append(paths, filepath.Join(dir, name))
		if vendor != "" {
			paths = append(paths, filepath.Join(dir, vendor, name))
		}
	}

	// Explicit single-file override wins over everything.
	if env := os.Getenv("BETTERCAP_WIFI_FIRMWARE"); env != "" {
		if filepath.Base(env) == name {
			paths = append(paths, env)
		} else {
			// A directory was given: look inside it.
			paths = append(paths, filepath.Join(env, name))
			if vendor != "" {
				paths = append(paths, filepath.Join(env, vendor, name))
			}
		}
	}

	if dir := os.Getenv("BETTERCAP_WIFI_FIRMWARE_DIR"); dir != "" {
		withVendor(dir)
	}

	paths = append(paths, name)
	if vendor != "" {
		paths = append(paths, filepath.Join(vendor, name))
	}

	for _, dir := range []string{
		"/lib/firmware",
		"/usr/lib/firmware",
		"/usr/local/share/bettercap",
	} {
		withVendor(dir)
	}

	if dir, err := os.UserConfigDir(); err == nil {
		withVendor(filepath.Join(dir, "bettercap"))
	}
	if dir, err := os.UserHomeDir(); err == nil {
		withVendor(filepath.Join(dir, ".bettercap"))
	}

	return paths
}
