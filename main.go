// Lumen - a lightweight console-style game launcher for Windows.
//
// Architecture: a tiny native Go process serves the interface from memory on
// 127.0.0.1 and shows it in a chromeless Microsoft Edge (or Chrome) window, so
// no browser engine is bundled. The Go process also launches games, takes
// screenshots, drives ffmpeg for recording and listens for global hotkeys.
package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

const version = "2.0.0"

//go:embed web
var webFS embed.FS

type App struct {
	mu      sync.Mutex
	cfg     Config
	cfgPath string
	dataDir string
	token   string
	url     string

	subs map[chan string]struct{}

	browser     *exec.Cmd
	uiSuspended bool          // interface closed on purpose while a game runs
	resume      chan struct{} // signalled when the interface should come back
	quit        chan struct{}
	quitOnce    sync.Once
	everHadUI   bool

	running string // id of the game currently running
	rec     *Recorder
	encoder int // index of the last recording pipeline that worked (-1 = unknown)

	media      *mediaStore
	gameCmd    *exec.Cmd
	gameDir    string    // folder of the launched game program; its windows count as the game
	gameHwnd   uintptr   // the running game's window, once seen
	stubGame   string    // a game whose launcher handed over to another program
	launchedAt time.Time // when the current game was started
	closing    bool      // Lumen is closing the game itself
}

func main() {
	port := flag.Int("port", 0, "port to listen on (0 = pick a free one)")
	noBrowser := flag.Bool("no-browser", false, "do not open a window; print the URL instead")
	windowed := flag.Bool("windowed", false, "open in a window instead of fullscreen")
	flag.Bool("startup", false, "started by Windows when you sign in")
	flag.Parse()

	platformInit()

	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	a := &App{
		dataDir: filepath.Join(cfgDir, "Lumen"),
		subs:    map[chan string]struct{}{},
		resume:  make(chan struct{}, 1),
		quit:    make(chan struct{}),
		encoder: -1,
	}
	os.MkdirAll(a.dataDir, 0o755)
	startLogging(a.dataDir)
	freeDir = filepath.Join(a.dataDir, "Free music")
	logf("Lumen %s starting", version)
	a.cfgPath = filepath.Join(a.dataDir, "config.json")
	a.loadConfig()
	a.loadMedia()

	tok := make([]byte, 16)
	rand.Read(tok)
	a.token = hex.EncodeToString(tok)

	// One Lumen at a time. A second launch (or a double-click) asks the running
	// copy to quit and waits for it to finish closing before opening a window.
	if !instanceLock(0) {
		// Started again within a few seconds (a double-click): let the first copy carry on.
		if st, err := os.Stat(a.lockPath()); err != nil || time.Since(st.ModTime()) < 15*time.Second {
			if err != nil {
				time.Sleep(3 * time.Second) // the first copy may still be starting up
			}
			if !instanceLock(0) {
				logf("Lumen is already starting; this second launch exits")
				os.Exit(0)
			}
		}
		logf("another Lumen is running; asking it to close")
		for end := time.Now().Add(12 * time.Second); time.Now().Before(end); {
			a.replaceRunningInstance()
			if instanceLock(500 * time.Millisecond) {
				break
			}
		}
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		fatal("Lumen could not open a local port: " + err.Error())
	}
	base := fmt.Sprintf("http://127.0.0.1:%d", ln.Addr().(*net.TCPAddr).Port)
	a.url = base + "/?t=" + a.token
	lock, _ := json.Marshal(map[string]string{"base": base, "token": a.token})
	os.WriteFile(a.lockPath(), lock, 0o600)
	defer os.Remove(a.lockPath())

	sub, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()
	a.routes(mux)
	mux.Handle("/", http.FileServer(http.FS(sub)))
	go http.Serve(ln, a.guard(mux))

	startHotkeys(a.onHotkey)
	safeGo("watchUpdates", a.watchUpdates)
	if a.cfg.Settings.StartWithWindows {
		setAutostart(true) // keep the entry pointing at this copy of Lumen
	}
	ovHandler = a.overlayEvent
	startGamepad(func() int {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.browser != nil && a.browser.Process != nil {
			return a.browser.Process.Pid
		}
		return 0
	}, ovVisible, func(key string, focused bool) {
		if key == "Overlay" {
			if a.currentGameID() == "" && !ovVisible() {
				// No game running: the PS/Guide button opens Lumen's Control Center instead.
				if focused {
					a.broadcast(map[string]any{"type": "pad", "key": "Home", "fg": true})
				}
				return
			}
			a.toggleOverlay()
			return
		}
		if ovVisible() { // the in-game overlay has the controller
			a.overlayEvent("key:"+key, -1)
			return
		}
		a.broadcast(map[string]any{"type": "pad", "key": key, "fg": focused})
	})

	if *noBrowser {
		fmt.Println(a.url)
		<-a.quit
	} else {
		a.runUI(*windowed)
	}
	a.stopRecording()
	a.media.flush()
}

