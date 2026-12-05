package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Free background music. Tracks come from Openverse, an open catalogue of
// freely licensed media, and only public-domain ones are offered: CC0 and the
// Public Domain Mark. Anything under any other licence, or that looks like a
// cover or remix of someone else's song, is filtered out.

var (
	openverseBase = envOr("LUMEN_OPENVERSE_BASE", "https://api.openverse.org")
	notOriginal   = regexp.MustCompile(`(?i)\b(cover|remix|karaoke|tribute|parody|ost|soundtrack from|theme from|in the style of|sample pack)\b`)
	notMusic      = regexp.MustCompile(`(?i)\b(sfx|foley|field recording|sound ?effects?|footsteps?|traffic|crowd|streets?|door|one[- ]?shot|single note|test tone)\b`)
	freeMu        sync.Mutex
	freeSeen      = map[string]FreeTrack{} // tracks found by searches; only these can be downloaded
	lastFreeErr   string

	// Openverse lets anonymous apps make about one request a second and
	// answers 429 beyond that, so requests are spaced out and cached.
	ovMu      sync.Mutex
	ovLast    time.Time
	ovCache   = map[string]ovCached{}
	ovClient  = &http.Client{Timeout: 25 * time.Second}
	ovSpacing = 1100 * time.Millisecond
	dlIdle    = 20 * time.Second // a download that stalls this long is abandoned
	dlDialer  = &net.Dialer{Timeout: 15 * time.Second}
	dlClient  = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: dlDialer.DialContext, TLSHandshakeTimeout: 15 * time.Second, ResponseHeaderTimeout: 30 * time.Second}}
)

type ovCached struct {
	at  time.Time
	raw json.RawMessage
}

// openverseGet fetches one Openverse page, spacing requests a little over a
// second apart, retrying once after a 429 and caching answers for 30 minutes.
func openverseGet(u string) (json.RawMessage, error) {
	ovMu.Lock()
	defer ovMu.Unlock()
	if c, ok := ovCache[u]; ok && time.Since(c.at) < 30*time.Minute {
		return c.raw, nil
	}
	var lastErr error
	for try := 0; try < 3; try++ {
		if wait := ovSpacing - time.Since(ovLast); wait > 0 {
			time.Sleep(wait)
		}
		ovLast = time.Now()
		req, _ := http.NewRequest(http.MethodGet, u, nil)
		req.Header.Set("User-Agent", "Lumen/"+version+" (game launcher)")
		resp, err := ovClient.Do(req)
		if err != nil {
			lastErr = errors.New("no answer from the catalogue; check your internet connection")
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		switch {
		case resp.StatusCode == 429:
			lastErr = errors.New("the catalogue is busy; try again in a minute")
			wait := 3 * time.Second
			if s, e := strconv.Atoi(resp.Header.Get("Retry-After")); e == nil && s > 0 && s <= 10 {
				wait = time.Duration(s) * time.Second
			}
			time.Sleep(wait)
			continue
		case resp.StatusCode >= 500:
			lastErr = fmt.Errorf("the catalogue had a problem (%d)", resp.StatusCode)
			time.Sleep(time.Second)
			continue
		case resp.StatusCode != 200:
			return nil, fmt.Errorf("the catalogue refused the search (%d)", resp.StatusCode)
		case err != nil:
			lastErr = errors.New("the answer was cut off")
			continue
		}
		var pg struct {
			Results json.RawMessage `json:"results"`
		}
		if err := json.Unmarshal(body, &pg); err != nil {
			return nil, errors.New("the catalogue sent an unexpected answer")
		}
		ovCache[u] = ovCached{time.Now(), pg.Results}
		return pg.Results, nil
	}
	return nil, lastErr
}

type FreeTrack struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Creator  string `json:"creator"`
	License  string `json:"license"` // "CC0" or "Public domain"
	Seconds  int    `json:"seconds"`
	URL      string `json:"url"`
	Page     string `json:"page"`
	Source   string `json:"source"`
	FileType string `json:"filetype"`
	Saved    string `json:"saved,omitempty"` // path on disk once downloaded
}

