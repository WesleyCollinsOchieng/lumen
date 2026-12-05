//go:build windows

package main

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pRegisterHotKey      = user32.NewProc("RegisterHotKey")
	pGetMessage          = user32.NewProc("GetMessageW")
	pMessageBox          = user32.NewProc("MessageBoxW")
	pGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	pGetWindowThreadPid  = user32.NewProc("GetWindowThreadProcessId")
	pEnumWindows         = user32.NewProc("EnumWindows")
	pGetWindowText       = user32.NewProc("GetWindowTextW")
	pIsWindowVisible     = user32.NewProc("IsWindowVisible")
	pIsWindow            = user32.NewProc("IsWindow")
	pIsIconic            = user32.NewProc("IsIconic")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pBringWindowToTop    = user32.NewProc("BringWindowToTop")
	pPostMessage         = user32.NewProc("PostMessageW")
	pKeybdEvent          = user32.NewProc("keybd_event")
	pAllowSetForeground  = user32.NewProc("AllowSetForegroundWindow")

	versionDLL       = syscall.NewLazyDLL("version.dll")
	pFileVerInfoSize = versionDLL.NewProc("GetFileVersionInfoSizeW")
	pFileVerInfo     = versionDLL.NewProc("GetFileVersionInfoW")
	pVerQueryValue   = versionDLL.NewProc("VerQueryValueW")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pGetDIBits              = gdi32.NewProc("GetDIBits")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")

	pBeep             = kernel32.NewProc("Beep")
	pOpenProcess      = kernel32.NewProc("OpenProcess")
	pCloseHandle      = kernel32.NewProc("CloseHandle")
	pQueryImageName   = kernel32.NewProc("QueryFullProcessImageNameW")
	pGetLogicalDrives = kernel32.NewProc("GetLogicalDrives")
	pGetProcAddress   = kernel32.NewProc("GetProcAddress")
)

func platformInit() {
	pSetProcessDPIAware.Call() // capture real pixels on scaled displays
}

func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	pMessageBox.Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}

func beep(freq int) { pBeep.Call(uintptr(freq), 70) }

