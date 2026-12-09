//go:build windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	pRegCreateKeyEx = advapi32.NewProc("RegCreateKeyExW")
	pRegSetValueEx  = advapi32.NewProc("RegSetValueExW")
	pRegDeleteValue = advapi32.NewProc("RegDeleteValueW")
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// setAutostart adds or removes Lumen from the programs that start when you
// sign in to Windows (per user, no administrator rights needed).
func setAutostart(on bool) error {
	p, _ := syscall.UTF16PtrFromString(runKey)
	var h uintptr
	if r, _, err := pRegCreateKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(p)), 0, 0, 0, 0x20006, 0, uintptr(unsafe.Pointer(&h)), 0); r != 0 {
		return err
	}
	defer pRegCloseKey.Call(h)
	name, _ := syscall.UTF16PtrFromString("Lumen")
	if !on {
		pRegDeleteValue.Call(h, uintptr(unsafe.Pointer(name)))
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	val, _ := syscall.UTF16FromString(`"` + exe + `" --startup`)
	if r, _, err := pRegSetValueEx.Call(h, uintptr(unsafe.Pointer(name)), 0, 1, uintptr(unsafe.Pointer(&val[0])), uintptr(len(val)*2)); r != 0 {
		return err
	}
	return nil
}