// runUI keeps the interface window alive until the user closes it.
func (a *App) runUI(windowed bool) {
	if n := closeStrayUI(); n > 0 {
		logf("closed %d leftover interface window(s)", n)
		time.Sleep(400 * time.Millisecond)
	}
	for {
		started := time.Now()
		cmd, err := launchBrowser(a.url, filepath.Join(a.dataDir, "profile"), windowed)
		if err != nil {
			// No Edge/Chrome found: fall back to the default browser.
			if openDefault(a.url) != nil {
				fatal("Lumen needs Microsoft Edge or Google Chrome to show its interface.")
			}
			a.waitDetached()
			return
		}
		a.mu.Lock()
		a.browser = cmd
		a.mu.Unlock()

		done := make(chan struct{})
		go func() { cmd.Wait(); close(done) }()
		select {
		case <-done:
			logf("interface window closed")
		case <-a.quit:
			logf("quit requested")
			killTree(cmd)
			return
		}
		a.mu.Lock()
		a.browser = nil
		suspended := a.uiSuspended // cleared by the game-exit handler
		a.mu.Unlock()

		if suspended {
			select {
			case <-a.resume:
				continue
			case <-a.quit:
				return
			}
		}
		if time.Since(started) < 3*time.Second {
			// The browser handed the window to another process and exited.
			a.waitDetached()
		}
		return
	}
}

// waitDetached is used when we cannot watch the browser process directly:
// the app exits once the interface has been gone for a few seconds.
func (a *App) waitDetached() {
	deadline := time.Now().Add(45 * time.Second)
	gone := 0
	for {
		select {
		case <-a.quit:
			return
		case <-time.After(2 * time.Second):
		}
		a.mu.Lock()
		n, ever := len(a.subs), a.everHadUI
		a.mu.Unlock()
		switch {
		case n > 0:
			gone = 0
		case ever:
			gone++
			if gone >= 4 {
				return
			}
		case time.Now().After(deadline):
			return
		}
	}
}

func (a *App) lockPath() string { return filepath.Join(a.dataDir, "instance.json") }

// replaceRunningInstance makes sure only one Lumen runs: if an earlier copy is
// still alive (and possibly still playing music), it is asked to exit first.
func (a *App) replaceRunningInstance() {
	b, err := os.ReadFile(a.lockPath())
	if err != nil {
		return
	}
	var old struct{ Base, Token string }
	if json.Unmarshal(b, &old) != nil || old.Base == "" {
		return
	}
	client := &http.Client{Timeout: 1200 * time.Millisecond}
	req, _ := http.NewRequest(http.MethodPost, old.Base+"/api/quit", bytes.NewReader([]byte("{}")))
	req.AddCookie(&http.Cookie{Name: "lumen", Value: old.Token})
	resp, err := client.Do(req)
	if err != nil {
		return // nothing is listening any more
	}
	resp.Body.Close()
	for i := 0; i < 30; i++ { // wait for it to go away
		time.Sleep(150 * time.Millisecond)
		r, err := client.Get(old.Base + "/app.css")
		if err != nil {
			return
		}
		r.Body.Close()
	}
}

func (a *App) requestQuit() {
	a.quitOnce.Do(func() { close(a.quit) })
}

func launchBrowser(url, profile string, windowed bool) (*exec.Cmd, error) {
	exe := findBrowser()
	if exe == "" {
		return nil, fmt.Errorf("no browser")
	}
	args := []string{
		"--app=" + url,
		"--user-data-dir=" + profile,
		"--no-first-run", "--no-default-browser-check",
		"--autoplay-policy=no-user-gesture-required",
		"--disable-background-mode", "--disable-extensions", "--disable-sync",
		"--disable-background-networking", "--disable-component-update",
		"--disable-features=Translate,msEdgeSidebarV2,msHubApps,EdgeCollections",
		"--overscroll-history-navigation=0", "--hide-crash-restore-bubble",
	}
	if windowed {
		args = append(args, "--window-size=1600,900")
	} else {
		args = append(args, "--start-fullscreen")
	}
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

func findBrowser() string {
	var cands []string
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
		if base == "" {
			continue
		}
		cands = append(cands,
			filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(base, "BraveSoftware", "Brave-Browser", "Application", "brave.exe"),
		)
	}
	for _, c := range cands {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	for _, n := range []string{"msedge", "chrome", "chromium", "chromium-browser", "google-chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

func fatal(msg string) {
	messageBox("Lumen", msg)
	os.Exit(1)
}
