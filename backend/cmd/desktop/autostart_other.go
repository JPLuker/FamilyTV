//go:build !windows && !darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
)

// On Linux, Montessori starts when the user logs in to their desktop through
// the standard autostart folder, which GNOME, KDE, Xfce and others read.
func autostartPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "autostart", "montessori.desktop")
}

// quoteExec quotes a path for a desktop entry's Exec line.
func quoteExec(program string) string {
	return `"` + strings.NewReplacer(`\`, `\\\\`, `"`, `\"`, "`", "\\`", "$", `\$`).Replace(program) + `"`
}

func desktopEntry(program string) string {
	return "[Desktop Entry]\nType=Application\nName=Montessori\nComment=Runs Montessori for your TVs and phones\nExec=" +
		quoteExec(program) + " --background\nTerminal=false\nNoDisplay=false\nX-GNOME-Autostart-enabled=true\n"
}

func setAutostart(program string, on bool) error {
	path := autostartPath()
	if !on {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(desktopEntry(program)), 0o644)
}

func autostartOn(program string) bool {
	b, err := os.ReadFile(autostartPath())
	return err == nil && string(b) == desktopEntry(program)
}
