package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// StoreGame is a game installed through Steam, the Epic Games Launcher or GOG
// Galaxy, found on this PC and offered for import.
type StoreGame struct {
	Store     string `json:"store"` // steam | epic | gog
	StoreID   string `json:"storeId"`
	Name      string `json:"name"`
	Path      string `json:"path"` // the game's .exe
	Dir       string `json:"dir"`
	Args      string `json:"args,omitempty"`
	LaunchURI string `json:"launchUri,omitempty"`
	SteamID   int    `json:"steamId,omitempty"`
	InLibrary bool   `json:"inLibrary"`
}

var vdfPair = regexp.MustCompile(`"([^"]+)"\s+"((?:[^"\\]|\\.)*)"`)

// vdfValues reads the "key" "value" pairs of a Valve KeyValues file (all
// levels flattened; repeated keys keep every value).
func vdfValues(text string) map[string][]string {
	out := map[string][]string{}
	for _, m := range vdfPair.FindAllStringSubmatch(text, -1) {
		k := strings.ToLower(m[1])
		out[k] = append(out[k], strings.ReplaceAll(m[2], `\\`, `\`))
	}
	return out
}

func first(m map[string][]string, k string) string {
	if v := m[k]; len(v) > 0 {
		return v[0]
	}
	return ""
}

// Steam installs tools and runtimes as "apps" too; these are not games.
var steamNotGame = regexp.MustCompile(`(?i)redistributable|steamworks|proton|steam linux runtime|dedicated server|\bsdk\b|soundtrack|benchmark|vr ?home|wallpaper engine`)

// steamGames lists installed Steam games in the given Steam folder.
func steamGames(steamDir string) []StoreGame {
	if steamDir == "" {
		return nil
	}
	libs := []string{steamDir}
	if b, err := os.ReadFile(filepath.Join(steamDir, "steamapps", "libraryfolders.vdf")); err == nil {
		libs = append(libs, vdfValues(string(b))["path"]...)
	}
	seen := map[string]bool{}
	var out []StoreGame
	for _, lib := range libs {
		apps := filepath.Join(lib, "steamapps")
		if seen[strings.ToLower(apps)] {
			continue
		}
		seen[strings.ToLower(apps)] = true
		files, _ := filepath.Glob(filepath.Join(apps, "appmanifest_*.acf"))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			v := vdfValues(string(b))
			id, _ := strconv.Atoi(first(v, "appid"))
			name, dirName := first(v, "name"), first(v, "installdir")
			flags, _ := strconv.Atoi(first(v, "stateflags"))
			if id == 0 || name == "" || dirName == "" || id == 228980 || steamNotGame.MatchString(name) {
				continue
			}
			if flags != 0 && flags&4 == 0 { // not fully installed yet
				continue
			}
			dir := filepath.Join(apps, "common", dirName)
			exe := findMainExe(dir)
			if exe == "" {
				continue
			}
			out = append(out, StoreGame{Store: "steam", StoreID: strconv.Itoa(id), Name: name, Path: exe, Dir: dir, SteamID: id})
		}
	}
	return out
}

// epicGames lists installed games from the Epic Games Launcher's manifests.
func epicGames(manifestDir string) []StoreGame {
	if manifestDir == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(manifestDir, "*.item"))
	var out []StoreGame
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var m struct {
			DisplayName, InstallLocation, LaunchExecutable, LaunchCommand string
			AppName, CatalogNamespace, CatalogItemID                      string
			BIsIncompleteInstall                                          bool `json:"bIsIncompleteInstall"`
			AppCategories                                                 []string
		}
		if json.Unmarshal(b, &m) != nil || m.BIsIncompleteInstall || m.InstallLocation == "" || m.LaunchExecutable == "" {
			continue
		}
		isGame := len(m.AppCategories) == 0
		for _, c := range m.AppCategories {
			if c == "games" {
				isGame = true
			}
		}
		if !isGame || m.DisplayName == "" {
			continue
		}
		exe := filepath.Join(m.InstallLocation, filepath.FromSlash(m.LaunchExecutable))
		if _, err := os.Stat(exe); err != nil {
			continue
		}
		// Most Epic games need the launcher to sign them in, so they start
		// through it; Lumen still follows the game's own window.
		uri := "com.epicgames.launcher://apps/" + m.CatalogNamespace + "%3A" + m.CatalogItemID + "%3A" + m.AppName + "?action=launch&silent=true"
		out = append(out, StoreGame{Store: "epic", StoreID: m.AppName, Name: m.DisplayName, Path: exe, Dir: m.InstallLocation, Args: m.LaunchCommand, LaunchURI: uri})
	}
	return out
}

// installedStoreGames gathers every store's games and marks the ones already
// in the library (same .exe or same store id).
func (a *App) installedStoreGames() []StoreGame {
	var all []StoreGame
	all = append(all, steamGames(steamDir())...)
	all = append(all, epicGames(epicManifestDir())...)
	all = append(all, gogGames()...)
	a.mu.Lock()
	have := map[string]bool{}
	for _, g := range a.cfg.Games {
		have[strings.ToLower(g.Path)] = true
		if g.Store != "" {
			have[g.Store+":"+g.StoreID] = true
		}
		if g.SteamID != 0 && g.Store == "steam" {
			have["steam:"+strconv.Itoa(g.SteamID)] = true
		}
	}
	a.mu.Unlock()
	dedupe := map[string]bool{}
	var out []StoreGame
	for _, s := range all {
		k := strings.ToLower(s.Path)
		if dedupe[k] {
			continue
		}
		dedupe[k] = true
		s.InLibrary = have[k] || have[s.Store+":"+s.StoreID]
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// importStoreGames adds the chosen store games to the library and looks up
// their details in the background.
func (a *App) importStoreGames(keys []string) int {
	want := map[string]bool{}
	for _, k := range keys {
		want[k] = true
	}
	now := time.Now().Unix()
	var gs []Game
	for _, s := range a.installedStoreGames() {
		if s.InLibrary || !want[s.Store+":"+s.StoreID] {
			continue
		}
		g := Game{ID: newID(), Name: s.Name, Path: s.Path, Args: s.Args, Added: now,
			Store: s.Store, StoreID: s.StoreID, LaunchURI: s.LaunchURI, SteamID: s.SteamID}
		g.Cover = findArt(s.Dir, "cover", "poster", "folder", "boxart")
		g.Background = findArt(s.Dir, "background", "fanart", "hero", "wallpaper")
		g.Logo = findArt(s.Dir, "logo", "clearlogo")
		gs = append(gs, g)
	}
	n := a.addGames(gs)
	if n > 0 && a.cfg.Settings.OnlineInfo {
		ids := make([]string, len(gs))
		for i, g := range gs {
			ids[i] = g.ID
		}
		safeGo("storeInfo", func() {
			for _, id := range ids {
				a.fetchInfo(id, false)
				a.broadcast(map[string]any{"type": "games"})
			}
		})
	}
	return n
}
