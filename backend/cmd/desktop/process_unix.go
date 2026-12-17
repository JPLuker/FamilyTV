//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
)

// startDetached starts Montessori in its own session, so closing the terminal
// or window it was opened from doesn't stop it.
func startDetached(program string, args ...string) error {
	cmd := exec.Command(program, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// deleteAfterExit deletes the folders now; a running program's file can be
// deleted on Mac and Linux.
func deleteAfterExit(folders []string) error {
	for _, folder := range folders {
		if err := os.RemoveAll(folder); err != nil {
			return err
		}
	}
	return nil
}

// showError prints the message and, when Montessori was opened by a
// double-click, shows it in a window too.
func showError(message string) {
	println("Montessori couldn't start:", message)
	if os.Getenv("MONTESSORI_NO_DIALOG") != "" {
		return
	}
	text := "Montessori couldn't start.\n\n" + message
	switch runtime.GOOS {
	case "darwin":
		quoted := `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
		_ = exec.Command("osascript", "-e", "display dialog "+quoted+` with title "Montessori" buttons {"OK"} default button "OK" with icon caution`).Run()
	default:
		if os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" {
			if path, err := exec.LookPath("zenity"); err == nil {
				_ = exec.Command(path, "--warning", "--title=Montessori", "--text="+text).Run()
			}
		}
	}
}
