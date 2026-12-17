package main

import (
	"bytes"
	"encoding/xml"
	"os"
	"path/filepath"
)

// On a Mac, Montessori starts when the user logs in through a launch agent in
// their own Library folder. macOS shows it under Login Items as a
// background item, where it can also be turned off.
func agentPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", "com.montessori.computer.plist")
}

func escape(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func agent(program string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>com.montessori.computer</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + escape(program) + `</string>
		<string>--background</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`
}

func setAutostart(program string, on bool) error {
	path := agentPath()
	if !on {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(agent(program)), 0o644)
}

func autostartOn(program string) bool {
	b, err := os.ReadFile(agentPath())
	return err == nil && string(b) == agent(program)
}