func listDrives() []string {
	mask, _, _ := pGetLogicalDrives.Call()
	var out []string
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			out = append(out, string(rune('A'+i))+`:\`)
		}
	}
	return out
}

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

// shellStart opens a file the way double-clicking it in Explorer would.
func shellStart(path, args string) *exec.Cmd {
	shell := os.Getenv("ComSpec")
	if shell == "" {
		shell = "cmd.exe"
	}
	cmd := exec.Command(shell)
	line := `cmd /c start "" /wait "` + path + `"`
	if args != "" {
		line += " " + args
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000, CmdLine: line}
	return cmd
}

func reveal(path string) {
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	cmd.Start()
}

func openDefault(url string) error {
	return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}

type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}

// takeScreenshot grabs the primary display with GDI and saves a lossless PNG.
func takeScreenshot(file string) error {
	w, _, _ := pGetSystemMetrics.Call(0)
	h, _, _ := pGetSystemMetrics.Call(1)
	if w == 0 || h == 0 {
		return errors.New("could not read the screen size")
	}
	screen, _, _ := pGetDC.Call(0)
	if screen == 0 {
		return errors.New("could not access the screen")
	}
	defer pReleaseDC.Call(0, screen)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	if mem == 0 {
		return errors.New("could not create a capture surface")
	}
	defer pDeleteDC.Call(mem)
	bmp, _, _ := pCreateCompatibleBitmap.Call(screen, w, h)
	if bmp == 0 {
		return errors.New("could not create a capture bitmap")
	}
	defer pDeleteObject.Call(bmp)

	old, _, _ := pSelectObject.Call(mem, bmp)
	ok, _, _ := pBitBlt.Call(mem, 0, 0, w, h, screen, 0, 0, 0x00CC0020|0x40000000) // SRCCOPY|CAPTUREBLT
	pSelectObject.Call(mem, old)
	if ok == 0 {
		return errors.New("the screen could not be copied")
	}

	hdr := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	pix := make([]byte, int(w)*int(h)*4)
	n, _, _ := pGetDIBits.Call(mem, bmp, 0, h, uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&hdr)), 0)
	if n == 0 {
		return errors.New("the screen pixels could not be read")
	}
	for i := 0; i < len(pix); i += 4 { // BGRx -> RGBA
		pix[i], pix[i+2], pix[i+3] = pix[i+2], pix[i], 255
	}
	img := &image.NRGBA{Pix: pix, Stride: int(w) * 4, Rect: image.Rect(0, 0, int(w), int(h))}
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return enc.Encode(f, img)
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

// startHotkeys registers system-wide shortcuts that work while a game has focus.
func startHotkeys(cb func(id int)) {
	go func() {
		runtime.LockOSThread()
		const modControl, modNoRepeat = 0x0002, 0x4000
		pRegisterHotKey.Call(0, 1, modControl|modNoRepeat, 0x7A) // Ctrl+F11
		pRegisterHotKey.Call(0, 2, modControl|modNoRepeat, 0x7B) // Ctrl+F12
		pRegisterHotKey.Call(0, 3, modControl|modNoRepeat, 0x79) // Ctrl+F10
		var m winMsg
		for {
			r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if m.Message == 0x0312 { // WM_HOTKEY
				go cb(int(m.WParam))
			}
		}
	}()
}

// killTree ends a process together with every child it started, so no
// orphaned browser process can keep playing audio after Lumen closes.
func killTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	k := exec.Command("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid), "/T", "/F")
	hideWindow(k)
	if k.Run() != nil {
		cmd.Process.Kill()
	}
}

func foregroundPid() int {
	hwnd, _, _ := pGetForegroundWindow.Call()
	if hwnd == 0 {
		return 0
	}
	var pid uint32
	pGetWindowThreadPid.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return int(pid)
}

func processName(pid int) string {
	p := processPath(pid)
	if p == "" {
		return ""
	}
	return strings.ToLower(filepath.Base(p))
}

// processPath returns the full path of a process's program, or "".
func processPath(pid int) string {
	if pid == 0 {
		return ""
	}
	h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if h == 0 {
		return ""
	}
	defer pCloseHandle.Call(h)
	buf := make([]uint16, 520)
	n := uint32(len(buf))
	if r, _, _ := pQueryImageName.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n))); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func isBrowserProcess(pid int) bool {
	switch processName(pid) {
	case "msedge.exe", "chrome.exe", "brave.exe", "firefox.exe", "chromium.exe":
		return true
	}
	return false
}

type xinputState struct {
	Packet         uint32
	Buttons        uint16
	LT, RT         uint8
	LX, LY, RX, RY int16
}

// startGamepad reads XInput controllers (Xbox pads and anything that presents
// itself as one) natively and reports navigation presses. windowPid returns the
// process that owns the Lumen window, or 0 when that is not known; presses are
// only reported while that window is in front, so a game never drives Lumen.
func startGamepad(windowPid func() int, capture func() bool, emit func(key string, focused bool)) {
	var get *syscall.LazyProc
	var getEx uintptr // XInputGetStateEx (ordinal 100) also reports the Guide button
	for _, name := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
		dll := syscall.NewLazyDLL(name)
		if dll.Load() == nil {
			if p := dll.NewProc("XInputGetState"); p.Find() == nil {
				get = p
				getEx, _, _ = pGetProcAddress.Call(dll.Handle(), 100)
				break
			}
		}
	}
	if get == nil {
		return
	}
	read := func(pad int, st *xinputState) bool {
		if getEx != 0 {
			r, _, _ := syscall.SyscallN(getEx, uintptr(pad), uintptr(unsafe.Pointer(st)))
			return r == 0
		}
		r, _, _ := get.Call(uintptr(pad), uintptr(unsafe.Pointer(st)))
		return r == 0
	}
	go func() {
		type hold struct {
			down bool
			next time.Time
		}
		held := map[string]*hold{}
		pad, prime, combo := -1, true, false
		lastPid, lastIsBrowser := 0, false
		for {
			if pad < 0 {
				var st xinputState
				for i := 0; i < 4 && pad < 0; i++ {
					if read(i, &st) {
						pad = i
					}
				}
				if pad < 0 {
					time.Sleep(1500 * time.Millisecond)
					continue
				}
				prime = true
			}
			var st xinputState
			if !read(pad, &st) {
				pad = -1
				continue
			}
			b := st.Buttons
			// Guide button, or View + Menu held together, opens the game overlay.
			on := b&0x0400 != 0 || b&0x0030 == 0x0030
			if on && !combo {
				emit("Overlay", true)
			}
			combo = on

			// sure: the window in front is Lumen's. maybe: it is some browser
			// window, so the interface itself decides whether it has focus.
			fpid := foregroundPid()
			sure := fpid != 0 && fpid == windowPid()
			if capture() { // the in-game overlay is open: it gets the buttons
				sure = true
			}
			if !sure {
				if fpid != lastPid {
					lastPid, lastIsBrowser = fpid, isBrowserProcess(fpid)
				}
				if !lastIsBrowser {
					prime = true // another window (a game) is in front
					time.Sleep(33 * time.Millisecond)
					continue
				}
			}
			const dead = 16000
			want := map[string]bool{
				"ArrowUp":    b&0x0001 != 0 || st.LY > dead,
				"ArrowDown":  b&0x0002 != 0 || st.LY < -dead,
				"ArrowLeft":  b&0x0004 != 0 || st.LX < -dead,
				"ArrowRight": b&0x0008 != 0 || st.LX > dead,
				"Settings":   b&0x0010 != 0 && b&0x0020 == 0,
				"Tab":        b&0x0300 != 0,
				"Enter":      b&0x1000 != 0,
				"Escape":     b&0x2000 != 0,
				"o":          b&0x8000 != 0,
			}
			now := time.Now()
			for k, on := range want {
				h := held[k]
				if h == nil {
					h = &hold{}
					held[k] = h
				}
				switch {
				case !on:
					h.down = false
				case prime: // already held when we started looking: ignore until released
					h.down = true
					h.next = now.Add(time.Hour)
				case !h.down:
					h.down = true
					h.next = now.Add(380 * time.Millisecond)
					emit(k, sure)
				case len(k) > 5 && k[:5] == "Arrow" && now.After(h.next):
					h.next = now.Add(110 * time.Millisecond)
					emit(k, sure)
				}
			}
			prime = false
			time.Sleep(16 * time.Millisecond)
		}
	}()
}

// ---------------------------------------------------------------- windows

func foregroundWindow() uintptr {
	h, _, _ := pGetForegroundWindow.Call()
	return h
}

func windowPid(h uintptr) int {
	var pid uint32
	pGetWindowThreadPid.Call(h, uintptr(unsafe.Pointer(&pid)))
	return int(pid)
}

func windowTitle(h uintptr) string {
	buf := make([]uint16, 256)
	n, _, _ := pGetWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:n])
}

func isWindow(h uintptr) bool {
	r, _, _ := pIsWindow.Call(h)
	return h != 0 && r != 0
}

var (
	enumMu    sync.Mutex
	enumTitle string
	enumFound uintptr
	enumCB    = syscall.NewCallback(func(h, _ uintptr) uintptr {
		if v, _, _ := pIsWindowVisible.Call(h); v != 0 && windowTitle(h) == enumTitle {
			enumFound = h
			return 0
		}
		return 1
	})
)

// findWindowByTitle returns a visible top-level window with exactly this title.
func findWindowByTitle(title string) uintptr {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumTitle, enumFound = title, 0
	pEnumWindows.Call(enumCB, 0)
	return enumFound
}

// focusWindow brings a window to the front, restoring it if minimised.
func focusWindow(h uintptr) {
	if !isWindow(h) {
		return
	}
	if r, _, _ := pIsIconic.Call(h); r != 0 {
		pShowWindow.Call(h, 9) // SW_RESTORE
	}
	// Tapping Alt lets this process take the foreground from another app.
	pKeybdEvent.Call(0x12, 0, 0, 0)
	pKeybdEvent.Call(0x12, 0, 2, 0)
	pSetForegroundWindow.Call(h)
	pBringWindowToTop.Call(h)
}

func minimizeWindow(h uintptr) { pShowWindow.Call(h, 6) } // SW_MINIMIZE

func closeWindow(h uintptr) { pPostMessage.Call(h, 0x0010, 0, 0) } // WM_CLOSE

func allowForeground() { pAllowSetForeground.Call(^uintptr(0)) } // ASFW_ANY

func killPid(pid int) {
	if pid <= 0 || pid == os.Getpid() {
		return
	}
	k := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F")
	hideWindow(k)
	k.Run()
}

// productName reads the product name stored inside an .exe, which is often
// the game's real title even when the file or folder name is not.
func productName(path string) string {
	if !strings.EqualFold(filepath.Ext(path), ".exe") {
		return ""
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	n, _, _ := pFileVerInfoSize.Call(uintptr(unsafe.Pointer(p)), 0)
	if n == 0 || n > 4<<20 {
		return ""
	}
	buf := make([]byte, n)
	if r, _, _ := pFileVerInfo.Call(uintptr(unsafe.Pointer(p)), 0, n, uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
		return ""
	}
	langs := []string{"040904b0", "040904e4", "000004b0"}
	var tr *[2]uint16
	var tl uint32
	sub, _ := syscall.UTF16PtrFromString(`\VarFileInfo\Translation`)
	if r, _, _ := pVerQueryValue.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(sub)), uintptr(unsafe.Pointer(&tr)), uintptr(unsafe.Pointer(&tl))); r != 0 && tl >= 4 && tr != nil {
		langs = append([]string{fmt.Sprintf("%04x%04x", tr[0], tr[1])}, langs...)
	}
	for _, lang := range langs {
		for _, key := range []string{"ProductName", "FileDescription"} {
			q, _ := syscall.UTF16PtrFromString(`\StringFileInfo\` + lang + `\` + key)
			var v *uint16
			var vl uint32
			if r, _, _ := pVerQueryValue.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(q)), uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&vl))); r == 0 || v == nil || vl < 2 {
				continue
			}
			name := strings.TrimSpace(syscall.UTF16ToString(unsafe.Slice(v, vl)))
			if usefulProductName(name) {
				return name
			}
		}
	}
	return ""
}

var (
	shell32       = syscall.NewLazyDLL("shell32.dll")
	pShellExecute = shell32.NewProc("ShellExecuteW")
	advapi32      = syscall.NewLazyDLL("advapi32.dll")
	pRegOpenKeyEx = advapi32.NewProc("RegOpenKeyExW")
	pRegCloseKey  = advapi32.NewProc("RegCloseKey")
	matchMu       sync.Mutex
	matchFn       func(string) bool
	matchFound    uintptr
	matchCB       = syscall.NewCallback(func(h, _ uintptr) uintptr {
		if v, _, _ := pIsWindowVisible.Call(h); v != 0 && matchFn(windowTitle(h)) {
			matchFound = h
			return 0
		}
		return 1
	})
)

// findWindowMatching returns a visible top-level window whose title matches.
func findWindowMatching(fn func(string) bool) uintptr {
	matchMu.Lock()
	defer matchMu.Unlock()
	matchFn, matchFound = fn, 0
	pEnumWindows.Call(matchCB, 0)
	return matchFound
}

// runElevated starts a program with administrator rights (Windows asks first).
func runElevated(exe, args string) error {
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	params, _ := syscall.UTF16PtrFromString(args)
	r, _, _ := pShellExecute.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), uintptr(unsafe.Pointer(params)), 0, 0)
	if r <= 32 {
		return fmt.Errorf("Windows did not allow it (code %d)", r)
	}
	return nil
}

// protocolRegistered reports whether an app handles links like name://.
func protocolRegistered(name string) bool {
	k, _ := syscall.UTF16PtrFromString(name)
	var h uintptr
	if r, _, _ := pRegOpenKeyEx.Call(0x80000000, uintptr(unsafe.Pointer(k)), 0, 0x20019, uintptr(unsafe.Pointer(&h))); r != 0 {
		return false
	}
	pRegCloseKey.Call(h)
	return true
}

// closeStrayUI closes Lumen interface windows left open by an earlier run:
// app-mode browser windows titled exactly "Lumen". Edge hands a new window to
// a browser that is already running, so Lumen cannot always close it itself.
func closeStrayUI() int {
	n := 0
	cb := syscall.NewCallback(func(h, _ uintptr) uintptr {
		if v, _, _ := pIsWindowVisible.Call(h); v == 0 || windowTitle(h) != "Lumen" {
			return 1
		}
		switch processName(windowPid(h)) {
		case "msedge.exe", "chrome.exe", "brave.exe":
			pPostMessage.Call(h, 0x10, 0, 0) // WM_CLOSE
			n++
		}
		return 1
	})
	pEnumWindows.Call(cb, 0)
	return n
}

// pidsWithWindowsIn returns processes with a visible window whose program is
// inside dir (other than ours).
func pidsWithWindowsIn(dir string) []int {
	seen := map[int]bool{}
	var out []int
	cb := syscall.NewCallback(func(h, _ uintptr) uintptr {
		if v, _, _ := pIsWindowVisible.Call(h); v == 0 {
			return 1
		}
		pid := windowPid(h)
		if pid == 0 || pid == os.Getpid() || seen[pid] {
			return 1
		}
		seen[pid] = true
		if p := processPath(pid); p != "" && inFolder(p, dir) {
			out = append(out, pid)
		}
		return 1
	})
	pEnumWindows.Call(cb, 0)
	return out
}

var (
	pCreateMutex  = kernel32.NewProc("CreateMutexW")
	instanceMutex uintptr
)

// instanceLock claims Lumen's single-instance marker (a named mutex that
// exists while a Lumen process holds it open), waiting up to d for another
// copy to end. Windows removes the marker when the last holder exits.
func instanceLock(d time.Duration) bool {
	if instanceMutex != 0 {
		return true
	}
	name, _ := syscall.UTF16PtrFromString(`Local\Lumen-SingleInstance`)
	end := time.Now().Add(d)
	for {
		h, _, e := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
		if h == 0 {
			return true // cannot tell; carry on as before
		}
		if e != syscall.Errno(183) { // not ERROR_ALREADY_EXISTS: we are the only one
			instanceMutex = h
			return true
		}
		syscall.CloseHandle(syscall.Handle(h))
		if !time.Now().Before(end) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}
