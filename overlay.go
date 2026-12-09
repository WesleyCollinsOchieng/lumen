package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Launching games and the in-game overlay. Ctrl+F10 (or the Guide button, or
// View + Menu held together on a controller) brings Lumen over the running
// game with options to return to it, capture it or close it.

// Processes that are never "the game" when we look at which window is in front.
var notGame = map[string]bool{
	"explorer.exe": true, "msedge.exe": true, "chrome.exe": true, "brave.exe": true, "firefox.exe": true,
	"searchhost.exe": true, "searchapp.exe": true, "shellexperiencehost.exe": true, "startmenuexperiencehost.exe": true,
	"textinputhost.exe": true, "applicationframehost.exe": true, "lockapp.exe": true, "taskmgr.exe": true,
	"steam.exe": true, "steamwebhelper.exe": true, "epicgameslauncher.exe": true, "eadesktop.exe": true,
	"upc.exe": true, "ubisoftconnect.exe": true, "galaxyclient.exe": true, "battle.net.exe": true,
	"gamebar.exe": true, "spotify.exe": true, "whatsapp.exe": true, "telegram.exe": true,
	"code.exe": true, "notepad.exe": true, "obs64.exe": true, "slack.exe": true, "ms-teams.exe": true, "msedgewebview2.exe": true, "gamebarftserver.exe": true, "discord.exe": true, "nvidia overlay.exe": true,
}

func (a *App) launch(id string) error {
	a.mu.Lock()
	var g *Game
	for i := range a.cfg.Games {
		if a.cfg.Games[i].ID == id {
			g = &a.cfg.Games[i]
		}
	}
	if g == nil {
		a.mu.Unlock()
		return errors.New("game not found")
	}
	if a.running != "" {
		a.mu.Unlock()
		return errors.New("a game is already running")
	}
	path, args, uri := g.Path, g.Args, g.LaunchURI
	a.mu.Unlock()

	if _, err := os.Stat(path); err != nil {
		return errors.New("the game file is missing: " + path)
	}
	var cmd *exec.Cmd
	var err error
	if uri != "" {
		// Epic games start through the Epic launcher so they are signed in;
		// the launcher hands over at once and Lumen follows the game window.
		cmd = shellStart(uri, "")
		if err = cmd.Start(); err != nil {
			return errors.New("could not start the game through its launcher: " + err.Error())
		}
	} else if strings.EqualFold(filepath.Ext(path), ".exe") {
		cmd = exec.Command(path, splitArgs(args)...)
		cmd.Dir = filepath.Dir(path)
		err = cmd.Start()
	}
	if uri == "" && (cmd == nil || err != nil) {
		// Shortcuts, scripts and games that need administrator rights go
		// through the Windows shell.
		cmd = shellStart(path, args)
		cmd.Dir = filepath.Dir(path)
		if err = cmd.Start(); err != nil {
			return errors.New("could not start the game: " + err.Error())
		}
	}

	started := time.Now()
	a.mu.Lock()
	a.running, a.stubGame, a.gameCmd, a.gameHwnd, a.launchedAt, a.closing = id, "", cmd, 0, started, false
	a.gameDir = ""
	if strings.EqualFold(filepath.Ext(path), ".exe") {
		a.gameDir = filepath.Dir(path)
	}
	for i := range a.cfg.Games {
		if a.cfg.Games[i].ID == id {
			a.cfg.Games[i].LastPlayed = started.Unix()
		}
	}
	a.saveLocked()
	closeUI := a.cfg.Settings.GameMode == "close"
	a.mu.Unlock()
	logf("launched %s (%s)", id, path)
	safeGo("trackGameWindow", func() { a.trackGameWindow(id) })
	safeGo("runFPS", func() { a.runFPS(id) })

	go func() {
		cmd.Wait()
		secs := int64(time.Since(started).Seconds())
		a.mu.Lock()
		if a.gameCmd != cmd { // a newer launch has taken over
			a.mu.Unlock()
			return
		}
		logf("game process exited after %ds", secs)
		// A very short run usually means a stub that handed over to another
		// launcher - unless Lumen closed the game itself.
		quick := secs < 15 && !a.closing
		a.closing = false
		a.running, a.gameCmd = "", nil
		if quick {
			a.stubGame = id // the real game may still be running; the overlay can still close it
			a.mu.Unlock()
			a.broadcast(map[string]any{"type": "game-exit", "id": id, "seconds": secs, "quick": true})
			return
		}
		for i := range a.cfg.Games {
			if a.cfg.Games[i].ID == id {
				addPlayTime(&a.cfg.Games[i], secs)
			}
		}
		a.saveLocked()
		a.mu.Unlock()
		a.finishGame(id, secs)
	}()

	if closeUI {
		go func() {
			time.Sleep(2200 * time.Millisecond) // let the launch animation finish
			a.hideUIForGame(id)
		}()
	}
	return nil
}

// finishGame tells the interface the game is over and brings the window back.
func (a *App) finishGame(id string, secs int64) {
	a.mu.Lock()
	wake := a.uiSuspended
	a.uiSuspended = false
	a.gameHwnd = 0
	a.mu.Unlock()
	ovHide()
	a.broadcast(map[string]any{"type": "game-exit", "id": id, "seconds": secs, "quick": false})
	if wake {
		select {
		case a.resume <- struct{}{}:
		default:
		}
	}
}

func (a *App) currentGameID() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.running != "" {
		return a.running
	}
	return a.stubGame
}

