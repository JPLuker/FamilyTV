package main

import (
	"os"
	"path/filepath"
	"runtime"
)

// Montessori was called FamilyTV. These helpers carry a family's settings,
// profiles and pairing certificate over from the old name, and take away the
// old name's menu entry, autostart entry and program, so nothing is left
// pointing at a program that is no longer there.

// moveOldData renames the old FamilyTV settings folder to the Montessori one.
// It does nothing once the Montessori folder exists. A FamilyTV copy that is
// still running is asked to stop first, so it doesn't write to the old
// folder again.
func moveOldData(base, data string) {
	old := filepath.Join(base, "FamilyTV")
	if _, err := os.Stat(data); err == nil {
		return
	}
	if info, err := os.Stat(old); err != nil || !info.IsDir() {
		return
	}
	oldPlaces := places{data: old, settings: filepath.Join(old, "settings.json"), token: filepath.Join(old, "control-token")}
	if saved := oldPlaces.load(); saved.Port != 0 && serviceAt(saved.Port) == "FamilyTV" {
		quit(oldPlaces, saved.Port)
	}
	_ = os.Rename(old, data)
}

// tidyOldName renames files inside the settings folder and removes the
// old program, menu entry and autostart entry. Each step is best effort.
func tidyOldName(p places) {
	for from, to := range map[string]string{
		"familytv.json":     "montessori.json",
		"familytv-cert.pem": "montessori-cert.pem",
		"familytv-key.pem":  "montessori-key.pem",
		"familytv.log":      "montessori.log",
	} {
		from, to = filepath.Join(p.data, from), filepath.Join(p.data, to)
		if _, err := os.Stat(to); os.IsNotExist(err) {
			_ = os.Rename(from, to)
		}
	}
	// The program a download zip installed under the old name.
	_ = os.Remove(filepath.Join(p.data, "app", "FamilyTV"))
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			oldApp := filepath.Join(local, "Programs", "FamilyTV")
			// Keep FFmpeg if it was downloaded already.
			if _, err := os.Stat(filepath.Join(p.app, "ffmpeg")); os.IsNotExist(err) {
				_ = os.MkdirAll(p.app, 0o700)
				_ = os.Rename(filepath.Join(oldApp, "ffmpeg"), filepath.Join(p.app, "ffmpeg"))
			}
			_ = os.RemoveAll(oldApp)
		}
	}
	removeOldEntries()
}
