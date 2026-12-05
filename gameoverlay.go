package main

import (
	"fmt"
	"sync"
	"time"
)

// Behaviour of the native in-game overlay: which buttons it has, what they
// do, and how keys, controller buttons and the mouse move around it.

var ovApp struct {
	sync.Mutex
	focus   int
	armedAt time.Time
	gen     int // bumps each time the overlay opens, to stop old refreshers
}

func onOff(b bool) string {
	if b {
		return "On"
	}
	return "Off"
}

func (a *App) overlayItems() []OverlayItem {
	rec := a.isRecording()
	a.mu.Lock()
	s := a.cfg.Settings
	a.mu.Unlock()
	items := []OverlayItem{
		{ID: "resume", Label: "Resume", Icon: "play"},
		{ID: "shot", Label: "Screenshot", Icon: "camera"},
		{ID: "rec", Label: map[bool]string{true: "Stop recording", false: "Record"}[rec], Icon: "record", On: rec},
		{ID: "fps", Label: "FPS counter: " + onOff(s.FPSCounter), Icon: "gauge", On: s.FPSCounter},
	}
	fpsDiag.Lock()
	status := fpsDiag.Status
	fpsDiag.Unlock()
	if s.FPSCounter && (status == "PresentMon not found" || status == "PresentMon failed") {
		items[3].Label, items[3].On = "FPS: set up in Settings", false
	}
	if s.ShowWhatsApp {
		items = append(items, OverlayItem{ID: "chat", Label: "WhatsApp", Icon: "chat"})
	}
	return append(items, OverlayItem{ID: "home", Label: "Lumen", Icon: "home"}, OverlayItem{ID: "close", Label: "Close game", Icon: "close", Danger: true})
}

func (a *App) overlayState() (OverlayState, uintptr) {
	id := a.currentGameID()
	g, _ := a.gameByID(id)
	a.mu.Lock()
	h, started := a.gameHwnd, a.launchedAt
	a.mu.Unlock()
	sub := "Playing"
	if mins := int(time.Since(started).Minutes()); !started.IsZero() && mins > 0 {
		sub = fmt.Sprintf("Playing for %d min", mins)
		if mins >= 60 {
			sub = fmt.Sprintf("Playing for %d h %d min", mins/60, mins%60)
		}
	}
	if f := liveFPS.Load(); f > 0 {
		sub += fmt.Sprintf("  ·  %d FPS", f)
	}
	items := a.overlayItems()
	ovApp.Lock()
	armed := !ovApp.armedAt.IsZero() && time.Since(ovApp.armedAt) < 4*time.Second
	if !armed {
		ovApp.armedAt = time.Time{}
	}
	if ovApp.focus >= len(items) {
		ovApp.focus = len(items) - 1
	}
	focus := ovApp.focus
	ovApp.Unlock()
	if armed {
		items[len(items)-1].Label = "Press again to close"
	}
	return OverlayState{Title: g.Name, Subtitle: sub, Hint: "Esc or B to close", Items: items, Focus: focus, Armed: armed}, h
}

func (a *App) redrawOverlay() {
	if ovVisible() {
		st, h := a.overlayState()
		ovShow(st, h)
	}
}

func (a *App) showNativeOverlay() {
	ovApp.Lock()
	ovApp.focus, ovApp.armedAt = 0, time.Time{}
	ovApp.gen++
	gen := ovApp.gen
	ovApp.Unlock()
	st, h := a.overlayState()
	ovShow(st, h)
	go func() { // keep the time and FPS fresh while it is open
		for {
			time.Sleep(1500 * time.Millisecond)
			ovApp.Lock()
			stale := ovApp.gen != gen
			ovApp.Unlock()
			if stale || !ovVisible() {
				return
			}
			if a.currentGameID() == "" {
				ovHide()
				return
			}
			a.redrawOverlay()
		}
	}()
}

// overlayEvent handles input for the overlay: "key:<name>", "hover", "click".
func (a *App) overlayEvent(kind string, i int) {
	if !ovVisible() {
		return
	}
	n := len(a.overlayItems())
	ovApp.Lock()
	switch kind {
	case "key:ArrowLeft":
		if ovApp.focus > 0 {
			ovApp.focus--
		}
	case "key:ArrowRight":
		if ovApp.focus < n-1 {
			ovApp.focus++
		}
	case "hover":
		if ovApp.focus == i {
			ovApp.Unlock()
			return
		}
		ovApp.focus = i
	case "key:Enter", "click":
		if kind == "click" {
			ovApp.focus = i
		}
		f := ovApp.focus
		ovApp.Unlock()
		a.overlayActivate(f)
		return
	case "key:Escape":
		ovApp.Unlock()
		ovHide()
		return
	default:
		ovApp.Unlock()
		return
	}
	ovApp.armedAt = time.Time{}
	ovApp.Unlock()
	a.redrawOverlay()
}

func (a *App) overlayActivate(i int) {
	items := a.overlayItems()
	if i < 0 || i >= len(items) {
		return
	}
	after := func(f func()) { ovHide(); go func() { time.Sleep(350 * time.Millisecond); f() }() }
	switch items[i].ID {
	case "resume":
		ovHide()
	case "shot":
		after(a.screenshot)
	case "rec":
		after(a.toggleRecording)
	case "fps":
		a.mu.Lock()
		a.cfg.Settings.FPSCounter = !a.cfg.Settings.FPSCounter
		a.saveLocked()
		a.mu.Unlock()
		a.broadcast(map[string]any{"type": "settings"})
		a.redrawOverlay()
	case "chat":
		after(func() { a.openWhatsApp() })
	case "home":
		after(a.showLumenOverlay)
	case "close":
		ovApp.Lock()
		armed := !ovApp.armedAt.IsZero() && time.Since(ovApp.armedAt) < 4*time.Second
		if !armed {
			ovApp.armedAt = time.Now()
		}
		ovApp.Unlock()
		if armed {
			ovHide()
			go a.closeGame()
			return
		}
		a.redrawOverlay()
	}
}
