package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Cover art and details for music and videos. Songs use the tags embedded in
// the file first; anything missing (and films/series) is looked up once on the
// iTunes Search API and Wikipedia. Everything is cached in media.json.

type MediaInfo struct {
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Artist      string `json:"artist"` // performer for music, director for films
	Album       string `json:"album"`
	Year        string `json:"year"`
	Genre       string `json:"genre"`
	Description string `json:"description"`
	Art         string `json:"art"`
	Online      bool   `json:"online"` // the online lookup has been done
	Manual      bool   `json:"manual"` // chosen or edited by the user: never overwritten
}

type mediaStore struct {
	mu    sync.Mutex
	path  string
	items map[string]*MediaInfo
	bios  map[string]string // artist name -> short biography ("" = looked up, none found)
	dirty bool
}

var (
	tvRe     = regexp.MustCompile(`(?i)^(.*?)[\s._-]+s(\d{1,2})[\s._-]?e(\d{1,3})`)
	yearRe   = regexp.MustCompile(`\b(19[2-9]\d|20[0-4]\d)\b`)
	junkRe   = regexp.MustCompile(`(?i)\b(2160p|1080p|720p|576p|480p|4k|uhd|bluray|blu-ray|brrip|bdrip|webrip|web-dl|webdl|web|hdrip|dvdrip|dvdscr|hdtv|x264|x265|h264|h265|hevc|avc|aac|ac3|dts|ddp?5\.?1|atmos|yify|yts|rarbg|proper|repack|extended|unrated|remux|10bit|hdr|imax|multi|subs?)\b.*$`)
	brackRe  = regexp.MustCompile(`\s*[\[{][^\]}]*[\]}]`)
	trackNo  = regexp.MustCompile(`^\d{1,3}[\s.\-_)]+`)
	artSize  = regexp.MustCompile(`\d+x\d+bb`)
	lastCall time.Time
)

func (a *App) loadMedia() {
	a.media = &mediaStore{path: filepath.Join(a.dataDir, "media.json"), items: map[string]*MediaInfo{}, bios: map[string]string{}}
	if b, err := os.ReadFile(a.media.path); err == nil {
		var disk struct {
			Items map[string]*MediaInfo `json:"items"`
			Bios  map[string]string     `json:"bios"`
		}
		if json.Unmarshal(b, &disk) == nil {
			if disk.Items != nil {
				a.media.items = disk.Items
			}
			if disk.Bios != nil {
				a.media.bios = disk.Bios
			}
		}
	}
	go func() { // write changes in batches
		for range time.Tick(2 * time.Second) {
			a.media.flush()
		}
	}()
}

func (m *mediaStore) flush() {
	m.mu.Lock()
	if !m.dirty {
		m.mu.Unlock()
		return
	}
	m.dirty = false
	b, _ := json.Marshal(map[string]any{"items": m.items, "bios": m.bios})
	m.mu.Unlock()
	tmp := m.path + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, m.path)
	}
}

func (m *mediaStore) get(p string) (MediaInfo, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e, ok := m.items[p]; ok {
		return *e, true
	}
	return MediaInfo{}, false
}

func (m *mediaStore) put(p string, e MediaInfo) {
	m.mu.Lock()
	m.items[p] = &e
	m.dirty = true
	m.mu.Unlock()
}

func pathKey(p string) string {
	s := sha1.Sum([]byte(strings.ToLower(p)))
	return hex.EncodeToString(s[:8])
}

func titleCase(s string) string {
	w := strings.Fields(s)
	for i, x := range w {
		if strings.ToLower(x) == x && len(x) > 0 {
			w[i] = strings.ToUpper(x[:1]) + x[1:]
		}
	}
	return strings.Join(w, " ")
}

