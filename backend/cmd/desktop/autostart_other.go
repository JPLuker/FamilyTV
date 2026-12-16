//go:build !windows && !darwin

package main

import (
	"os"
	"path/filepath"
	"strings"
)

// On Linux, FamilyTV starts when the user logs in to their desktop through
// the standard autostart folder, which GNOME, KDE, Xfce and others read.
func autostartPath() string {
	base, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "autostart", "familytv.desktop")
}

func desktopEntry(program string) string {
	quoted := `"` + strings.NewReplacer(`\`, `\\\\`, `"`, `\"`, "`", "\\`", "$", `\$`).Replace(program) + `"`
	return "[Desktop Entry]\nType=Application\nName=FamilyTV\nComment=Runs FamilyTV for your TVs and phones\nExec=" +
		quoted + " --background\nTerminal=false\nNoDisplay=false\nX-GNOME-Autostart-enabled=true\n"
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
