//go:build !windows && !darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFamilyTVDataMovesToMontessori(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "share"))
	base := filepath.Join(home, "config")
	old := filepath.Join(base, "FamilyTV")
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(old, "familytv.json"), "family")
	write(filepath.Join(old, "familytv-cert.pem"), "cert")
	write(filepath.Join(old, "settings.json"), `{"media_dir":"/videos"}`)
	write(filepath.Join(old, "app", "FamilyTV"), "old program")
	write(filepath.Join(old, "app", "ffmpeg", "ffmpeg"), "tools")
	write(filepath.Join(base, "autostart", "familytv.desktop"), "Exec=\"/x/FamilyTV/app/FamilyTV\" --background\n")
	write(filepath.Join(home, "share", "applications", "familytv.desktop"), "Exec=\"/x/FamilyTV/app/FamilyTV\"\n")
	write(filepath.Join(base, "autostart", "other.desktop"), "Exec=other\n")

	data := filepath.Join(base, "Montessori")
	moveOldData(base, data)
	tidyOldName(places{data: data, app: filepath.Join(data, "app")})

	for path, want := range map[string]string{
		"montessori.json":     "family",
		"montessori-cert.pem": "cert",
		"settings.json":       `{"media_dir":"/videos"}`,
		"app/ffmpeg/ffmpeg":   "tools",
	} {
		if b, err := os.ReadFile(filepath.Join(data, path)); err != nil || string(b) != want {
			t.Fatalf("%s: %q %v", path, b, err)
		}
	}
	for _, gone := range []string{old, filepath.Join(data, "app", "FamilyTV"),
		filepath.Join(base, "autostart", "familytv.desktop"), filepath.Join(home, "share", "applications", "familytv.desktop")} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Fatalf("%s is still there", gone)
		}
	}
	if _, err := os.Stat(filepath.Join(base, "autostart", "other.desktop")); err != nil {
		t.Fatal("another app's entry was removed")
	}
	// A second run leaves the Montessori folder alone.
	write(filepath.Join(old, "familytv.json"), "newer old copy")
	moveOldData(base, data)
	if b, _ := os.ReadFile(filepath.Join(data, "montessori.json")); string(b) != "family" {
		t.Fatal("the Montessori folder was replaced")
	}
}
