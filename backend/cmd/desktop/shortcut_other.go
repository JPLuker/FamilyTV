//go:build !windows && !darwin

package main

import (
	"os"
	"path/filepath"
)

// On Linux, Montessori shows in the app menu through a desktop entry in the
// user's own applications folder, which GNOME, KDE, Xfce and others read.
func shortcutPath() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "applications", "montessori.desktop")
}

func menuEntry(program string) string {
	return "[Desktop Entry]\nType=Application\nName=Montessori\nComment=Open the Montessori dashboard\nExec=" +
		quoteExec(program) + "\nIcon=video-display\nTerminal=false\nCategories=AudioVideo;Video;\n"
}

func setShortcut(program string, on bool) error {
	path := shortcutPath()
	if !on {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(menuEntry(program)), 0o644)
}

func shortcutOn(program string) bool {
	b, err := os.ReadFile(shortcutPath())
	return err == nil && string(b) == menuEntry(program)
}
