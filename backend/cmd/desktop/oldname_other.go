//go:build !windows && !darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
)

// removeOldEntries takes away the autostart and app menu entries that a
// FamilyTV copy added before the rename to Montessori.
func removeOldEntries() {
	for _, path := range []string{
		filepath.Join(filepath.Dir(autostartPath()), "familytv.desktop"),
		filepath.Join(filepath.Dir(shortcutPath()), "familytv.desktop"),
	} {
		if b, err := os.ReadFile(path); err == nil && strings.Contains(string(b), "FamilyTV") {
			_ = os.Remove(path)
		}
	}
}
