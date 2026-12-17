//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartsWithTheComputerAndStops(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	program := filepath.Join(home, "My Apps", `Family"TV`)
	if autostartOn(program) {
		t.Fatal("start-up was on before Montessori turned it on")
	}
	if err := setAutostart(program, true); err != nil {
		t.Fatal(err)
	}
	if !autostartOn(program) || autostartOn(program+"-other") {
		t.Fatal("start-up doesn't point at the installed Montessori")
	}
	if err := setAutostart(program, false); err != nil || autostartOn(program) {
		t.Fatal("start-up wasn't turned off", err)
	}
	if err := setAutostart(program, false); err != nil {
		t.Fatal("turning start-up off twice failed", err)
	}
}

func TestAppMenuEntryComesAndGoes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "share"))
	program := filepath.Join(home, "My Apps", `Family'"TV`)
	if shortcutOn(program) {
		t.Fatal("the app menu entry was there before Montessori added it")
	}
	if err := setShortcut(program, true); err != nil || !shortcutOn(program) || shortcutOn(program+"-other") {
		t.Fatal("the app menu entry doesn't open the installed Montessori", err)
	}
	if err := setShortcut(program, false); err != nil || shortcutOn(program) {
		t.Fatal("the app menu entry wasn't removed", err)
	}
	if err := setShortcut(program, false); err != nil {
		t.Fatal("removing it twice failed", err)
	}
}

func TestInstallReplacesTheProgram(t *testing.T) {
	dir := t.TempDir()
	from, to := filepath.Join(dir, "download"), filepath.Join(dir, "app", "Montessori")
	os.WriteFile(from, []byte("new"), 0o755)
	if sameContents(from, to) {
		t.Fatal("a missing program matched")
	}
	if err := install(from, to); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(to)
	if err != nil || info.Mode().Perm()&0o100 == 0 || !sameContents(from, to) {
		t.Fatal("the installed program isn't a runnable copy", err)
	}
	os.WriteFile(from, []byte("newer"), 0o755)
	if sameContents(from, to) {
		t.Fatal("a different program matched")
	}
	if err := install(from, to); err != nil || !sameContents(from, to) {
		t.Fatal("the program wasn't replaced", err)
	}
}