// parseVideoName guesses a title, year and episode from a file name such as
// "The.Matrix.1999.1080p.BluRay.x264.mkv" or "Show.Name.S01E02.720p.mkv".
func parseVideoName(p string) (title, year, show string, season, episode int) {
	n := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	n = brackRe.ReplaceAllString(n, " ")
	if m := tvRe.FindStringSubmatch(n); m != nil {
		show = titleCase(strings.TrimSpace(sepRe.ReplaceAllString(m[1], " ")))
		season, _ = strconv.Atoi(m[2])
		episode, _ = strconv.Atoi(m[3])
		return fmt.Sprintf("%s · S%02dE%02d", show, season, episode), "", show, season, episode
	}
	n = sepRe.ReplaceAllString(n, " ")
	if ms := yearRe.FindAllStringIndex(n, -1); len(ms) > 0 {
		for i := len(ms) - 1; i >= 0; i-- {
			if ms[i][0] > 0 {
				year = n[ms[i][0]:ms[i][1]]
				n = n[:ms[i][0]]
				break
			}
		}
	}
	n = junkRe.ReplaceAllString(n, "")
	n = strings.TrimRight(strings.TrimSpace(parenRe.ReplaceAllString(n, "")), " ([{-–—")
	if n == "" {
		n = strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	}
	return titleCase(spaceRe.ReplaceAllString(n, " ")), year, "", 0, 0
}

// parseAudioName reads "Artist - Title" style file names.
func parseAudioName(p string) (artist, title string) {
	n := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	n = strings.TrimSpace(trackNo.ReplaceAllString(strings.ReplaceAll(n, "_", " "), ""))
	if a, t, ok := strings.Cut(n, " - "); ok && strings.TrimSpace(a) != "" && strings.TrimSpace(t) != "" {
		return strings.TrimSpace(trackNo.ReplaceAllString(a, "")), strings.TrimSpace(t)
	}
	return "", n
}

// localInfo builds what can be known without the internet.
func (a *App) localInfo(p, kind string) MediaInfo {
	e := MediaInfo{Kind: kind}
	if kind == "video" {
		e.Title, e.Year, _, _, _ = parseVideoName(p)
		return e
	}
	e.Artist, e.Title = parseAudioName(p)
	t := readTags(p)
	if t.Title != "" {
		e.Title = t.Title
	}
	if t.Artist != "" {
		e.Artist = t.Artist
	}
	e.Album, e.Year, e.Genre = t.Album, t.Year, t.Genre
	if t.Pic != nil {
		ext := ".jpg"
		if strings.Contains(t.PicMime, "png") {
			ext = ".png"
		}
		file := filepath.Join(a.dataDir, "media-art", pathKey(p)+"-tag"+ext)
		os.MkdirAll(filepath.Dir(file), 0o755)
		if os.WriteFile(file, t.Pic, 0o644) == nil {
			e.Art = file
		}
	}
	return e
}

// ----------------------------------------------------------------- iTunes

type itunesItem struct {
	Kind        string `json:"kind"`
	WrapperType string `json:"wrapperType"`
	TrackName   string `json:"trackName"`
	Collection  string `json:"collectionName"`
	Artist      string `json:"artistName"`
	Genre       string `json:"primaryGenreName"`
	Released    string `json:"releaseDate"`
	Art         string `json:"artworkUrl100"`
	Long        string `json:"longDescription"`
	Short       string `json:"shortDescription"`
	Desc        string `json:"description"`
}

func (it itunesItem) name() string {
	if it.TrackName != "" {
		return it.TrackName
	}
	return it.Collection
}
func (it itunesItem) year() string {
	if len(it.Released) >= 4 {
		return it.Released[:4]
	}
	return ""
}
func (it itunesItem) about() string {
	for _, d := range []string{it.Long, it.Desc, it.Short} {
		if d != "" {
			return shorten(cleanText(d), 600)
		}
	}
	return ""
}
func (it itunesItem) art(size string) string { return artSize.ReplaceAllString(it.Art, size) }

