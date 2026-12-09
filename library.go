package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Game struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	Args        string `json:"args"`
	Cover       string `json:"cover"`
	Background  string `json:"background"`
	Logo        string `json:"logo"`
	Description string `json:"description"`
	Developer   string `json:"developer"`
	Genres      string `json:"genres"`
	Released    string `json:"released"`
	SteamID     int    `json:"steamId,omitempty"`
	Store       string `json:"store,omitempty"`     // steam | epic | gog when imported from a store
	StoreID     string `json:"storeId,omitempty"`   // the store's own id for the game
	LaunchURI   string `json:"launchUri,omitempty"` // start through the store's launcher (Epic)
	SearchName  string `json:"searchName"`          // name to search for online, when the title does not find it
	InfoFetched int64  `json:"infoFetched"`
	ReqMin      string `json:"reqMin,omitempty"` // Steam minimum requirements (text)
	ReqRec      string `json:"reqRec,omitempty"` // Steam recommended requirements (text)
	ReqFetched  int    `json:"reqFetched,omitempty"`

	Favorite    bool           `json:"favorite,omitempty"`
	PlayDays    map[string]int `json:"playDays,omitempty"` // seconds played per day ("2006-01-02"), last 400 days
	Sessions    []PerfSession  `json:"sessions,omitempty"` // measured play sessions, newest last // when details were last looked up online; 0 = never
	Added       int64          `json:"added"`
	LastPlayed  int64          `json:"lastPlayed"`
	PlaySeconds int64          `json:"playSeconds"`
}

type Settings struct {
	ButtonStyle      string   `json:"buttonStyle"` // console | glass | custom
	CustomCSS        string   `json:"customCss"`
	Vignette         int      `json:"vignette"` // 0-100
	ReduceMotion     bool     `json:"reduceMotion"`
	Background       string   `json:"background"`
	Ambience         string   `json:"ambience"`     // the background track playing now
	AmbienceList     []string `json:"ambienceList"` // background playlist, played in order and looped
	AmbienceVolume   int      `json:"ambienceVolume"`
	UISounds         bool     `json:"uiSounds"`
	StartupSound     bool     `json:"startupSound"`
	OnlineInfo       bool     `json:"onlineInfo"`
	FPSCounter       bool     `json:"fpsCounter"`
	RowOrder         string   `json:"rowOrder"`    // home row: "recent", "favorites" (favourites first) or "name"
	PerfScore        bool     `json:"perfScore"`   // measure each session and score it
	FPSPosition      string   `json:"fpsPosition"` // left | center | right
	PresentMon       string   `json:"presentMon"`
	ShowWhatsApp     bool     `json:"showWhatsApp"`
	IdleDim          int      `json:"idleDim"` // seconds of inactivity before the background dims; 0 = off
	Clock24          bool     `json:"clock24"`
	GameMode         string   `json:"gameMode"` // suspend | close
	CaptureDir       string   `json:"captureDir"`
	FPS              int      `json:"fps"`
	Quality          string   `json:"quality"` // high | balanced | small
	FFmpeg           string   `json:"ffmpeg"`
	AudioDevice      string   `json:"audioDevice"`
	VideoDirs        []string `json:"videoDirs"`
	MusicDirs        []string `json:"musicDirs"`
	StartWithWindows bool     `json:"startWithWindows"`
	CheckUpdates     bool     `json:"checkUpdates"`
	AdaptiveColor    bool     `json:"adaptiveColor"`
}

type Config struct {
	Games    []Game   `json:"games"`
	Settings Settings `json:"settings"`
}

// PerfSession is one measured play session.
type PerfSession struct {
	At      int64   `json:"at"`
	Minutes int     `json:"minutes"`
	AvgFPS  float64 `json:"avgFps"`
	Low1    float64 `json:"low1"` // 1% low FPS
	Score   int     `json:"score"`
}

func defaultSettings() Settings {
	return Settings{
		ButtonStyle: "console", Vignette: 70, AmbienceVolume: 35, UISounds: true, StartupSound: true, OnlineInfo: true, IdleDim: 60, FPSCounter: true, PerfScore: true, FPSPosition: "right", ShowWhatsApp: true,
		Clock24: true, GameMode: "suspend", FPS: 60, Quality: "high", CheckUpdates: true, AdaptiveColor: true,
		VideoDirs: []string{}, MusicDirs: []string{},
	}
}

func (a *App) loadConfig() {
	a.cfg = Config{Games: []Game{}, Settings: defaultSettings()}
	if b, err := os.ReadFile(a.cfgPath); err == nil {
		json.Unmarshal(b, &a.cfg)
	}
	a.normalize()
}

