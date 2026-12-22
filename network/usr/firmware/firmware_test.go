package firmware

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPrefersFileOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "blob.bin")
	if err := os.WriteFile(path, []byte("from-disk"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("BETTERCAP_WIFI_FIRMWARE", path)

	img, err := Load("blob.bin", []byte("from-embed"), "vendor")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if string(img.Data) != "from-disk" {
		t.Errorf("data = %q, want from-disk", img.Data)
	}
	if img.Source != path {
		t.Errorf("source = %q, want %q", img.Source, path)
	}
}

func TestLoadDirectoryOverride(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "vendor")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "blob.bin"), []byte("dir"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", dir)

	img, err := Load("blob.bin", nil, "vendor")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if string(img.Data) != "dir" {
		t.Errorf("data = %q, want dir", img.Data)
	}
}

func TestLoadFallsBackToEmbedded(t *testing.T) {
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(previous)

	img, err := Load("does-not-exist.bin", []byte("embedded"), "vendor")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if img.Source != "embedded" || string(img.Data) != "embedded" {
		t.Errorf("got %q from %q", img.Data, img.Source)
	}
}

func TestLoadMissing(t *testing.T) {
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(previous)

	if _, err := Load("nope.bin", nil, ""); err == nil {
		t.Error("expected an error when the asset exists nowhere")
	}
}

func TestExternalFirmwarePreference(t *testing.T) {
	dir := t.TempDir()
	vendor := filepath.Join(dir, "mediatek")
	if err := os.Mkdir(vendor, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", dir)
	check := func(name string) {
		t.Helper()
		img, err := LoadExternal("mediatek", "mt7610e.bin", "mt7610u.bin")
		if err != nil || img.Name != name || string(img.Data) != name {
			t.Fatalf("got %+v %v, want %q", img, err, name)
		}
	}
	for _, name := range []string{"mt7610u.bin", "mt7610e.bin"} {
		if err := os.WriteFile(filepath.Join(vendor, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		check(name)
	}
	override := t.TempDir()
	if err := os.WriteFile(filepath.Join(override, "mt7610u.bin"), []byte("mt7610u.bin"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", override)
	check("mt7610u.bin")
	path := filepath.Join(override, "custom.fw")
	if err := os.WriteFile(path, []byte("custom.fw"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", path)
	check("custom.fw")
}

func TestExternalPairDistinctOverrides(t *testing.T) {
	root := t.TempDir()
	vendor := filepath.Join(root, "mediatek")
	if err := os.Mkdir(vendor, 0700); err != nil {
		t.Fatal(err)
	}
	first, second := "patch.bin", "code.bin"
	for _, name := range []string{first, second, "unrelated.bin"} {
		if err := os.WriteFile(filepath.Join(vendor, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, override := range []string{root, filepath.Join(vendor, first), filepath.Join(vendor, second)} {
		t.Setenv("BETTERCAP_WIFI_FIRMWARE", override)
		a, b, err := LoadExternalPair("mediatek", first, second)
		if err != nil || string(a.Data) != first || string(b.Data) != second {
			t.Fatalf("override %s: %v", override, err)
		}
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(vendor, "unrelated.bin"))
	if _, _, err := LoadExternalPair("mediatek", first, second); err == nil {
		t.Fatal("accepted ambiguous file override")
	}
}

func TestWorkingDirectoryNeedsExplicitOptIn(t *testing.T) {
	t.Chdir(t.TempDir())
	const name = "bettercap-test-shadow.bin"
	if err := os.WriteFile(name, []byte("cwd"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", "")
	if img, err := Load(name, []byte("builtin"), ""); err != nil || img.Source != "embedded" {
		t.Fatalf("implicit local firmware: %+v, %v", img, err)
	}
	if _, err := LoadExternal("", name); err == nil {
		t.Fatal("external loader used the working directory")
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", ".")
	if img, err := Load(name, nil, ""); err != nil || string(img.Data) != "cwd" {
		t.Fatalf("explicit local firmware: %+v, %v", img, err)
	}
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(t.TempDir(), name))
	if _, err := Load(name, []byte("builtin"), ""); !os.IsNotExist(err) {
		t.Fatalf("missing explicit override: %v", err)
	}
}

// A same-named file in a system or user firmware directory must not replace
// the embedded image the driver was tested with. Only an explicit override may.
func TestInstalledFirmwareDoesNotReplaceEmbedded(t *testing.T) {
	home := t.TempDir()
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", "")
	// The home and configuration directories come from these on Windows.
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	installed := filepath.Join(home, ".bettercap", "vendor")
	if err := os.MkdirAll(installed, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(installed, "blob.bin"), []byte("installed"), 0o600); err != nil {
		t.Fatal(err)
	}

	img, err := Load("blob.bin", []byte("embedded"), "vendor")
	if err != nil || img.Source != "embedded" || string(img.Data) != "embedded" {
		t.Fatalf("embedded asset: %+v, %v", img, err)
	}
	// An asset that is not shipped in the binary still comes from there.
	img, err = Load("blob.bin", nil, "vendor")
	if err != nil || string(img.Data) != "installed" {
		t.Fatalf("external asset: %+v, %v", img, err)
	}

	explicit := t.TempDir()
	if err := os.WriteFile(filepath.Join(explicit, "blob.bin"), []byte("explicit"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, variable := range []string{"BETTERCAP_WIFI_FIRMWARE", "BETTERCAP_WIFI_FIRMWARE_DIR"} {
		t.Setenv("BETTERCAP_WIFI_FIRMWARE", "")
		t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", "")
		t.Setenv(variable, explicit)
		img, err = Load("blob.bin", []byte("embedded"), "vendor")
		if err != nil || string(img.Data) != "explicit" {
			t.Fatalf("%s: %+v, %v", variable, img, err)
		}
	}

	// A file override for a different asset leaves this one alone.
	t.Setenv("BETTERCAP_WIFI_FIRMWARE_DIR", "")
	t.Setenv("BETTERCAP_WIFI_FIRMWARE", filepath.Join(explicit, "other.bin"))
	img, err = Load("blob.bin", []byte("embedded"), "vendor")
	if err != nil || img.Source != "embedded" {
		t.Fatalf("unrelated file override: %+v, %v", img, err)
	}
}
