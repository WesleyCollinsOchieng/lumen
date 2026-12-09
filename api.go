package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

var mediaTypes = map[string]string{
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp",
	".gif": "image/gif", ".bmp": "image/bmp", ".avif": "image/avif",
	".mp4": "video/mp4", ".m4v": "video/mp4", ".mov": "video/mp4", ".webm": "video/webm",
	".mkv": "video/webm", ".avi": "video/x-msvideo",
	".mp3": "audio/mpeg", ".flac": "audio/flac", ".wav": "audio/wav", ".ogg": "audio/ogg",
	".opus": "audio/ogg", ".m4a": "audio/mp4", ".aac": "audio/aac",
	".css": "text/css; charset=utf-8",
}

var kinds = map[string][]string{
	"image": {".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp", ".avif"},
	"video": {".mp4", ".m4v", ".mov", ".webm", ".mkv", ".avi"},
	"audio": {".mp3", ".flac", ".wav", ".ogg", ".opus", ".m4a", ".aac"},
	"css":   {".css"},
	"exe":   {".exe", ".lnk", ".url", ".bat"},
	"dir":   {},
}

func hasExt(name string, exts []string) bool {
	e := strings.ToLower(filepath.Ext(name))
	for _, x := range exts {
		if e == x {
			return true
		}
	}
	return false
}