// hideUIForGame closes the interface window while a game runs ("Close" mode).
func (a *App) hideUIForGame(id string) {
	a.mu.Lock()
	if a.cfg.Settings.GameMode != "close" || (a.running != id && a.stubGame != id) || a.browser == nil || a.browser.Process == nil {
		a.mu.Unlock()
		return
	}
	a.uiSuspended = true
	b := a.browser
	a.mu.Unlock()
	a.broadcast(map[string]any{"type": "close-ui"}) // ask the window to close itself
	time.Sleep(700 * time.Millisecond)
	a.mu.Lock()
	same := a.browser == b
	a.mu.Unlock()
	if same {
		killTree(b)
	}
}

func (a *App) isGameWindow(h uintptr) bool {
	if h == 0 || windowTitle(h) == "" || windowTitle(h) == "Lumen" {
		return false
	}
	pid := windowPid(h)
	a.mu.Lock()
	b, dir, cmd := a.browser, a.gameDir, a.gameCmd
	a.mu.Unlock()
	if pid == 0 || pid == os.Getpid() || (b != nil && b.Process != nil && pid == b.Process.Pid) {
		return false
	}
	if cmd != nil && cmd.Process != nil && pid == cmd.Process.Pid {
		return true
	}
	// A game started from its .exe: only windows of programs in its own
	// folder count, so alt-tabbing to a browser or chat app never moves the
	// FPS counter or the overlay onto that app.
	if dir != "" {
		if p := processPath(pid); p != "" {
			return inFolder(p, dir)
		}
	}
	return !notGame[processName(pid)]
}

// trackGameWindow remembers the game's window (the last non-Lumen window in
// front while the game runs), so the overlay can return to it or close it.
func (a *App) trackGameWindow(id string) {
	gone := 0
	for {
		time.Sleep(1500 * time.Millisecond)
		a.mu.Lock()
		cur := a.running
		if cur == "" {
			cur = a.stubGame
		}
		h, stub, started := a.gameHwnd, a.running == "" && a.stubGame == id, a.launchedAt
		a.mu.Unlock()
		if cur != id {
			return
		}
		fg := foregroundWindow()
		if a.isGameWindow(fg) {
			a.mu.Lock()
			a.gameHwnd = fg
			a.mu.Unlock()
			gone = 0
			continue
		}
		// A game started through its own launcher has no process of ours to
		// watch, so its window closing is how we know it has ended.
		if stub && h != 0 && !isWindow(h) {
			if gone++; gone >= 2 {
				secs := int64(time.Since(started).Seconds())
				a.mu.Lock()
				a.stubGame = ""
				for i := range a.cfg.Games {
					if a.cfg.Games[i].ID == id {
						addPlayTime(&a.cfg.Games[i], secs)
					}
				}
				a.saveLocked()
				a.mu.Unlock()
				a.finishGame(id, secs)
				return
			}
		}
	}
}

// toggleOverlay opens or closes the in-game overlay. On Windows it is a
// native layer drawn over the game, so the game keeps running in front.
func (a *App) toggleOverlay() {
	if a.currentGameID() == "" {
		ovHide()
		return
	}
	if !ovSupported() {
		a.showLumenOverlay()
		return
	}
	if ovVisible() {
		ovHide()
		return
	}
	lumen := findWindowByTitle("Lumen")
	fg := foregroundWindow()
	if lumen != 0 && fg == lumen { // Lumen itself is in front: go back to the game
		a.returnToGame("")
		return
	}
	if a.isGameWindow(fg) {
		a.mu.Lock()
		a.gameHwnd = fg
		a.mu.Unlock()
	}
	a.showNativeOverlay()
}

