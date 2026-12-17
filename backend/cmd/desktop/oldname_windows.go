package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// removeOldEntries takes away the Run entry and Start menu shortcut that a
// FamilyTV copy added before the rename to Montessori.
func removeOldEntries() {
	if key, err := openRunKey(); err == nil {
		value, _ := syscall.UTF16PtrFromString("FamilyTV")
		regDeleteValue.Call(uintptr(key), uintptr(unsafe.Pointer(value)))
		syscall.RegCloseKey(key)
	}
	_ = os.Remove(filepath.Join(filepath.Dir(shortcutPath()), "FamilyTV.lnk"))
}