func searchITunes(term, media, entity string) ([]itunesItem, error) {
	// Apple allows roughly 20 searches a minute; keep a polite gap.
	if wait := 2500*time.Millisecond - time.Since(lastCall); wait > 0 {
		time.Sleep(wait)
	}
	lastCall = time.Now()
	var res struct {
		Results []itunesItem `json:"results"`
	}
	u := fmt.Sprintf("%s/search?country=US&limit=10&media=%s&entity=%s&term=%s", itunesBase, media, entity, url.QueryEscape(term))
	if err := getJSON(u, &res); err != nil {
		return nil, err
	}
	return res.Results, nil
}

func (it itunesItem) candidate(kind string) Candidate {
	c := Candidate{Source: "itunes", Title: it.name(), Image: it.art("200x200bb"), Description: it.about(), Year: it.year(), Genre: it.Genre, Artist: it.Artist}
	if kind == "audio" {
		c.Album, c.Art = it.Collection, it.art("600x600bb")
		c.Sub = strings.Trim(it.Artist+" — "+it.Collection+" · "+c.Year, " —·")
	} else {
		c.Art = it.art("1000x1000bb")
		label := "Film"
		if it.WrapperType == "collection" {
			label = "TV"
		}
		c.Sub = strings.Trim(label+" · "+c.Year+" · "+it.Genre, " ·")
	}
	return c
}

// -------------------------------------------------------------- lookups

func (a *App) artistBio(name string) string {
	if name == "" {
		return ""
	}
	k := strings.ToLower(name)
	a.media.mu.Lock()
	bio, ok := a.media.bios[k]
	a.media.mu.Unlock()
	if ok {
		return bio
	}
	if s := wikiFind(name, "musician", "singer", "band", "rapper", "musician", "group", "duo", "dj", "composer", "producer", "songwriter", "music"); s != nil {
		bio = shorten(cleanText(s.Extract), 480)
	}
	a.media.mu.Lock()
	a.media.bios[k] = bio
	a.media.dirty = true
	a.media.mu.Unlock()
	return bio
}

// onlineInfo fills gaps in e from the internet. It returns false when no
// service could be reached at all (so it is tried again another time).
func (a *App) onlineInfo(p string, e *MediaInfo) bool {
	lookupMu.Lock()
	defer lookupMu.Unlock()
	artFile := filepath.Join(a.dataDir, "media-art", pathKey(p))
	if e.Kind == "audio" {
		reached := true
		if e.Art == "" || e.Genre == "" || e.Album == "" {
			res, err := searchITunes(strings.TrimSpace(e.Artist+" "+e.Title), "music", "song")
			if err != nil {
				reached = false
			}
			for _, it := range res {
				if similarity(e.Title, it.TrackName) < 0.6 || (e.Artist != "" && similarity(e.Artist, it.Artist) < 0.5) || (e.Artist == "" && similarity(e.Title, it.TrackName) < 0.85) {
					continue
				}
				if e.Artist == "" {
					e.Artist = it.Artist
				}
				if e.Album == "" {
					e.Album = it.Collection
				}
				if e.Year == "" {
					e.Year = it.year()
				}
				if e.Genre == "" {
					e.Genre = it.Genre
				}
				if e.Art == "" {
					e.Art = download([]string{it.art("600x600bb")}, artFile)
				}
				break
			}
		}
		if e.Description == "" {
			e.Description = a.artistBio(e.Artist)
		}
		return reached
	}

	title, year, show, season, _ := parseVideoName(p)
	if e.Title != "" && show == "" {
		title = e.Title
	}
	if show != "" {
		res, err := searchITunes(show, "tvShow", "tvSeason")
		if err != nil {
			return false
		}
		want := fmt.Sprintf("season %d", season)
		var best *itunesItem
		for i, it := range res {
			name, _, _ := strings.Cut(it.Collection, ",")
			if similarity(show, name) < 0.66 {
				continue
			}
			if best == nil || strings.Contains(strings.ToLower(it.Collection), want) {
				best = &res[i]
			}
			if strings.Contains(strings.ToLower(it.Collection), want) {
				break
			}
		}
		if best != nil {
			e.Genre, e.Year = best.Genre, best.year()
			e.Description = best.about()
			e.Art = download([]string{best.art("1000x1000bb")}, artFile)
		}
		if e.Description == "" {
			if s := wikiFind(show, "TV series", "television", "series", "show"); s != nil {
				e.Description = shorten(cleanText(s.Extract), 600)
			}
		}
		return true
	}

	res, err := searchITunes(title, "movie", "movie")
	if err != nil {
		return false
	}
	var best *itunesItem
	bestScore := 0.0
	for i, it := range res {
		sc := similarity(title, it.TrackName)
		if year != "" && it.year() != "" {
			y1, _ := strconv.Atoi(year)
			y2, _ := strconv.Atoi(it.year())
			if y1-y2 > 1 || y2-y1 > 1 {
				sc -= 0.5
			}
		}
		if sc > bestScore {
			best, bestScore = &res[i], sc
		}
	}
	if best != nil && bestScore >= 0.66 {
		e.Title, e.Artist, e.Genre, e.Description = best.TrackName, best.Artist, best.Genre, best.about()
		if e.Year = best.year(); e.Year == "" {
			e.Year = year
		}
		e.Art = download([]string{best.art("1000x1000bb")}, artFile)
		return true
	}
	if s := wikiFind(strings.TrimSpace(title+" "+year), "film", "film", "movie", "documentary"); s != nil {
		e.Description = shorten(cleanText(s.Extract), 600)
		if s.Original.Source != "" {
			e.Art = download([]string{s.Original.Source}, artFile)
		}
	}
	return true
}

