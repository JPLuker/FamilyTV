package main

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

const (
	detachedProcess       = 0x00000008
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
)

// startDetached starts Montessori with no window, on its own.
func startDetached(program string, args ...string) error {
	cmd := exec.Command(program, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: detachedProcess | createNewProcessGroup, HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// deleteAfterExit asks Windows to delete the folders a few seconds after
// Montessori stops, since a running program's file can't be deleted.
func deleteAfterExit(folders []string) error {
	var quoted []string
	for _, folder := range folders {
		if strings.ContainsAny(folder, `"%^&|<>`) {
			continue
		}
		quoted = append(quoted, `rmdir /s /q "`+folder+`"`)
	}
	if len(quoted) == 0 {
		return nil
	}
	script := `ping -n 4 127.0.0.1 >nul & ` + strings.Join(quoted, " & ")
	shell := os.Getenv("ComSpec")
	if shell == "" {
		shell = "cmd.exe"
	}
	cmd := exec.Command(shell)
	// cmd.exe drops the outer quotes and runs the rest as written.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow | detachedProcess, HideWindow: true, CmdLine: `cmd.exe /c "` + script + `"`}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

var messageBox = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

// showError shows the message in a window, since Montessori has no console on
// Windows.
func showError(message string) {
	println("Montessori couldn't start:", message)
	if os.Getenv("MONTESSORI_NO_DIALOG") != "" {
		return
	}
	text, _ := syscall.UTF16PtrFromString("Montessori couldn't start.\n\n" + message)
	title, _ := syscall.UTF16PtrFromString("Montessori")
	const okWithWarning = 0x30
	messageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), okWithWarning)
}
