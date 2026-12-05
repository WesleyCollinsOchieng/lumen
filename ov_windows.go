//go:build windows

package main

import (
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

// The native in-game overlay window: always on top, never takes focus from
// the game (so nothing minimises), drawn with per-pixel transparency.
// While it is open, the arrow keys, Enter and Esc are captured for it.

var (
	pRegisterHotKeyOv = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	pGetTextExtentOv  = gdi32.NewProc("GetTextExtentPoint32W")

	ovOnce    sync.Once
	ovCmds    = make(chan func(), 16)
	ovShown   atomic.Bool
	ovHwnd    uintptr
	ovLay     ovLayout
	ovLayMu   sync.Mutex
	ovHandler func(kind string, index int) // set by the app: "key:<name>", "hover", "click"
	ovProc    = syscall.NewCallback(ovWndProc)
)

var ovKeys = map[uintptr]string{0x25: "ArrowLeft", 0x27: "ArrowRight", 0x26: "ArrowUp", 0x28: "ArrowDown", 0x0D: "Enter", 0x1B: "Escape"}

func ovSupported() bool { return true }
func ovVisible() bool   { return ovShown.Load() }

func ovRun(f func()) {
	ovOnce.Do(func() { go ovLoop() })
	ovCmds <- f
}

// ovShow shows (or redraws) the overlay on the monitor of the anchor window.
func ovShow(st OverlayState, anchor uintptr) {
	ovRun(func() {
		ovRender(st, anchor)
		if !ovShown.Load() {
			pShowWindow.Call(ovHwnd, 4) // SW_SHOWNOACTIVATE
			pSetWindowPos.Call(ovHwnd, ^uintptr(0), 0, 0, 0, 0, 0x13)
			for vk := range ovKeys {
				pRegisterHotKeyOv.Call(0, 300+vk, 0x4000, vk) // MOD_NOREPEAT
			}
			ovShown.Store(true)
		}
	})
}

func ovHide() {
	ovRun(func() {
		if ovShown.Load() {
			pShowWindow.Call(ovHwnd, 0)
			for vk := range ovKeys {
				pUnregisterHotKey.Call(0, 300+vk)
			}
			ovShown.Store(false)
		}
	})
}

func ovLoop() {
	runtime.LockOSThread()
	defer func() {
		if r := recover(); r != nil {
			logf("PANIC in overlay window: %v", r)
		}
	}()
	inst, _, _ := pGetModuleHandle.Call(0)
	cls, _ := syscall.UTF16PtrFromString("LumenGameOverlay")
	wc := wndClassEx{WndProc: ovProc, Instance: inst, ClassName: cls}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	const exStyle = 0x80000 | 0x8 | 0x80 | 0x8000000 // layered, topmost, tool window, no activate
	ovHwnd, _, _ = pCreateWindowEx.Call(exStyle, uintptr(unsafe.Pointer(cls)), 0, 0x80000000, 0, 0, 1, 1, 0, 0, inst, 0)
	if ovHwnd == 0 {
		return
	}
	pSetDisplayAffinity.Call(ovHwnd, 0x11) // never appears in screenshots or recordings
	pSetTimer.Call(ovHwnd, 1, 30, 0)
	var m winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		switch m.Message {
		case 0x0113: // WM_TIMER: run queued commands
			for done := false; !done; {
				select {
				case f := <-ovCmds:
					f()
				default:
					done = true
				}
			}
			continue
		case 0x0312: // WM_HOTKEY
			if name, ok := ovKeys[m.WParam-300]; ok && ovHandler != nil {
				go ovHandler("key:"+name, -1)
			}
			continue
		}
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func ovWndProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case 0x0021: // WM_MOUSEACTIVATE: clicking must not take focus from the game
		return 3 // MA_NOACTIVATE
	case 0x0200, 0x0202: // WM_MOUSEMOVE, WM_LBUTTONUP
		x, y := float64(int16(lp&0xffff)), float64(int16((lp>>16)&0xffff))
		ovLayMu.Lock()
		hit := -1
		for i, r := range ovLay.Buttons {
			if r.has(x, y) {
				hit = i
			}
		}
		ovLayMu.Unlock()
		if hit >= 0 && ovHandler != nil {
			kind := "hover"
			if msg == 0x0202 {
				kind = "click"
			}
			go ovHandler(kind, hit)
		}
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

func ovRender(st OverlayState, anchor uintptr) {
	mon, _, _ := pMonitorFromWindow.Call(anchor, 1)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	if r, _, _ := pGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		w, _, _ := pGetSystemMetrics.Call(0)
		h, _, _ := pGetSystemMetrics.Call(1)
		mi.Monitor = rect{0, 0, int32(w), int32(h)}
	}
	sw, sh := int(mi.Monitor.Right-mi.Monitor.Left), int(mi.Monitor.Bottom-mi.Monitor.Top)
	L := layoutOverlay(st, sw, sh)
	ovLayMu.Lock()
	ovLay = L
	ovLayMu.Unlock()

	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	defer pDeleteDC.Call(mem)
	hdr := bitmapInfoHeader{Size: 40, Width: int32(L.W), Height: -int32(L.H), Planes: 1, BitCount: 32}
	var bits unsafe.Pointer
	dib, _, _ := pCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&hdr)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if dib == 0 || bits == nil {
		return
	}
	defer pDeleteObject.Call(dib)
	oldBmp, _, _ := pSelectObject.Call(mem, dib)
	defer pSelectObject.Call(mem, oldBmp)
	pSetBkMode.Call(mem, 1)

	// Text first, as a grey mask (brightness = opacity).
	fonts := map[[2]int]uintptr{}
	defer func() {
		for _, f := range fonts {
			pDeleteObject.Call(f)
		}
	}()
	for _, t := range L.Texts {
		if t.Text == "" {
			continue
		}
		key := [2]int{int(t.Size), map[bool]int{true: 1, false: 0}[t.Bold]}
		f, ok := fonts[key]
		if !ok {
			face := "Segoe UI"
			weight := 400
			if t.Bold {
				face, weight = "Segoe UI Semibold", 600
			}
			fp, _ := syscall.UTF16PtrFromString(face)
			f, _, _ = pCreateFont.Call(uintptr(-int32(t.Size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(fp)))
			fonts[key] = f
		}
		pSelectObject.Call(mem, f)
		s, _ := syscall.UTF16FromString(t.Text)
		var sz size
		pGetTextExtentOv.Call(mem, uintptr(unsafe.Pointer(&s[0])), uintptr(len(s)-1), uintptr(unsafe.Pointer(&sz)))
		x := t.X
		switch t.Align {
		case 1:
			x -= float64(sz.CX) / 2
		case 2:
			x -= float64(sz.CX)
		}
		g := uintptr(t.Gray)
		pSetTextColor.Call(mem, g|g<<8|g<<16)
		pTextOut.Call(mem, uintptr(int(x)), uintptr(int(t.Y)), uintptr(unsafe.Pointer(&s[0])), uintptr(len(s)-1))
	}
	pGdiFlush.Call()
	composeOverlay(unsafe.Slice((*byte)(bits), L.W*L.H*4), L, st)

	dst := point{mi.Monitor.Left + int32((sw-L.W)/2), mi.Monitor.Bottom - int32(L.H) - int32(2*L.U)}
	sz := size{int32(L.W), int32(L.H)}
	src := point{}
	bf := blendFunc{0, 0, 255, 1}
	pUpdateLayeredWindow.Call(ovHwnd, screen, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&sz)), mem, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), 2)
}