// mediaInfo returns what is known about a file, looking it up once if asked.
func (a *App) mediaInfo(p, kind string, online bool) MediaInfo {
	e, ok := a.media.get(p)
	if !ok || e.Kind != kind {
		e = a.localInfo(p, kind)
		a.media.put(p, e)
	}
	a.mu.Lock()
	allowed := a.cfg.Settings.OnlineInfo
	a.mu.Unlock()
	if online && allowed && !e.Online && !e.Manual {
		if a.onlineInfo(p, &e) {
			e.Online = true
		}
		a.media.put(p, e)
	}
	return e
}

func (a *App) searchMedia(kind, term string) ([]Candidate, error) {
	lookupMu.Lock()
	defer lookupMu.Unlock()
	var out []Candidate
	var firstErr error
	if kind == "audio" {
		res, err := searchITunes(term, "music", "song")
		firstErr = err
		for _, it := range res {
			out = append(out, it.candidate(kind))
		}
	} else {
		res, err := searchITunes(term, "movie", "movie")
		firstErr = err
		for _, it := range res {
			out = append(out, it.candidate(kind))
		}
		if tv, err := searchITunes(term, "tvShow", "tvSeason"); err == nil {
			for i, it := range tv {
				if i < 4 {
					out = append(out, it.candidate(kind))
				}
			}
		}
		out = append(out, searchWikiCandidates(term, "film", "film", "movie", "series", "documentary")...)
	}
	if firstErr != nil && len(out) == 0 {
		return nil, errors.New("could not reach the internet to search")
	}
	return out, nil
}

func (a *App) applyMedia(p, kind string, c Candidate) MediaInfo {
	e := a.mediaInfo(p, kind, false)
	e.Title, e.Year, e.Genre, e.Online, e.Manual = c.Title, c.Year, c.Genre, true, true
	if c.Description != "" || kind == "video" {
		e.Description = c.Description
	}
	if kind == "audio" {
		e.Artist, e.Album = c.Artist, c.Album
		if e.Description == "" {
			lookupMu.Lock()
			e.Description = a.artistBio(e.Artist)
			lookupMu.Unlock()
		}
	} else {
		e.Artist = c.Artist
	}
	if art := download([]string{c.Art, c.Image}, filepath.Join(a.dataDir, "media-art", pathKey(p))); art != "" {
		e.Art = art
	}
	a.media.put(p, e)
	return e
}
