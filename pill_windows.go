//go:build windows

package main

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// The FPS pill: a tiny click-through window that stays on top of the game.
// It is drawn with per-pixel transparency, so the pill has smooth round ends.

var (
	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pSetTimer            = user32.NewProc("SetTimer")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pMonitorFromWindow   = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfo      = user32.NewProc("GetMonitorInfoW")
	pSetDisplayAffinity  = user32.NewProc("SetWindowDisplayAffinity")
	pGetModuleHandle     = kernel32.NewProc("GetModuleHandleW")

	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pCreateFont         = gdi32.NewProc("CreateFontW")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkMode          = gdi32.NewProc("SetBkMode")
	pTextOut            = gdi32.NewProc("TextOutW")
	pGetTextExtentPoint = gdi32.NewProc("GetTextExtentPoint32W")
	pGdiFlush           = gdi32.NewProc("GdiFlush")
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type rect struct{ Left, Top, Right, Bottom int32 }
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}
type point struct{ X, Y int32 }
type size struct{ CX, CY int32 }
type blendFunc struct{ Op, Flags, Alpha, Format byte }

type pillState struct {
	text    string
	badge   string // e.g. "FG 2x", drawn as a coloured capsule
	visible bool
	pos     string
	anchor  uintptr
}

var (
	pillMu   sync.Mutex
	pillWant pillState
	pillOnce sync.Once
)

// setPill changes what the FPS pill shows. Safe to call from any goroutine.
func setPill(text, badge string, visible bool, pos string, anchor uintptr) {
	if !visible {
		pillMu.Lock()
		pillWant.visible = false
		pillMu.Unlock()
		return
	}
	pillOnce.Do(func() { safeGo("pill", pillLoop) })
	pillMu.Lock()
	pillWant = pillState{text, badge, visible, pos, anchor}
	pillMu.Unlock()
}

