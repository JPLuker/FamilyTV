package main

import (
	"syscall"
	"unsafe"
)

// On Windows, Montessori starts with the computer through the user's own Run
// list in the registry, the same place most apps use. No administrator
// permission is needed.
const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

var (
	advapi32         = syscall.NewLazyDLL("advapi32.dll")
	regCreateKeyEx   = advapi32.NewProc("RegCreateKeyExW")
	regSetValueEx    = advapi32.NewProc("RegSetValueExW")
	regDeleteValue   = advapi32.NewProc("RegDeleteValueW")
	regQueryValueEx  = advapi32.NewProc("RegQueryValueExW")
	errValueNotFound = syscall.Errno(2)
)

func runCommand(program string) string { return `"` + program + `" --background` }

func openRunKey() (syscall.Handle, error) {
	var key syscall.Handle
	name, _ := syscall.UTF16PtrFromString(runKey)
	const keySetValue, keyQueryValue = 0x0002, 0x0001
	r, _, _ := regCreateKeyEx.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(name)), 0, 0, 0,
		keySetValue|keyQueryValue, 0, uintptr(unsafe.Pointer(&key)), 0)
	if r != 0 {
		return 0, syscall.Errno(r)
	}
	return key, nil
}

func setAutostart(program string, on bool) error {
	key, err := openRunKey()
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key)
	value, _ := syscall.UTF16PtrFromString("Montessori")
	if !on {
		r, _, _ := regDeleteValue.Call(uintptr(key), uintptr(unsafe.Pointer(value)))
		if r != 0 && syscall.Errno(r) != errValueNotFound {
			return syscall.Errno(r)
		}
		return nil
	}
	data, _ := syscall.UTF16FromString(runCommand(program))
	const regSZ = 1
	r, _, _ := regSetValueEx.Call(uintptr(key), uintptr(unsafe.Pointer(value)), 0, regSZ,
		uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)*2))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

func autostartOn(program string) bool {
	key, err := openRunKey()
	if err != nil {
		return false
	}
	defer syscall.RegCloseKey(key)
	value, _ := syscall.UTF16PtrFromString("Montessori")
	buf := make([]uint16, 1024)
	size := uint32(len(buf) * 2)
	var kind uint32
	r, _, _ := regQueryValueEx.Call(uintptr(key), uintptr(unsafe.Pointer(value)), 0, uintptr(unsafe.Pointer(&kind)),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	return r == 0 && syscall.UTF16ToString(buf) == runCommand(program)
}
