//go:build windows

package main

import (
	"errors"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	advapi                    = syscall.NewLazyDLL("advapi32.dll")
	procLookupPrivilegeValueW = advapi.NewProc("LookupPrivilegeValueW")
	procAdjustTokenPrivileges = advapi.NewProc("AdjustTokenPrivileges")
	procSetSuspendState       = syscall.NewLazyDLL("powrprof.dll").NewProc("SetSuspendState")
)

// enableShutdownPrivilege switches on SeShutdownPrivilege for this process;
// Windows requires it before a program may put the PC to sleep.
func enableShutdownPrivilege() error {
	var tok syscall.Token
	p, _ := syscall.GetCurrentProcess()
	if err := syscall.OpenProcessToken(p, syscall.TOKEN_ADJUST_PRIVILEGES|syscall.TOKEN_QUERY, &tok); err != nil {
		return err
	}
	defer tok.Close()
	var tp struct {
		Count uint32
		Luid  struct{ Low, High uint32 }
		Attr  uint32
	}
	name, _ := syscall.UTF16PtrFromString("SeShutdownPrivilege")
	if r, _, err := procLookupPrivilegeValueW.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&tp.Luid))); r == 0 {
		return err
	}
	tp.Count, tp.Attr = 1, 2 // SE_PRIVILEGE_ENABLED
	if r, _, err := procAdjustTokenPrivileges.Call(uintptr(tok), 0, uintptr(unsafe.Pointer(&tp)), 0, 0, 0); r == 0 {
		return err
	}
	return nil
}

// powerAction turns off, restarts or sleeps the PC.
func powerAction(action string) error {
	switch action {
	case "shutdown", "restart":
		flag := "/s"
		if action == "restart" {
			flag = "/r"
		}
		cmd := exec.Command("shutdown.exe", flag, "/t", "0")
		hideWindow(cmd)
		if err := cmd.Run(); err != nil {
			return errors.New("Windows did not allow it: " + err.Error())
		}
		return nil
	case "sleep":
		enableShutdownPrivilege()
		if r, _, err := procSetSuspendState.Call(0, 0, 0); r == 0 {
			return errors.New("Windows did not allow sleep: " + err.Error())
		}
		return nil
	}
	return errors.New("unknown power action")
}