func (a *App) normalize() {
	s := &a.cfg.Settings
	if a.cfg.Games == nil {
		a.cfg.Games = []Game{}
	}
	if s.VideoDirs == nil {
		s.VideoDirs = []string{}
	}
	if s.MusicDirs == nil {
		s.MusicDirs = []string{}
	}
	if s.ButtonStyle != "glass" && s.ButtonStyle != "custom" {
		s.ButtonStyle = "console"
	}
	if s.GameMode != "close" {
		s.GameMode = "suspend"
	}
	if s.FPS != 30 && s.FPS != 120 {
		s.FPS = 60
	}
	if s.Quality != "balanced" && s.Quality != "small" {
		s.Quality = "high"
	}
	if s.FPSPosition != "left" && s.FPSPosition != "center" {
		s.FPSPosition = "right"
	}
	switch s.IdleDim {
	case 0, 30, 60, 120, 300, 600:
	default:
		s.IdleDim = 60
	}
	s.Vignette = clamp(s.Vignette, 0, 100)
	s.AmbienceVolume = clamp(s.AmbienceVolume, 0, 100)
	if s.RowOrder != "favorites" && s.RowOrder != "name" {
		s.RowOrder = "recent"
	}
	// Background playlist: older configs only have one track.
	var list []string
	seen := map[string]bool{}
	for _, p := range s.AmbienceList {
		if p != "" && !seen[strings.ToLower(p)] {
			seen[strings.ToLower(p)] = true
			list = append(list, p)
		}
	}
	if s.Ambience != "" && !seen[strings.ToLower(s.Ambience)] {
		list = append(list, s.Ambience)
	}
	if list == nil {
		list = []string{}
	}
	s.AmbienceList = list
	if s.Ambience == "" && len(list) > 0 {
		s.Ambience = list[0]
	}
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// saveLocked writes the config; the caller holds a.mu.
func (a *App) saveLocked() {
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	tmp := a.cfgPath + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, a.cfgPath)
	}
}

func (a *App) captureDir() string {
	a.mu.Lock()
	d := a.cfg.Settings.CaptureDir
	a.mu.Unlock()
	if d == "" {
		d = filepath.Join(a.dataDir, "Captures")
		if home, err := os.UserHomeDir(); err == nil {
			if st, err := os.Stat(filepath.Join(home, "Videos")); err == nil && st.IsDir() {
				d = filepath.Join(home, "Videos", "Lumen Captures")
			}
		}
	}
	os.MkdirAll(d, 0o755)
	return d
}