func searchFreeMusic(q string) ([]FreeTrack, error) {
	if strings.TrimSpace(q) == "" {
		q = "ambient"
	}
	var res struct {
		Results []audioItem
	}
	// Openverse leaves its "music" category empty for most public-domain
	// tracks, so search for "<mood> music" and screen out clips and effects here.
	if !strings.Contains(strings.ToLower(q), "music") {
		q += " music"
	}
	for page := 1; page <= 2; page++ {
		u := fmt.Sprintf("%s/v1/audio/?q=%s&license=cc0,pdm&page_size=20&page=%d", openverseBase, url.QueryEscape(q), page)
		raw, err := openverseGet(u)
		if err != nil {
			lastFreeErr = err.Error()
			logf("free music search %q page %d: %v", q, page, err)
			if page == 1 {
				return nil, errors.New("Could not search the free music catalogue: " + err.Error())
			}
			break // keep what page 1 found
		}
		var part []json.RawMessage
		json.Unmarshal(raw, &part)
		for _, item := range part {
			var a audioItem
			if json.Unmarshal(item, &a) == nil {
				res.Results = append(res.Results, a)
			}
		}
		if len(part) < 20 {
			break
		}
	}
	out := []FreeTrack{}
	freeMu.Lock()
	defer freeMu.Unlock()
	for _, r := range res.Results {
		lic := strings.ToLower(r.License)
		if lic != "cc0" && lic != "pdm" { // public domain only
			continue
		}
		if r.Mature || !(strings.HasPrefix(r.URL, "https://") || strings.HasPrefix(r.URL, "http://")) {
			continue
		}
		ft := strings.ToLower(r.FileType)
		if ft == "" {
			ft = strings.TrimPrefix(strings.ToLower(filepath.Ext(strings.Split(r.URL, "?")[0])), ".")
		}
		if ft != "mp3" && ft != "ogg" && ft != "wav" && ft != "flac" && ft != "m4a" && ft != "opus" {
			continue
		}
		secs := int(r.Duration / 1000)
		if secs < 60 { // too short (or unknown length) to be background music
			continue
		}
		text := r.Title
		for _, t := range r.Tags {
			text += " " + t.Name
		}
		if notOriginal.MatchString(text) || notMusic.MatchString(text) {
			continue
		}
		label := "CC0"
		if lic == "pdm" {
			label = "Public domain"
		}
		src := r.Source
		if src == "" {
			src = r.Provider
		}
		t := FreeTrack{ID: r.ID, Title: strings.TrimSpace(r.Title), Creator: strings.TrimSpace(r.Creator), License: label, Seconds: secs, URL: r.URL, Page: r.Landing, Source: src, FileType: ft}
		if t.Title == "" {
			t.Title = "Untitled"
		}
		freeSeen[t.ID] = t
		if p := freeFile(freeDir, t); fileExists(p) {
			t.Saved = p
		}
		out = append(out, t)
	}
	return out, nil
}

var unsafeName = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]+`)

var freeDir string // set at start-up: <data>/Free music

func freeFile(dir string, t FreeTrack) string {
	name := strings.TrimSpace(unsafeName.ReplaceAllString(t.Title, " "))
	if len(name) > 80 {
		name = name[:80]
	}
	short := t.ID
	if len(short) > 8 {
		short = short[:8]
	}
	return filepath.Join(dir, name+" - "+short+"."+t.FileType)
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Size() > 0
}

// Download jobs run in the background, so closing the music browser does
// not stop them. Progress is sent to the interface as "dl" events.
type DLJob struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	By    string `json:"by"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	State string `json:"state"` // downloading | done | failed
	Error string `json:"error,omitempty"`
	Path  string `json:"path,omitempty"`
}

var (
	dlMu   sync.Mutex
	dlJobs = map[string]*DLJob{}
	dlSeq  []string // order the jobs were started in
)

func (a *App) dlBroadcast(j *DLJob) {
	dlMu.Lock()
	c := *j
	dlMu.Unlock()
	a.broadcast(map[string]any{"type": "dl", "job": c})
}

