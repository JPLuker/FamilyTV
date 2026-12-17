package main

import (
	"os"
	"path/filepath"
	"strings"
)

// On a Mac, Montessori shows in Launchpad, Spotlight and the Applications
// folder through a small app in the user's own Applications folder. It only
// opens the installed Montessori. It's made on this Mac, so macOS doesn't
// treat it as a download.
func shortcutPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Applications", "Montessori.app")
}

const shortcutInfo = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>Montessori</string>
	<key>CFBundleIdentifier</key>
	<string>com.montessori.open</string>
	<key>CFBundleName</key>
	<string>Montessori</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>1.0</string>
	<key>LSUIElement</key>
	<true/>
</dict>
</plist>
`

func shortcutScript(program string) string {
	return "#!/bin/sh\nexec '" + strings.ReplaceAll(program, "'", `'\''`) + "'\n"
}

func setShortcut(program string, on bool) error {
	app := shortcutPath()
	if !on {
		return os.RemoveAll(app)
	}
	macos := filepath.Join(app, "Contents", "MacOS")
	if err := os.MkdirAll(macos, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(shortcutInfo), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(macos, "Montessori"), []byte(shortcutScript(program)), 0o755)
}

func shortcutOn(program string) bool {
	b, err := os.ReadFile(filepath.Join(shortcutPath(), "Contents", "MacOS", "Montessori"))
	return err == nil && string(b) == shortcutScript(program)
}