// showLumenOverlay brings the full Lumen interface over the game, or returns
// to the game if it is already in front.
func (a *App) showLumenOverlay() {
	id := a.currentGameID()
	if id == "" {
		return
	}
	lumen := findWindowByTitle("Lumen")
	fg := foregroundWindow()
	if lumen != 0 && fg == lumen {
		a.returnToGame("")
		return
	}
	if a.isGameWindow(fg) {
		a.mu.Lock()
		a.gameHwnd = fg
		a.mu.Unlock()
	}
	a.mu.Lock()
	suspended := a.uiSuspended && a.browser == nil
	a.mu.Unlock()
	if suspended { // "Close" mode: the window has to be opened again first
		allowForeground()
		select {
		case a.resume <- struct{}{}:
		default:
		}
		go func() {
			for i := 0; i < 40; i++ {
				time.Sleep(200 * time.Millisecond)
				if h := findWindowByTitle("Lumen"); h != 0 {
					time.Sleep(300 * time.Millisecond)
					focusWindow(h)
					a.broadcast(map[string]any{"type": "overlay"})
					return
				}
			}
		}()
		return
	}
	a.broadcast(map[string]any{"type": "overlay"})
	if lumen != 0 {
		focusWindow(lumen)
	}
}

// returnToGame puts the game back in front. then can be "screenshot" or
// "record" to capture straight after.
func (a *App) returnToGame(then string) {
	a.mu.Lock()
	h, id := a.gameHwnd, a.running
	if id == "" {
		id = a.stubGame
	}
	a.mu.Unlock()
	if h != 0 && isWindow(h) {
		focusWindow(h)
	} else if l := findWindowByTitle("Lumen"); l != 0 {
		minimizeWindow(l)
	}
	go func() {
		time.Sleep(700 * time.Millisecond)
		switch then {
		case "screenshot":
			a.screenshot()
		case "record":
			a.toggleRecording()
		}
		if id != "" {
			a.hideUIForGame(id)
		}
	}()
}

// closeGame asks the game to close, then ends it if it does not.
func (a *App) closeGame() error {
	a.mu.Lock()
	id, stub, cmd, h, started, dir := a.running, a.stubGame, a.gameCmd, a.gameHwnd, a.launchedAt, a.gameDir
	a.mu.Unlock()
	if id == "" && stub == "" {
		return errors.New("no game is running")
	}
	cmdPid := 0
	if cmd != nil && cmd.Process != nil {
		cmdPid = cmd.Process.Pid
	}
	logf("close game: launched pid %d, window pid %d, folder %q", cmdPid, windowPid(h), dir)
	a.mu.Lock()
	a.closing = true
	a.mu.Unlock()
	pid := 0
	if h != 0 && isWindow(h) {
		pid = windowPid(h)
		closeWindow(h)
	}
	wait := 5 * time.Second // time for the game to close itself after being asked
	if pid == 0 {
		wait = 0 // no window to ask: end it straight away
	}
	for end := time.Now().Add(wait); time.Now().Before(end); {
		a.mu.Lock()
		still := a.running != ""
		a.mu.Unlock()
		if !still && (h == 0 || !isWindow(h)) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if pid != 0 && isWindow(h) {
		killPid(pid)
	}
	a.mu.Lock()
	still := a.running != "" && a.gameCmd == cmd
	a.mu.Unlock()
	if still && cmd != nil {
		killTree(cmd)
	}
	// Some games hand over to a second copy of themselves (for example when a
	// store's launcher restarts them). Close anything still showing a window
	// from the game's own folder.
	if dir != "" {
		time.Sleep(300 * time.Millisecond)
		exe := ""
		if cmd != nil {
			exe = filepath.Base(cmd.Path)
		}
		for _, p := range pidsWithWindowsIn(dir) {
			if pp := processPath(p); exe != "" && strings.EqualFold(filepath.Base(pp), exe) {
				logf("close game: ending leftover pid %d (%s)", p, pp)
				killPid(p)
			}
		}
	}
	if stub != "" && id == "" { // nothing of ours was watching it: finish up here
		secs := int64(time.Since(started).Seconds())
		a.mu.Lock()
		a.stubGame = ""
		for i := range a.cfg.Games {
			if a.cfg.Games[i].ID == stub {
				addPlayTime(&a.cfg.Games[i], secs)
			}
		}
		a.saveLocked()
		a.mu.Unlock()
		a.finishGame(stub, secs)
	}
	return nil
}

// dismissGame forgets a game that was handed to another launcher.
func (a *App) dismissGame() {
	a.mu.Lock()
	stub := a.stubGame
	a.stubGame = ""
	a.mu.Unlock()
	if stub != "" {
		a.finishGame(stub, 0)
	}
}

// inFolder reports whether file p lies inside dir (case-insensitive, as on Windows).
func inFolder(p, dir string) bool {
	rel, err := filepath.Rel(strings.ToLower(filepath.Clean(dir)), strings.ToLower(filepath.Clean(p)))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