// downloadList returns the jobs, newest first, without finished ones older
// than ten minutes.
func downloadList() []DLJob {
	dlMu.Lock()
	defer dlMu.Unlock()
	out := []DLJob{}
	for i := len(dlSeq) - 1; i >= 0; i-- {
		if j := dlJobs[dlSeq[i]]; j != nil {
			out = append(out, *j)
		}
	}
	return out
}

// startFreeDownload begins downloading a track found by an earlier search.
func (a *App) startFreeDownload(id string) (*DLJob, error) {
	freeMu.Lock()
	t, ok := freeSeen[id]
	freeMu.Unlock()
	if !ok {
		return nil, errors.New("search for the track again, then try once more")
	}
	dlMu.Lock()
	if j := dlJobs[id]; j != nil && j.State == "downloading" {
		c := *j
		dlMu.Unlock()
		return &c, nil
	}
	j := &DLJob{ID: id, Title: t.Title, By: t.Creator, State: "downloading"}
	if dlJobs[id] == nil {
		dlSeq = append(dlSeq, id)
	}
	dlJobs[id] = j
	dlMu.Unlock()
	safeGo("download", func() {
		var last time.Time
		p, err := a.downloadFreeTrack(t, func(done, total int64) {
			dlMu.Lock()
			j.Done, j.Total = done, total
			dlMu.Unlock()
			if time.Since(last) > 250*time.Millisecond {
				last = time.Now()
				a.dlBroadcast(j)
			}
		})
		dlMu.Lock()
		if err != nil {
			j.State, j.Error = "failed", err.Error()
		} else {
			j.State, j.Path = "done", p
			if j.Total <= 0 {
				j.Total = j.Done
			}
		}
		dlMu.Unlock()
		a.dlBroadcast(j)
	})
	c := *j
	return &c, nil
}

// deleteFreeTrack removes a saved track, its credit and its place in the
// background playlist.
func (a *App) deleteFreeTrack(id string) error {
	freeMu.Lock()
	t, ok := freeSeen[id]
	freeMu.Unlock()
	file := ""
	if ok {
		file = freeFile(freeDir, t)
	}
	credits := map[string]FreeTrack{}
	cf := filepath.Join(freeDir, "credits.json")
	if b, err := os.ReadFile(cf); err == nil {
		json.Unmarshal(b, &credits)
	}
	for name, c := range credits {
		if c.ID == id {
			file = filepath.Join(freeDir, name)
			delete(credits, name)
		}
	}
	if file == "" {
		return errors.New("that track is not saved")
	}
	if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
		return errors.New("could not delete the file; it may be playing in another app")
	}
	if b, err := json.MarshalIndent(credits, "", "  "); err == nil {
		os.WriteFile(cf, b, 0o644)
	}
	a.mu.Lock()
	s := &a.cfg.Settings
	var keep []string
	for _, p := range s.AmbienceList {
		if !strings.EqualFold(p, file) {
			keep = append(keep, p)
		}
	}
	s.AmbienceList = keep
	if strings.EqualFold(s.Ambience, file) {
		s.Ambience = ""
	}
	a.normalize()
	a.saveLocked()
	a.mu.Unlock()
	dlMu.Lock()
	delete(dlJobs, id)
	dlMu.Unlock()
	return nil
}

