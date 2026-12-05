//go:build windows

package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

// Reads the PC's hardware from the registry and Windows APIs (no PowerShell,
// no WMI): processor, graphics cards with their memory, RAM and the display.

var (
	pRegQueryValueEx     = advapi32.NewProc("RegQueryValueExW")
	pRegEnumKeyEx        = advapi32.NewProc("RegEnumKeyExW")
	pGlobalMemoryStatus  = kernel32.NewProc("GlobalMemoryStatusEx")
	pEnumDisplaySettings = user32.NewProc("EnumDisplaySettingsW")
)

const hkeyLocalMachine = 0x80000002

func regOpen(root uintptr, path string) (uintptr, bool) {
	p, _ := syscall.UTF16PtrFromString(path)
	var h uintptr
	r, _, _ := pRegOpenKeyEx.Call(root, uintptr(unsafe.Pointer(p)), 0, 0x20019, uintptr(unsafe.Pointer(&h)))
	return h, r == 0
}

// regValue returns a registry value as raw bytes plus its type.
func regValue(h uintptr, name string) ([]byte, uint32, bool) {
	n, _ := syscall.UTF16PtrFromString(name)
	var typ, size uint32
	if r, _, _ := pRegQueryValueEx.Call(h, uintptr(unsafe.Pointer(n)), 0, uintptr(unsafe.Pointer(&typ)), 0, uintptr(unsafe.Pointer(&size))); r != 0 || size == 0 || size > 1<<16 {
		return nil, 0, false
	}
	buf := make([]byte, size)
	if r, _, _ := pRegQueryValueEx.Call(h, uintptr(unsafe.Pointer(n)), 0, uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); r != 0 {
		return nil, 0, false
	}
	return buf[:size], typ, true
}

func regString(h uintptr, name string) string {
	b, typ, ok := regValue(h, name)
	if !ok || (typ != 1 && typ != 2 && typ != 7) || len(b) < 2 {
		return ""
	}
	u := unsafe.Slice((*uint16)(unsafe.Pointer(&b[0])), len(b)/2)
	return strings.TrimSpace(syscall.UTF16ToString(u))
}

func regNumber(h uintptr, name string) uint64 {
	b, _, ok := regValue(h, name)
	if !ok {
		return 0
	}
	var v uint64
	for i := 0; i < len(b) && i < 8; i++ {
		v |= uint64(b[i]) << (8 * i)
	}
	return v
}

type memStatus struct {
	Length            uint32
	MemoryLoad        uint32
	TotalPhys         uint64
	AvailPhys         uint64
	TotalPageFile     uint64
	AvailPageFile     uint64
	TotalVirtual      uint64
	AvailVirtual      uint64
	AvailExtendedVirt uint64
}

type devMode struct {
	DeviceName       [32]uint16
	SpecVersion      uint16
	DriverVersion    uint16
	Size             uint16
	DriverExtra      uint16
	Fields           uint32
	Union1           [16]byte
	Color            int16
	Duplex           int16
	YResolution      int16
	TTOption         int16
	Collate          int16
	FormName         [32]uint16
	LogPixels        uint16
	BitsPerPel       uint32
	PelsWidth        uint32
	PelsHeight       uint32
	DisplayFlags     uint32
	DisplayFrequency uint32
	ICM              [8]uint32
}

func detectSpecs() PCSpecs {
	s := PCSpecs{Threads: runtime.NumCPU()}
	if h, ok := regOpen(hkeyLocalMachine, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`); ok {
		s.CPU = strings.Join(strings.Fields(regString(h, "ProcessorNameString")), " ")
		pRegCloseKey.Call(h)
	}
	ms := memStatus{}
	ms.Length = uint32(unsafe.Sizeof(ms))
	if r, _, _ := pGlobalMemoryStatus.Call(uintptr(unsafe.Pointer(&ms))); r != 0 {
		s.RAMGB = int((ms.TotalPhys + 512<<20) >> 30)
	}
	// Display adapters live under this device class.
	const class = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`
	if root, ok := regOpen(hkeyLocalMachine, class); ok {
		for i := 0; i < 16; i++ {
			name := make([]uint16, 64)
			n := uint32(len(name))
			if r, _, _ := pRegEnumKeyEx.Call(root, uintptr(i), uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&n)), 0, 0, 0, 0); r != 0 {
				break
			}
			sub := syscall.UTF16ToString(name[:n])
			if len(sub) != 4 {
				continue
			}
			h, ok := regOpen(hkeyLocalMachine, class+`\`+sub)
			if !ok {
				continue
			}
			desc := regString(h, "DriverDesc")
			vram := regNumber(h, "HardwareInformation.qwMemorySize")
			if vram == 0 {
				vram = regNumber(h, "HardwareInformation.MemorySize")
			}
			pRegCloseKey.Call(h)
			l := strings.ToLower(desc)
			if desc == "" || strings.Contains(l, "basic display") || strings.Contains(l, "remote") || strings.Contains(l, "virtual") || strings.Contains(l, "parsec") || strings.Contains(l, "indirect") {
				continue
			}
			s.GPUs = append(s.GPUs, GPU{Name: desc, VRAMGB: float64(vram) / (1 << 30)})
		}
		pRegCloseKey.Call(root)
	}
	dm := devMode{}
	dm.Size = uint16(unsafe.Sizeof(dm))
	if r, _, _ := pEnumDisplaySettings.Call(0, ^uintptr(0), uintptr(unsafe.Pointer(&dm))); r != 0 { // ENUM_CURRENT_SETTINGS
		s.ScreenW, s.ScreenH, s.RefreshHz = int(dm.PelsWidth), int(dm.PelsHeight), int(dm.DisplayFrequency)
	}
	if s.ScreenW == 0 {
		w, _, _ := pGetSystemMetrics.Call(0)
		h, _, _ := pGetSystemMetrics.Call(1)
		s.ScreenW, s.ScreenH = int(w), int(h)
	}
	s.OS = fmt.Sprintf("Windows (%s)", runtime.GOARCH)
	return s
}