func pillLoop() {
	runtime.LockOSThread()
	inst, _, _ := pGetModuleHandle.Call(0)
	cls, _ := syscall.UTF16PtrFromString("LumenFPSPill")
	wc := wndClassEx{WndProc: pDefWindowProc.Addr(), Instance: inst, ClassName: cls}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	const exStyle = 0x80000 | 0x20 | 0x8 | 0x80 | 0x8000000 // layered, click-through, topmost, tool window, no activate
	hwnd, _, _ := pCreateWindowEx.Call(exStyle, uintptr(unsafe.Pointer(cls)), 0, 0x80000000, 0, 0, 1, 1, 0, 0, inst, 0)
	if hwnd == 0 {
		return
	}
	pSetDisplayAffinity.Call(hwnd, 0x11) // keep the pill out of screenshots and recordings
	pSetTimer.Call(hwnd, 1, 250, 0)
	var cur pillState
	shown, ticks := false, 0
	var m winMsg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if m.Message == 0x0113 { // WM_TIMER
			pillMu.Lock()
			want := pillWant
			pillMu.Unlock()
			switch {
			case !want.visible && shown:
				pShowWindow.Call(hwnd, 0)
				shown = false
			case want.visible:
				if want != cur || !shown {
					drawPill(hwnd, want)
					cur = want
				}
				if !shown {
					pShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
					shown = true
				}
				if ticks++; ticks%8 == 0 { // games sometimes push themselves on top
					pSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, 0x13)
				}
			}
			continue
		}
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func drawPill(hwnd uintptr, st pillState) {
	mon, _, _ := pMonitorFromWindow.Call(st.anchor, 1)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	if r, _, _ := pGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		w, _, _ := pGetSystemMetrics.Call(0)
		h, _, _ := pGetSystemMetrics.Call(1)
		mi.Monitor = rect{0, 0, int32(w), int32(h)}
	}
	sw, sh := int(mi.Monitor.Right-mi.Monitor.Left), int(mi.Monitor.Bottom-mi.Monitor.Top)
	H := sh * 33 / 1000
	if H < 26 {
		H = 26
	}

	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	mem, _, _ := pCreateCompatibleDC.Call(screen)
	defer pDeleteDC.Call(mem)
	face, _ := syscall.UTF16PtrFromString("Segoe UI Semibold")
	font, _, _ := pCreateFont.Call(uintptr(-int32(H*50/100)), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(face)))
	defer pDeleteObject.Call(font)
	oldFont, _, _ := pSelectObject.Call(mem, font)
	defer pSelectObject.Call(mem, oldFont)

	num, _ := syscall.UTF16FromString(st.text)
	lbl, _ := syscall.UTF16FromString(" FPS")
	var s1, s2 size
	pGetTextExtentPoint.Call(mem, uintptr(unsafe.Pointer(&num[0])), uintptr(len(num)-1), uintptr(unsafe.Pointer(&s1)))
	pGetTextExtentPoint.Call(mem, uintptr(unsafe.Pointer(&lbl[0])), uintptr(len(lbl)-1), uintptr(unsafe.Pointer(&s2)))
	pad, dot, gap := H*46/100, H*26/100, H*24/100
	W := pad + dot + gap + int(s1.CX+s2.CX) + pad
	var bdg []uint16
	var s3 size
	bx0, bx1, bpad := 0, 0, H*30/100
	if st.badge != "" {
		bdg, _ = syscall.UTF16FromString(st.badge)
		pGetTextExtentPoint.Call(mem, uintptr(unsafe.Pointer(&bdg[0])), uintptr(len(bdg)-1), uintptr(unsafe.Pointer(&s3)))
		bx0 = W - pad + gap
		bx1 = bx0 + bpad + int(s3.CX) + bpad
		W = bx1 + H*14/100 + pad/2
	}

	hdr := bitmapInfoHeader{Size: 40, Width: int32(W), Height: -int32(H), Planes: 1, BitCount: 32}
	var bits unsafe.Pointer
	dib, _, _ := pCreateDIBSection.Call(mem, uintptr(unsafe.Pointer(&hdr)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if dib == 0 || bits == nil {
		return
	}
	defer pDeleteObject.Call(dib)
	oldBmp, _, _ := pSelectObject.Call(mem, dib)
	defer pSelectObject.Call(mem, oldBmp)

	// Text is drawn first as a grey mask; its brightness becomes the text's opacity.
	tx, ty := pad+dot+gap, (H-int(s1.CY))/2
	pSetBkMode.Call(mem, 1)
	pSetTextColor.Call(mem, 0xFFFFFF)
	pTextOut.Call(mem, uintptr(tx), uintptr(ty), uintptr(unsafe.Pointer(&num[0])), uintptr(len(num)-1))
	pSetTextColor.Call(mem, 0x8C8C8C)
	pTextOut.Call(mem, uintptr(tx+int(s1.CX)), uintptr(ty), uintptr(unsafe.Pointer(&lbl[0])), uintptr(len(lbl)-1))
	if bdg != nil {
		pSetTextColor.Call(mem, 0xFFFFFF)
		pTextOut.Call(mem, uintptr(bx0+bpad), uintptr(ty), uintptr(unsafe.Pointer(&bdg[0])), uintptr(len(bdg)-1))
	}
	pGdiFlush.Call()

	composePill(unsafe.Slice((*byte)(bits), W*H*4), W, H, pad, dot, st.text, bx0, bx1)

	m := sh * 22 / 1000
	x := int(mi.Monitor.Left) + m
	switch st.pos {
	case "center":
		x = int(mi.Monitor.Left) + (sw-W)/2
	case "right":
		x = int(mi.Monitor.Right) - m - W
	}
	dst := point{int32(x), mi.Monitor.Top + int32(m)}
	sz := size{int32(W), int32(H)}
	src := point{}
	bf := blendFunc{0, 0, 255, 1} // AC_SRC_OVER, per-pixel alpha
	pUpdateLayeredWindow.Call(hwnd, screen, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&sz)), mem, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), 2)
}