func newID() string {
	b := make([]byte, 6)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// ---------------------------------------------------------------- scanning

var (
	skipExe = regexp.MustCompile(`(?i)(unins|setup|install|redist|vcredist|vc_redist|dxsetup|directx|dotnet|crash|report|helper|updater|update|prereq|easyanticheat|battleye|cefprocess|subprocess|notification|touchup|cleanup|activation|benchmark|config|settings|diagnos|7z|unitycrashhandler|ue4prereq|dxwebsetup|oalinst|physx)`)
	lowExe  = regexp.MustCompile(`(?i)(launcher|server|editor|tool|test|console|x86|32)`)
	tagRe   = regexp.MustCompile(`\s*[\[(][^\])]*[\])]`)
	sepRe   = regexp.MustCompile(`[._]+`)
	spaceRe = regexp.MustCompile(`\s+`)
)

func cleanName(n string) string {
	n = strings.TrimSuffix(n, filepath.Ext(n))
	n = tagRe.ReplaceAllString(n, "")
	n = sepRe.ReplaceAllString(n, " ")
	n = strings.TrimSpace(spaceRe.ReplaceAllString(n, " "))
	if n == "" {
		return "Untitled"
	}
	return n
}

func letters(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// findMainExe picks the most likely game executable inside a folder.
func findMainExe(root string) string {
	type cand struct {
		path  string
		score float64
	}
	var best cand
	want := letters(filepath.Base(root))
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			p := filepath.Join(dir, e.Name())
			if e.IsDir() {
				if depth < 4 && !strings.HasPrefix(e.Name(), ".") && !skipExe.MatchString(e.Name()) {
					walk(p, depth+1)
				}
				continue
			}
			if !strings.EqualFold(filepath.Ext(e.Name()), ".exe") || skipExe.MatchString(e.Name()) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			score := float64(info.Size())/1e6 + 1
			if score > 400 {
				score = 400
			}
			base := letters(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
			if want != "" && base != "" && (strings.Contains(want, base) || strings.Contains(base, want)) {
				score += 600
			}
			if lowExe.MatchString(e.Name()) {
				score *= 0.4
			}
			if strings.Contains(strings.ToLower(e.Name()), "shipping") {
				score += 300 // Unreal Engine's real game binary
			}
			score -= float64(depth) * 15
			if best.path == "" || score > best.score {
				best = cand{p, score}
			}
		}
	}
	walk(root, 0)
	return best.path
}

// findArt looks for conventional artwork files next to a game.
func findArt(dir string, names ...string) string {
	for _, n := range names {
		for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
			p := filepath.Join(dir, n+ext)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

func isShortcut(name string) bool {
	e := strings.ToLower(filepath.Ext(name))
	return e == ".lnk" || e == ".url"
}

// scanGames returns the games found in dir. A folder that directly contains
// executables is treated as one game; otherwise every sub-folder is a game.
// Shortcuts (.lnk / .url) directly inside dir each count as a game.
func scanGames(dir string) []Game {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Game
	now := time.Now().Unix()
	add := func(name, path, artDir string) {
		g := Game{ID: newID(), Name: cleanName(name), Path: path, Added: now}
		if artDir != "" {
			g.Cover = findArt(artDir, "cover", "poster", "folder", "boxart")
			g.Background = findArt(artDir, "background", "fanart", "hero", "wallpaper")
			g.Logo = findArt(artDir, "logo", "clearlogo")
		}
		out = append(out, g)
	}
	direct := false
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		if isShortcut(e.Name()) {
			add(e.Name(), filepath.Join(dir, e.Name()), "")
		} else if strings.EqualFold(filepath.Ext(e.Name()), ".exe") && !skipExe.MatchString(e.Name()) {
			direct = true
		}
	}
	if direct {
		if exe := findMainExe(dir); exe != "" {
			add(filepath.Base(dir), exe, dir)
		}
		return out
	}
	for _, e := range ents {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "$") {
			continue
		}
		sub := filepath.Join(dir, e.Name())
		if exe := findMainExe(sub); exe != "" {
			add(e.Name(), exe, sub)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// addGames merges new games into the library, skipping paths already present.
func (a *App) addGames(gs []Game) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	have := map[string]bool{}
	for _, g := range a.cfg.Games {
		have[strings.ToLower(g.Path)] = true
	}
	n := 0
	for _, g := range gs {
		if have[strings.ToLower(g.Path)] {
			continue
		}
		have[strings.ToLower(g.Path)] = true
		a.cfg.Games = append(a.cfg.Games, g)
		n++
	}
	if n > 0 {
		a.saveLocked()
	}
	return n
}

// splitArgs splits a command-line string, honouring double quotes.
func splitArgs(s string) []string {
	var out []string
	var cur strings.Builder
	inQ, has := false, false
	for _, r := range s {
		switch {
		case r == '"':
			inQ = !inQ
			has = true
		case (r == ' ' || r == '\t') && !inQ:
			if has {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		out = append(out, cur.String())
	}
	return out
}

// usefulProductName filters out engine and tool names that some games leave
// in their .exe instead of the game's title.
func usefulProductName(n string) bool {
	switch letters(n) {
	case "", "game", "unrealgame", "unityplayer", "unity", "launcher", "gamelauncher", "application", "app",
		"godotengine", "godot", "gamemakerstudio2", "gamemaker", "electron", "java", "javatmplatformse",
		"nwjs", "love", "renpy", "python", "pythonw", "bootstrapper", "setup", "directx", "microsoftwindows":
		return false
	}
	l := strings.ToLower(n)
	return len(letters(n)) >= 3 && !strings.Contains(l, "unreal engine") && !strings.Contains(l, "unity") && !strings.Contains(l, "microsoft")
}

// PadBattery is one connected controller's battery.
type PadBattery struct {
	Slot    int  `json:"slot"`
	Level   int  `json:"level"` // 0 empty, 1 low, 2 medium, 3 full
	Wired   bool `json:"wired,omitempty"`
	Unknown bool `json:"unknown,omitempty"`
}

// addPlayTime adds a finished session's time to the game's total and to the
// per-day log (spread over days if it ran past midnight).
func addPlayTime(g *Game, secs int64) {
	g.PlaySeconds += secs
	if secs <= 0 {
		return
	}
	if g.PlayDays == nil {
		g.PlayDays = map[string]int{}
	}
	end := time.Now()
	start := end.Add(-time.Duration(secs) * time.Second)
	for t := start; t.Before(end); {
		next := time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
		if next.After(end) {
			next = end
		}
		g.PlayDays[t.Format("2006-01-02")] += int(next.Sub(t).Seconds() + 0.5)
		t = next
	}
	cut := end.AddDate(0, 0, -400).Format("2006-01-02")
	for d := range g.PlayDays {
		if d < cut {
			delete(g.PlayDays, d)
		}
	}
}
