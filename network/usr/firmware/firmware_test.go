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
