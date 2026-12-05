//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	pGetSystemPowerStatus = kernel32.NewProc("GetSystemPowerStatus")
	xinput14              = syscall.NewLazyDLL("xinput1_4.dll")
	pXInputBattery        = xinput14.NewProc("XInputGetBatteryInformation")
	pXInputState14        = xinput14.NewProc("XInputGetState")
)

// pcBattery reports the PC's battery: ok is false on desktops without one.
func pcBattery() (percent int, charging, ok bool) {
	var st struct {
		ACLine, Flag, Percent, SaverStatus byte
		LifeTime, FullLifeTime             uint32
	}
	if r, _, _ := pGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&st))); r == 0 {
		return 0, false, false
	}
	if st.Flag&128 != 0 || st.Flag == 255 || st.Percent > 100 { // no system battery / unknown
		return 0, false, false
	}
	return int(st.Percent), st.ACLine == 1, true
}

// padBatteries lists connected XInput controllers with their battery level:
// level 0 empty .. 3 full, wired true for cabled pads (no battery to show).
func padBatteries() []PadBattery {
	out := []PadBattery{}
	if pXInputBattery.Find() != nil || pXInputState14.Find() != nil {
		return out
	}
	for i := 0; i < 4; i++ {
		var state [16]byte
		if r, _, _ := pXInputState14.Call(uintptr(i), uintptr(unsafe.Pointer(&state))); r != 0 {
			continue // not connected
		}
		var info struct{ Type, Level byte }
		pXInputBattery.Call(uintptr(i), 0, uintptr(unsafe.Pointer(&info)))
		pb := PadBattery{Slot: i + 1, Level: int(info.Level)}
		switch info.Type {
		case 1: // wired
			pb.Wired = true
		case 0, 0xFF: // disconnected / unknown
			pb.Unknown = true
		}
		out = append(out, pb)
	}
	return out
}
