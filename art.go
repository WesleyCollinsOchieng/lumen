package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // register decoders for DecodeConfig
	_ "image/png"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// High-quality backgrounds. Every candidate picture is measured (only its
// first few kilobytes are fetched) and the one that fills a 4K 16:9 screen
// with the least upscaling wins. Steam screenshots are tried at their
// original upload size, which is often 4K, rather than the 1080p copy.

type artChoice struct {
	URL   string  `json:"url"`
	Thumb string  `json:"thumb"`
	W     int     `json:"w"`
	H     int     `json:"h"`
	Kind  string  `json:"kind"` // hero | screenshot | wikipedia
	Score float64 `json:"-"`
}

var sizeSuffix = regexp.MustCompile(`\.\d+x\d+(\.(jpg|jpeg|png))`)

// probeImage reads just enough of a picture to learn its size.
func probeImage(u string) (int, int, bool) {
	resp, err := httpGet(u)
	if err != nil {
		return 0, 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
		return 0, 0, false
	}
	head, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	cfg, _, err := image.DecodeConfig(bytes.NewReader(head))
	if err != nil {
		return 0, 0, false
	}
	return cfg.Width, cfg.Height, true
}

// coverScale is how much a picture must be enlarged to fill a 3840x2160 screen.
func coverScale(w, h int) float64 {
	if w == 0 || h == 0 {
		return 99
	}
	sx, sy := 3840/float64(w), 2160/float64(h)
	if sx > sy {
		return sx
	}
	return sy
}

type shot struct{ Thumb, Full string }

// measureBackgrounds measures candidate pictures in parallel and returns them
// best first. Hero art (made to be a backdrop, no game interface on it) gets a
// small head start over screenshots of the same quality.
func measureBackgrounds(heroes []string, shots []shot, max int) []artChoice {
	type job struct {
		urls  []string // try in order: first one that loads wins
		thumb string
		kind  string
	}
	var jobs []job
	for _, h := range heroes {
		jobs = append(jobs, job{[]string{h}, h, "hero"})
	}
	for i, s := range shots {
		if i >= max {
			break
		}
		orig := sizeSuffix.ReplaceAllString(s.Full, "$1")
		urls := []string{s.Full}
		if orig != s.Full {
			urls = []string{orig, s.Full}
		}
		thumb := s.Thumb
		if thumb == "" {
			thumb = s.Full
		}
		jobs = append(jobs, job{urls, thumb, "screenshot"})
	}
	out := make([]artChoice, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, j := range jobs {
		wg.Add(1)
		go func(i int, j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			for _, u := range j.urls {
				if w, h, ok := probeImage(u); ok {
					sc := coverScale(w, h)
					if j.kind == "hero" {
						sc -= 0.15
					}
					out[i] = artChoice{URL: u, Thumb: j.thumb, W: w, H: h, Kind: j.kind, Score: sc}
					return
				}
			}
		}(i, j)
	}
	wg.Wait()
	var res []artChoice
	seen := map[string]bool{}
	for _, c := range out {
		if c.URL != "" && !seen[c.URL] {
			seen[c.URL] = true
			res = append(res, c)
		}
	}
	sort.SliceStable(res, func(i, j int) bool { return res[i].Score < res[j].Score })
	return res
}

// bestBackground downloads the sharpest available background.
func bestBackground(in *gameInfo, dest string) string {
	choices := measureBackgrounds(in.Hero, in.Shots, 8)
	var urls []string
	for _, c := range choices {
		urls = append(urls, c.URL)
	}
	if len(urls) == 0 {
		urls = in.Hero
	}
	return download(urls, dest)
}

// steamInfoFor finds the Steam details for a game, matching it if needed.
func (a *App) steamInfoFor(g Game) (*gameInfo, error) {
	if g.SteamID != 0 {
		in, err := steamDetails(fmt.Sprint(g.SteamID))
		if err == nil && in != nil {
			return in, nil
		}
	}
	in, err := matchGame(g)
	if err != nil {
		return nil, err
	}
	if in.SteamID == 0 {
		return nil, errors.New("this game was not found on Steam - use Find game details first, or set a background from a file")
	}
	return in, nil
}

// backgroundChoices lists the backgrounds the user can pick from for a game.
func (a *App) backgroundChoices(id string) ([]artChoice, error) {
	g, ok := a.gameByID(id)
	if !ok {
		return nil, errors.New("game not found")
	}
	lookupMu.Lock()
	in, err := a.steamInfoFor(g)
	lookupMu.Unlock()
	if err != nil {
		return nil, err
	}
	a.rememberSteamID(id, in.SteamID)
	return measureBackgrounds(in.Hero, in.Shots, 16), nil
}

func (a *App) rememberSteamID(id string, steam int) {
	if steam == 0 {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := range a.cfg.Games {
		if a.cfg.Games[i].ID == id && a.cfg.Games[i].SteamID != steam {
			a.cfg.Games[i].SteamID = steam
			a.saveLocked()
		}
	}
}

func (a *App) setBackgroundURL(id, u string) error {
	file := download([]string{u}, filepath.Join(a.dataDir, "art", id+"-chosen-background"))
	if file == "" {
		return errors.New("that picture could not be downloaded")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := range a.cfg.Games {
		if a.cfg.Games[i].ID == id {
			a.cfg.Games[i].Background = file
		}
	}
	a.saveLocked()
	return nil
}

var upgrading sync.Mutex

// upgradeArtwork replaces every background Lumen downloaded earlier (and fills
// empty ones) with the sharpest picture available. Backgrounds you chose
// yourself are left alone.
func (a *App) upgradeArtwork() {
	if !upgrading.TryLock() {
		return
	}
	defer upgrading.Unlock()
	a.mu.Lock()
	var todo []Game
	for _, g := range a.cfg.Games {
		if a.autoArt(g.Background) {
			todo = append(todo, g)
		}
	}
	a.mu.Unlock()
	better := 0
	for n, g := range todo {
		a.broadcast(map[string]any{"type": "art-progress", "done": n, "total": len(todo), "name": g.Name})
		lookupMu.Lock()
		in, err := a.steamInfoFor(g)
		lookupMu.Unlock()
		if err != nil || in == nil {
			continue
		}
		a.rememberSteamID(g.ID, in.SteamID)
		if file := bestBackground(in, filepath.Join(a.dataDir, "art", g.ID+"-background")); file != "" {
			a.mu.Lock()
			for i := range a.cfg.Games {
				if a.cfg.Games[i].ID == g.ID && a.autoArt(a.cfg.Games[i].Background) {
					a.cfg.Games[i].Background = file
					better++
				}
			}
			a.saveLocked()
			a.mu.Unlock()
		}
		time.Sleep(300 * time.Millisecond)
	}
	a.broadcast(map[string]any{"type": "art-done", "updated": better, "total": len(todo)})
}
