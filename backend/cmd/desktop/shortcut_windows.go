package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// On Windows, Montessori shows in the Start menu through a shortcut in the
// user's own Start menu folder. Windows' own scripting makes the shortcut;
// the paths go in through the environment, so nothing in them is run.
func shortcutPath() string {
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Montessori.lnk")
}

const makeShortcut = `$s=(New-Object -ComObject WScript.Shell).CreateShortcut($env:MONTESSORI_SHORTCUT);` +
	`$s.TargetPath=$env:MONTESSORI_PROGRAM;$s.WorkingDirectory=Split-Path $env:MONTESSORI_PROGRAM;` +
	`$s.Description='Open the Montessori dashboard';$s.Save()`

func setShortcut(program string, on bool) error {
	path := shortcutPath()
	if os.Getenv("APPDATA") == "" {
		return nil
	}
	if !on {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if os.Getenv("SystemRoot") == "" {
		shell = "powershell.exe"
	}
	cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", makeShortcut)
	cmd.Env = append(os.Environ(), "MONTESSORI_SHORTCUT="+path, "MONTESSORI_PROGRAM="+program)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
	return cmd.Run()
}

func shortcutOn(string) bool {
	_, err := os.Stat(shortcutPath())
	return err == nil
}