// downloadFreeTrack saves a track into Lumen's own music folder and records
// where it came from and its licence.
func (a *App) downloadFreeTrack(t FreeTrack, progress func(done, total int64)) (string, error) {
	dir := freeDir
	os.MkdirAll(dir, 0o755)
	file := freeFile(dir, t)
	if fileExists(file) {
		if st, err := os.Stat(file); err == nil {
			progress(st.Size(), st.Size())
		}
		return file, nil
	}
	if err := downloadTo(t.URL, file, progress); err != nil {
		lastFreeErr = err.Error()
		logf("free music download %s (%s): %v", t.ID, t.URL, err)
		return "", errors.New("Could not download “" + t.Title + "”: " + err.Error())
	}

	// credits.json: title, creator, licence and source page for every track.
	credits := map[string]FreeTrack{}
	cf := filepath.Join(dir, "credits.json")
	if b, err := os.ReadFile(cf); err == nil {
		json.Unmarshal(b, &credits)
	}
	credits[filepath.Base(file)] = t
	if b, err := json.MarshalIndent(credits, "", "  "); err == nil {
		os.WriteFile(cf, b, 0o644)
	}

	// Make the folder part of the music library.
	a.mu.Lock()
	has := false
	for _, d := range a.cfg.Settings.MusicDirs {
		has = has || strings.EqualFold(d, dir)
	}
	if !has {
		a.cfg.Settings.MusicDirs = append(a.cfg.Settings.MusicDirs, dir)
		a.saveLocked()
	}
	a.mu.Unlock()
	return file, nil
}

type audioItem struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Creator  string  `json:"creator"`
	License  string  `json:"license"`
	URL      string  `json:"url"`
	Landing  string  `json:"foreign_landing_url"`
	Source   string  `json:"source"`
	Provider string  `json:"provider"`
	FileType string  `json:"filetype"`
	Duration float64 `json:"duration"` // milliseconds
	Mature   bool    `json:"mature"`
	Tags     []struct {
		Name string `json:"name"`
	} `json:"tags"`
}

// stallReader fails a read that waits longer than the idle limit, so a slow
// but steady download can take as long as it needs while a dead one ends.
type stallReader struct {
	r     io.Reader
	timer *time.Timer
	idle  time.Duration
}

func (s *stallReader) Read(p []byte) (int, error) {
	s.timer.Reset(s.idle)
	return s.r.Read(p)
}

// downloadTo saves u to file via a .part file. There is no overall time
// limit (music files are several megabytes); only a stalled connection is
// given up on.
func downloadTo(u, file string, progress func(done, total int64)) error {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return errors.New("the link is not valid")
	}
	req.Header.Set("User-Agent", "Lumen/"+version+" (game launcher; https://github.com/)")
	resp, err := dlClient.Do(req)
	if err != nil {
		return errors.New("its website did not answer; check your internet connection")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == 404 || resp.StatusCode == 410:
		return errors.New("the file is no longer on its website; pick another track")
	case resp.StatusCode == 403 || resp.StatusCode == 401:
		return errors.New("its website refused the download; pick another track")
	case resp.StatusCode == 429:
		return errors.New("its website is busy; try again in a minute")
	case resp.StatusCode != 200:
		return fmt.Errorf("its website answered %d", resp.StatusCode)
	}
	if ct := strings.ToLower(resp.Header.Get("Content-Type")); strings.HasPrefix(ct, "text/html") {
		return errors.New("its website sent a web page instead of the audio file; pick another track")
	}
	tmp := file + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return errors.New("could not write to Lumen's music folder")
	}
	timer := time.AfterFunc(dlIdle, func() { resp.Body.Close() })
	if progress == nil {
		progress = func(int64, int64) {}
	}
	progress(0, resp.ContentLength)
	n, err := io.Copy(&progressWriter{w: f, total: resp.ContentLength, fn: progress}, io.LimitReader(&stallReader{resp.Body, timer, dlIdle}, 150<<20))
	timer.Stop()
	f.Close()
	if err != nil {
		os.Remove(tmp)
		return errors.New("the download stopped part way; try again")
	}
	if n < 10<<10 || (resp.ContentLength > 0 && n < resp.ContentLength) {
		os.Remove(tmp)
		return errors.New("the download was incomplete; try again")
	}
	os.Remove(file)
	if err := os.Rename(tmp, file); err != nil {
		os.Remove(tmp)
		return errors.New("could not save the file in Lumen's music folder")
	}
	return nil
}

type progressWriter struct {
	w     io.Writer
	n     int64
	total int64
	fn    func(done, total int64)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	k, err := p.w.Write(b)
	p.n += int64(k)
	p.fn(p.n, p.total)
	return k, err
}