// guard only lets the Lumen window itself talk to the local server.
func (a *App) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if !strings.HasPrefix(host, "127.0.0.1:") && !strings.HasPrefix(host, "localhost:") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if t := r.URL.Query().Get("t"); t != "" && r.URL.Path == "/" {
			if t != a.token {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "lumen", Value: a.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			c, err := r.Cookie("lumen")
			if err != nil || c.Value != a.token {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func (a *App) state() map[string]any {
	ff := a.findFFmpeg()
	pm := a.findPresentMon()
	capDir := a.captureDir()
	home, _ := os.UserHomeDir()
	rec := a.isRecording()
	a.mu.Lock()
	defer a.mu.Unlock()
	return map[string]any{
		"config": a.cfg,
		"info": map[string]any{
			"version": version, "ffmpeg": ff, "presentMon": pm, "whatsappApp": protocolRegistered("whatsapp"), "recording": rec, "running": a.running, "stub": a.stubGame, "launchedAt": a.launchedAt.Unix(),
			"captureDir": capDir, "home": home, "windows": runtime.GOOS == "windows",
		},
	}
}

func (a *App) broadcast(v any) {
	b, _ := json.Marshal(v)
	a.mu.Lock()
	for ch := range a.subs {
		select {
		case ch <- string(b):
		default:
		}
	}
	a.mu.Unlock()
}

func (a *App) routes(mux *http.ServeMux) {
	post := func(path string, fn func(body map[string]json.RawMessage) (any, error)) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "POST only", http.StatusMethodNotAllowed)
				return
			}
			body := map[string]json.RawMessage{}
			json.NewDecoder(r.Body).Decode(&body)
			res, err := fn(body)
			if err != nil {
				fail(w, err)
				return
			}
			if res == nil {
				res = a.state()
			}
			writeJSON(w, res)
		})
	}
	str := func(body map[string]json.RawMessage, k string) string {
		var s string
		json.Unmarshal(body[k], &s)
		return s
	}

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, a.state()) })

	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		ch := make(chan string, 16)
		a.mu.Lock()
		a.subs[ch] = struct{}{}
		a.everHadUI = true
		a.mu.Unlock()
		defer func() {
			a.mu.Lock()
			delete(a.subs, ch)
			a.mu.Unlock()
		}()
		fmt.Fprint(w, ": hello\n\n")
		fl.Flush()
		for {
			select {
			case m := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", m)
				fl.Flush()
			case <-time.After(20 * time.Second):
				fmt.Fprint(w, ": ping\n\n")
				fl.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})

	post("/api/settings", func(body map[string]json.RawMessage) (any, error) {
		a.mu.Lock()
		defer a.mu.Unlock()
		s := a.cfg.Settings
		if err := json.Unmarshal(body["settings"], &s); err != nil {
			return nil, err
		}
		prevAuto := a.cfg.Settings.StartWithWindows
		a.cfg.Settings = s
		a.normalize()
		a.saveLocked()
		if s.StartWithWindows != prevAuto {
			if err := setAutostart(s.StartWithWindows); err != nil {
				logf("start with Windows: %v", err)
			}
		}
		return map[string]bool{"ok": true}, nil
	})

	post("/api/games/scan", func(body map[string]json.RawMessage) (any, error) {
		dir := str(body, "dir")
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			return nil, errors.New("that folder could not be opened")
		}
		found := scanGames(dir)
		n := a.addGames(found)
		st := a.state()
		st["added"], st["found"] = n, len(found)
		return st, nil
	})

	post("/api/games/add", func(body map[string]json.RawMessage) (any, error) {
		p := str(body, "path")
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			return nil, errors.New("that file could not be opened")
		}
		name := filepath.Base(p)
		if !isShortcut(name) { // an .exe is usually named after its folder's game
			parent := filepath.Base(filepath.Dir(p))
			if len(letters(parent)) > 2 && !strings.EqualFold(parent, "bin") && !strings.HasPrefix(strings.ToLower(parent), "win") {
				name = parent
			}
		}
		g := Game{ID: newID(), Name: cleanName(name), Path: p, Added: time.Now().Unix()}
		g.Cover = findArt(filepath.Dir(p), "cover", "poster", "folder", "boxart")
		g.Background = findArt(filepath.Dir(p), "background", "fanart", "hero", "wallpaper")
		g.Logo = findArt(filepath.Dir(p), "logo", "clearlogo")
		n := a.addGames([]Game{g})
		st := a.state()
		st["added"] = n
		return st, nil
	})

	post("/api/games/update", func(body map[string]json.RawMessage) (any, error) {
		var g Game
		if err := json.Unmarshal(body["game"], &g); err != nil {
			return nil, err
		}
		a.mu.Lock()
		for i := range a.cfg.Games {
			if a.cfg.Games[i].ID == g.ID {
				cur := &a.cfg.Games[i]
				cur.Name, cur.Path, cur.Args, cur.Cover, cur.Background, cur.Logo = strings.TrimSpace(g.Name), g.Path, g.Args, g.Cover, g.Background, g.Logo
				cur.Description = strings.TrimSpace(g.Description)
				cur.Favorite = g.Favorite
				if cur.Name == "" {
					cur.Name = "Untitled"
				}
			}
		}
		a.saveLocked()
		a.mu.Unlock()
		return nil, nil
	})

	post("/api/games/info", func(body map[string]json.RawMessage) (any, error) {
		var force bool
		json.Unmarshal(body["force"], &force)
		found, err := a.fetchInfo(str(body, "id"), force)
		if err != nil {
			return nil, err
		}
		st := a.state()
		st["found"] = found
		return st, nil
	})

	post("/api/games/search", func(body map[string]json.RawMessage) (any, error) {
		res, err := searchGames(strings.TrimSpace(str(body, "term")))
		if err != nil {
			return nil, err
		}
		return map[string]any{"results": res}, nil
	})
	post("/api/games/pick", func(body map[string]json.RawMessage) (any, error) {
		var c Candidate
		if err := json.Unmarshal(body["candidate"], &c); err != nil {
			return nil, err
		}
		if err := a.pickGame(str(body, "id"), c, strings.TrimSpace(str(body, "term"))); err != nil {
			return nil, err
		}
		return nil, nil
	})

	post("/api/games/backgrounds", func(body map[string]json.RawMessage) (any, error) {
		res, err := a.backgroundChoices(str(body, "id"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"choices": res}, nil
	})
	post("/api/games/background", func(body map[string]json.RawMessage) (any, error) {
		u := str(body, "url")
		if !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
			return nil, errors.New("not a picture address")
		}
		if err := a.setBackgroundURL(str(body, "id"), u); err != nil {
			return nil, err
		}
		return nil, nil
	})
	post("/api/art/upgrade", func(body map[string]json.RawMessage) (any, error) {
		go a.upgradeArtwork()
		return map[string]bool{"ok": true}, nil
	})
	post("/api/fps/download", func(body map[string]json.RawMessage) (any, error) {
		p, err := a.downloadPresentMon()
		if err != nil {
			return nil, err
		}
		st := a.state()
		st["path"] = p
		return st, nil
	})
	post("/api/fps/allow", func(body map[string]json.RawMessage) (any, error) {
		if err := allowFPSCounter(); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
	post("/api/whatsapp", func(body map[string]json.RawMessage) (any, error) {
		if err := a.openWhatsApp(); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})

	post("/api/music/free/search", func(body map[string]json.RawMessage) (any, error) {
		res, err := searchFreeMusic(str(body, "q"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"results": res}, nil
	})
	post("/api/music/free/get", func(body map[string]json.RawMessage) (any, error) {
		j, err := a.startFreeDownload(str(body, "id"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"job": j}, nil
	})
	post("/api/music/free/delete", func(body map[string]json.RawMessage) (any, error) {
		if err := a.deleteFreeTrack(str(body, "id")); err != nil {
			return nil, err
		}
		a.broadcast(map[string]any{"type": "settings"})
		return a.state(), nil
	})
	mux.HandleFunc("/api/update", func(w http.ResponseWriter, r *http.Request) {
		info, err := a.checkForUpdate()
		if err != nil {
			writeJSON(w, map[string]any{"error": "Could not reach GitHub to check for updates", "current": version})
			return
		}
		writeJSON(w, map[string]any{"current": version, "latest": info})
	})
	mux.HandleFunc("/api/stores", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"games": a.installedStoreGames()})
	})
	post("/api/stores/import", func(body map[string]json.RawMessage) (any, error) {
		var keys []string
		json.Unmarshal(body["keys"], &keys)
		n := a.importStoreGames(keys)
		st := a.state()
		st["added"] = n
		return st, nil
	})
	mux.HandleFunc("/api/battery", func(w http.ResponseWriter, r *http.Request) {
		pct, charging, ok := pcBattery()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"pc": map[string]any{"has": ok, "percent": pct, "charging": charging}, "pads": padBatteries()})
	})
	mux.HandleFunc("/api/downloads", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"jobs": downloadList()})
	})
	post("/api/overlay/toggle", func(body map[string]json.RawMessage) (any, error) {
		a.toggleOverlay()
		return map[string]any{"visible": ovVisible()}, nil
	})
	post("/api/overlay/key", func(body map[string]json.RawMessage) (any, error) {
		a.overlayEvent("key:"+str(body, "key"), -1)
		return map[string]any{"visible": ovVisible()}, nil
	})
	mux.HandleFunc("/api/diag", func(w http.ResponseWriter, r *http.Request) {
		fpsDiag.Lock()
		d := struct {
			Status, Exe, Detail string
			Pid, FPS, Frames    int
			Visible             bool
		}{fpsDiag.Status, fpsDiag.Exe, fpsDiag.Detail, fpsDiag.Pid, fpsDiag.FPS, fpsDiag.Frames, fpsDiag.Visible}
		fpsDiag.Unlock()
		a.mu.Lock()
		h := a.gameHwnd
		running, stub := a.running, a.stubGame
		a.mu.Unlock()
		fg := foregroundWindow()
		writeJSON(w, map[string]any{
			"fps":     map[string]any{"status": d.Status, "exe": d.Exe, "pid": d.Pid, "detail": d.Detail, "visible": d.Visible, "fps": d.FPS, "frames": d.Frames},
			"running": running, "stub": stub, "gameHwnd": h, "gameTitle": windowTitle(h), "gamePid": windowPid(h),
			"foreground": windowTitle(fg), "foregroundPid": windowPid(fg), "foregroundExe": processName(windowPid(fg)),
			"presentMon": a.findPresentMon(), "overlayVisible": ovVisible(), "overlayFocus": ovApp.focus, "overlayItems": a.overlayItems(), "fpsCounterSetting": a.cfg.Settings.FPSCounter, "lastMusicError": lastFreeErr,
		})
	})
	mux.HandleFunc("/api/pc", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, pcSpecs()) })
	post("/api/games/advice", func(body map[string]json.RawMessage) (any, error) {
		adv, err := a.gameAdvice(str(body, "id"))
		if err != nil {
			return nil, err
		}
		return adv, nil
	})
	post("/api/open", func(body map[string]json.RawMessage) (any, error) {
		u := str(body, "url")
		if !strings.HasPrefix(u, "https://") || strings.ContainsAny(u, " \"\\") {
			return nil, errors.New("only web pages can be opened")
		}
		if err := openDefault(u); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})

	post("/api/game/return", func(body map[string]json.RawMessage) (any, error) {
		a.returnToGame(str(body, "then"))
		return map[string]bool{"ok": true}, nil
	})
	post("/api/game/close", func(body map[string]json.RawMessage) (any, error) {
		if err := a.closeGame(); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
	post("/api/game/dismiss", func(body map[string]json.RawMessage) (any, error) {
		a.dismissGame()
		return map[string]bool{"ok": true}, nil
	})

	mux.HandleFunc("/api/mediainfo", func(w http.ResponseWriter, r *http.Request) {
		p, kind := r.URL.Query().Get("path"), r.URL.Query().Get("kind")
		if st, err := os.Stat(p); err != nil || st.IsDir() || !hasExt(p, kinds[kind]) || (kind != "audio" && kind != "video") {
			fail(w, errors.New("not a media file"))
			return
		}
		writeJSON(w, a.mediaInfo(p, kind, r.URL.Query().Get("online") == "1"))
	})
	post("/api/mediainfo/search", func(body map[string]json.RawMessage) (any, error) {
		res, err := a.searchMedia(str(body, "kind"), strings.TrimSpace(str(body, "term")))
		if err != nil {
			return nil, err
		}
		return map[string]any{"results": res}, nil
	})
	post("/api/mediainfo/apply", func(body map[string]json.RawMessage) (any, error) {
		var c Candidate
		if err := json.Unmarshal(body["candidate"], &c); err != nil {
			return nil, err
		}
		p, kind := str(body, "path"), str(body, "kind")
		if _, err := os.Stat(p); err != nil || !hasExt(p, kinds[kind]) {
			return nil, errors.New("not a media file")
		}
		return a.applyMedia(p, kind, c), nil
	})
	post("/api/mediainfo/edit", func(body map[string]json.RawMessage) (any, error) {
		p, kind := str(body, "path"), str(body, "kind")
		if _, err := os.Stat(p); err != nil || !hasExt(p, kinds[kind]) {
			return nil, errors.New("not a media file")
		}
		var in MediaInfo
		if err := json.Unmarshal(body["info"], &in); err != nil {
			return nil, err
		}
		e := a.mediaInfo(p, kind, false)
		e.Title, e.Artist, e.Album, e.Year, e.Description = strings.TrimSpace(in.Title), strings.TrimSpace(in.Artist), strings.TrimSpace(in.Album), strings.TrimSpace(in.Year), strings.TrimSpace(in.Description)
		e.Manual, e.Online = true, true
		a.media.put(p, e)
		return e, nil
	})

	post("/api/games/remove", func(body map[string]json.RawMessage) (any, error) {
		id := str(body, "id")
		a.mu.Lock()
		out := a.cfg.Games[:0]
		for _, g := range a.cfg.Games {
			if g.ID != id {
				out = append(out, g)
			}
		}
		a.cfg.Games = out
		a.saveLocked()
		a.mu.Unlock()
		return nil, nil
	})

	post("/api/launch", func(body map[string]json.RawMessage) (any, error) {
		if err := a.launch(str(body, "id")); err != nil {
			return nil, err
		}
		return nil, nil
	})

	post("/api/capture/screenshot", func(body map[string]json.RawMessage) (any, error) {
		go a.screenshot()
		return map[string]bool{"ok": true}, nil
	})
	post("/api/capture/record", func(body map[string]json.RawMessage) (any, error) {
		go a.toggleRecording()
		return map[string]bool{"ok": true}, nil
	})
	post("/api/captures/delete", func(body map[string]json.RawMessage) (any, error) {
		p := filepath.Clean(str(body, "path"))
		if !strings.EqualFold(filepath.Dir(p), filepath.Clean(a.captureDir())) {
			return nil, errors.New("only files in the capture folder can be deleted here")
		}
		if err := os.Remove(p); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
	post("/api/reveal", func(body map[string]json.RawMessage) (any, error) {
		reveal(str(body, "path"))
		return map[string]bool{"ok": true}, nil
	})
	post("/api/template", func(body map[string]json.RawMessage) (any, error) {
		data, err := webFS.ReadFile("web/custom-template.css")
		if err != nil {
			return nil, err
		}
		dir, _ := os.UserHomeDir()
		if st, err := os.Stat(filepath.Join(dir, "Documents")); err == nil && st.IsDir() {
			dir = filepath.Join(dir, "Documents")
		}
		out := filepath.Join(dir, "lumen-custom-style.css")
		if _, err := os.Stat(out); err != nil { // never overwrite the user's edits
			if err := os.WriteFile(out, data, 0o644); err != nil {
				out = filepath.Join(a.dataDir, "lumen-custom-style.css")
				if err := os.WriteFile(out, data, 0o644); err != nil {
					return nil, err
				}
			}
		}
		return map[string]string{"path": out}, nil
	})
	post("/api/power", func(body map[string]json.RawMessage) (any, error) {
		act := str(body, "action")
		logf("power: %s", act)
		a.mu.Lock()
		a.saveLocked()
		a.mu.Unlock()
		if err := powerAction(act); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, nil
	})
	post("/api/quit", func(body map[string]json.RawMessage) (any, error) {
		a.broadcast(map[string]any{"type": "close-ui"})
		go func() { time.Sleep(500 * time.Millisecond); a.requestQuit() }()
		return map[string]bool{"ok": true}, nil
	})

	mux.HandleFunc("/api/captures", func(w http.ResponseWriter, r *http.Request) {
		dir := a.captureDir()
		ents, _ := os.ReadDir(dir)
		out := []map[string]any{}
		for _, e := range ents {
			kind := ""
			if hasExt(e.Name(), kinds["image"]) {
				kind = "image"
			} else if hasExt(e.Name(), kinds["video"]) {
				kind = "video"
			}
			info, err := e.Info()
			if kind == "" || err != nil || e.IsDir() {
				continue
			}
			out = append(out, map[string]any{"name": e.Name(), "path": filepath.Join(dir, e.Name()), "kind": kind, "size": info.Size(), "time": info.ModTime().Unix()})
		}
		sort.Slice(out, func(i, j int) bool { return out[i]["time"].(int64) > out[j]["time"].(int64) })
		writeJSON(w, out)
	})

	mux.HandleFunc("/api/media", func(w http.ResponseWriter, r *http.Request) {
		kind := r.URL.Query().Get("kind")
		a.mu.Lock()
		dirs := append([]string{}, a.cfg.Settings.VideoDirs...)
		if kind == "audio" {
			dirs = append([]string{}, a.cfg.Settings.MusicDirs...)
		} else {
			kind = "video"
		}
		a.mu.Unlock()
		out := []map[string]any{}
		seen := map[string]bool{}
		var walk func(dir string, depth int)
		walk = func(dir string, depth int) {
			ents, err := os.ReadDir(dir)
			if err != nil {
				return
			}
			for _, e := range ents {
				if len(out) >= 5000 {
					return
				}
				p := filepath.Join(dir, e.Name())
				if e.IsDir() {
					if depth < 5 && !strings.HasPrefix(e.Name(), ".") {
						walk(p, depth+1)
					}
				} else if hasExt(e.Name(), kinds[kind]) && !seen[p] {
					seen[p] = true
					out = append(out, map[string]any{"name": strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())), "path": p, "folder": filepath.Base(dir)})
				}
			}
		}
		for _, d := range dirs {
			walk(d, 0)
		}
		writeJSON(w, out)
	})

	mux.HandleFunc("/api/fs", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		exts := kinds[r.URL.Query().Get("kind")]
		type entry struct {
			Name string `json:"name"`
			Path string `json:"path"`
		}
		res := map[string]any{"path": p, "parent": "", "dirs": []entry{}, "files": []entry{}, "roots": false}
		if p == "" {
			res["dirs"] = func() []entry {
				out := []entry{}
				if home, err := os.UserHomeDir(); err == nil {
					for _, n := range []string{"Desktop", "Documents", "Downloads", "Music", "Pictures", "Videos"} {
						if st, err := os.Stat(filepath.Join(home, n)); err == nil && st.IsDir() {
							out = append(out, entry{n, filepath.Join(home, n)})
						}
					}
				}
				for _, d := range listDrives() {
					out = append(out, entry{d, d})
				}
				return out
			}()
			res["roots"] = true
			writeJSON(w, res)
			return
		}
		p = filepath.Clean(p)
		ents, err := os.ReadDir(p)
		if err != nil {
			fail(w, errors.New("that folder could not be opened"))
			return
		}
		res["path"] = p
		if parent := filepath.Dir(p); parent != p {
			res["parent"] = parent
		}
		dirs, files := []entry{}, []entry{}
		for _, e := range ents {
			n := e.Name()
			if strings.HasPrefix(n, ".") || strings.HasPrefix(n, "$") {
				continue
			}
			full := filepath.Join(p, n)
			isDir := e.IsDir()
			if e.Type()&os.ModeSymlink != 0 {
				if st, err := os.Stat(full); err == nil {
					isDir = st.IsDir()
				}
			}
			if isDir {
				dirs = append(dirs, entry{n, full})
			} else if hasExt(n, exts) {
				files = append(files, entry{n, full})
			}
		}
		byName := func(s []entry) {
			sort.Slice(s, func(i, j int) bool { return strings.ToLower(s[i].Name) < strings.ToLower(s[j].Name) })
		}
		byName(dirs)
		byName(files)
		res["dirs"], res["files"] = dirs, files
		writeJSON(w, res)
	})

	// Video thumbnails are made once by the interface and cached on disk.
	mux.HandleFunc("/api/thumb", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		st, err := os.Stat(p)
		if err != nil || st.IsDir() || !hasExt(p, kinds["video"]) {
			http.Error(w, "not a video", http.StatusBadRequest)
			return
		}
		sum := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d", p, st.Size(), st.ModTime().Unix())))
		dir := filepath.Join(a.dataDir, "thumbs")
		file := filepath.Join(dir, hex.EncodeToString(sum[:])+".jpg")
		if r.Method == http.MethodPost {
			data, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
			if err != nil || len(data) < 3 || data[0] != 0xFF || data[1] != 0xD8 {
				http.Error(w, "expected a JPEG", http.StatusBadRequest)
				return
			}
			os.MkdirAll(dir, 0o755)
			os.WriteFile(file, data, 0o644)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if _, err := os.Stat(file); err != nil {
			w.WriteHeader(http.StatusNoContent) // not made yet
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		http.ServeFile(w, r, file)
	})

	mux.HandleFunc("/api/file", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		ct, ok := mediaTypes[strings.ToLower(filepath.Ext(p))]
		if !ok {
			http.Error(w, "unsupported file type", http.StatusForbidden)
			return
		}
		f, err := os.Open(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || st.IsDir() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Cache-Control", "private, max-age=3600")
		http.ServeContent(w, r, "", st.ModTime(), f)
	})
}
