package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Game details (description, developer, genres, release date) and any missing
// artwork are looked up once on the Steam store, with Wikipedia as a fallback,
// and then kept in the library file and the art folder.

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

var (
	steamBase  = envOr("LUMEN_STEAM_BASE", "https://store.steampowered.com")
	steamCDN   = envOr("LUMEN_STEAM_CDN", "https://cdn.akamai.steamstatic.com")
	wikiBase   = envOr("LUMEN_WIKI_BASE", "https://en.wikipedia.org")
	itunesBase = envOr("LUMEN_ITUNES_BASE", "https://itunes.apple.com")
	netClient  = &http.Client{Timeout: 10 * time.Second}
	htmlTagRe  = regexp.MustCompile(`<[^>]*>`)
	parenRe    = regexp.MustCompile(`\s*\([^)]*\)`)
	camelRe    = regexp.MustCompile(`([a-z])([A-Z0-9])`)
	yearEndRe  = regexp.MustCompile(`\s*\b(19|20)\d\d$`)
	editionRe  = regexp.MustCompile(`(?i)\s*[-:]?\s*\b(game of the year|goty|definitive|deluxe|ultimate|complete|enhanced|remastered|special|anniversary|collector'?s|gold|premium|standard|digital|director'?s cut|legendary|royal|final cut)\b.*$`)
	symbolRe   = regexp.MustCompile(`[™®©]`)
)

type gameInfo struct {
	Description, Developer, Genres, Released string
	SteamID                                  int
	Cover, Hero, Logo                        []string // candidate image addresses, best first
	Shots                                    []shot   // screenshots, for backgrounds
	ReqMin, ReqRec                           string   // system requirements text
}

// Candidate is one search result the user can pick from.
type Candidate struct {
	Source      string `json:"source"` // steam | wikipedia | itunes
	Ref         string `json:"ref"`    // steam app id or wikipedia title
	Title       string `json:"title"`
	Sub         string `json:"sub"`
	Image       string `json:"image"`
	Art         string `json:"art"`
	Description string `json:"description"`
	Artist      string `json:"artist"`
	Album       string `json:"album"`
	Year        string `json:"year"`
	Genre       string `json:"genre"`
}

func httpGet(u string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Lumen/"+version+" (game launcher)")
	req.Header.Set("Accept-Language", "en")
	return netClient.Do(req)
}

func getJSON(u string, v any) error {
	resp, err := httpGet(u)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("server answered %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(v)
}

// ------------------------------------------------------------- title matching

var romans = map[string]string{"i": "1", "ii": "2", "iii": "3", "iv": "4", "v": "5", "vi": "6", "vii": "7", "viii": "8", "ix": "9", "x": "10"}
var stop = map[string]bool{"the": true, "a": true, "an": true, "of": true, "and": true, "edition": true}

func tokens(s string) []string {
	s = strings.ToLower(symbolRe.ReplaceAllString(s, ""))
	s = strings.ReplaceAll(s, "&", " and ")
	s = strings.ReplaceAll(s, "'", "")
	var out []string
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') }) {
		if d, ok := romans[w]; ok {
			w = d
		}
		if !stop[w] {
			out = append(out, w)
		}
	}
	return out
}

// similarity scores how alike two titles are, from 0 to 1.
func similarity(a, b string) float64 {
	ta, tb := tokens(a), tokens(b)
	if len(ta) == 0 || len(tb) == 0 {
		return 0
	}
	if strings.Join(ta, "") == strings.Join(tb, "") {
		return 1
	}
	set := map[string]bool{}
	for _, t := range tb {
		set[t] = true
	}
	n := 0
	for _, t := range ta {
		if set[t] {
			n++
		}
	}
	long := len(ta)
	if len(tb) > long {
		long = len(tb)
	}
	return float64(n) / float64(long)
}

// nameVariants gives the names worth searching for, best first.
func nameVariants(names ...string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(s string) {
		s = strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
		k := strings.ToLower(s)
		if len(letters(s)) >= 2 && !seen[k] {
			seen[k] = true
			out = append(out, s)
		}
	}
	for _, n := range names {
		n = symbolRe.ReplaceAllString(n, "")
		add(n)
		spaced := camelRe.ReplaceAllString(strings.NewReplacer("-", " ", "_", " ", ".", " ").Replace(n), "$1 $2")
		add(spaced)
		add(editionRe.ReplaceAllString(spaced, ""))
		add(yearEndRe.ReplaceAllString(editionRe.ReplaceAllString(spaced, ""), ""))
		add(parenRe.ReplaceAllString(spaced, ""))
	}
	return out
}

func cleanText(s string) string {
	s = html.UnescapeString(htmlTagRe.ReplaceAllString(s, " "))
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

// shorten trims text to whole sentences within max characters.
func shorten(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := s[:max]
	if i := strings.LastIndex(cut, ". "); i > max/3 {
		return cut[:i+1]
	}
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return cut + "…"
}

// ----------------------------------------------------------------- Steam

func searchSteam(term string) ([]Candidate, error) {
	var res struct {
		Items []struct {
			Type      string `json:"type"`
			Name      string `json:"name"`
			ID        int    `json:"id"`
			TinyImage string `json:"tiny_image"`
		} `json:"items"`
	}
	if err := getJSON(steamBase+"/api/storesearch/?l=english&cc=US&term="+url.QueryEscape(term), &res); err != nil {
		return nil, err
	}
	var out []Candidate
	for _, it := range res.Items {
		out = append(out, Candidate{Source: "steam", Ref: fmt.Sprint(it.ID), Title: it.Name, Sub: "Steam", Image: it.TinyImage})
	}
	return out, nil
}

func steamDetails(id string) (*gameInfo, error) {
	var raw map[string]struct {
		Success bool `json:"success"`
		Data    struct {
			Short       string                         `json:"short_description"`
			Developers  []string                       `json:"developers"`
			Header      string                         `json:"header_image"`
			Genres      []struct{ Description string } `json:"genres"`
			Release     struct{ Date string }          `json:"release_date"`
			PCReq       json.RawMessage                `json:"pc_requirements"`
			Screenshots []struct {
				Thumb string `json:"path_thumbnail"`
				Full  string `json:"path_full"`
			} `json:"screenshots"`
		} `json:"data"`
	}
	if err := getJSON(steamBase+"/api/appdetails?l=english&appids="+url.QueryEscape(id), &raw); err != nil {
		return nil, err
	}
	d, ok := raw[id]
	if !ok || !d.Success {
		return nil, nil
	}
	in := &gameInfo{Description: cleanText(d.Data.Short), Released: d.Data.Release.Date}
	in.ReqMin, in.ReqRec = parseSteamReq(d.Data.PCReq)
	fmt.Sscan(id, &in.SteamID)
	if len(d.Data.Developers) > 0 {
		in.Developer = d.Data.Developers[0]
	}
	var gs []string
	for i, g := range d.Data.Genres {
		if i < 3 {
			gs = append(gs, g.Description)
		}
	}
	in.Genres = strings.Join(gs, ", ")
	art := fmt.Sprintf("%s/steam/apps/%s/", steamCDN, id)
	in.Cover = []string{art + "library_600x900_2x.jpg", art + "library_600x900.jpg", d.Data.Header}
	// Steam's store-page background is pre-blurred, so it is never used.
	in.Hero = []string{art + "library_hero_2x.jpg", art + "library_hero.jpg"}
	for _, s := range d.Data.Screenshots {
		in.Shots = append(in.Shots, shot{s.Thumb, s.Full})
	}
	in.Logo = []string{art + "logo_2x.png", art + "logo.png"}
	return in, nil
}

// ------------------------------------------------------------- Wikipedia

type wikiSummary struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Extract     string `json:"extract"`
	Original    struct {
		Source string `json:"source"`
	} `json:"originalimage"`
	Thumb struct {
		Source string `json:"source"`
	} `json:"thumbnail"`
}

func searchWikiTitles(query string, n int) []string {
	var res struct {
		Query struct {
			Search []struct{ Title string } `json:"search"`
		} `json:"query"`
	}
	q := fmt.Sprintf("%s/w/api.php?action=query&list=search&format=json&srlimit=%d&srsearch=%s", wikiBase, n, url.QueryEscape(query))
	if getJSON(q, &res) != nil {
		return nil
	}
	var out []string
	for _, r := range res.Query.Search {
		out = append(out, r.Title)
	}
	return out
}

func wikiPage(title string) *wikiSummary {
	var s wikiSummary
	if getJSON(wikiBase+"/api/rest_v1/page/summary/"+url.PathEscape(strings.ReplaceAll(title, " ", "_")), &s) != nil || s.Type != "standard" {
		return nil
	}
	return &s
}

// wikiFind returns the best Wikipedia page for a name whose short description
// mentions one of the given words (for example "video game" or "film").
func wikiFind(name, hint string, words ...string) *wikiSummary {
	for _, t := range searchWikiTitles(name+" "+hint, 5) {
		if similarity(name, parenRe.ReplaceAllString(t, "")) < 0.6 {
			continue
		}
		s := wikiPage(t)
		if s == nil {
			continue
		}
		d := strings.ToLower(s.Description + " " + shorten(s.Extract, 200))
		for _, w := range words {
			if strings.Contains(d, w) {
				return s
			}
		}
	}
	return nil
}

func searchWikiCandidates(term, hint string, words ...string) []Candidate {
	var out []Candidate
	for _, t := range searchWikiTitles(term+" "+hint, 6) {
		s := wikiPage(t)
		if s == nil {
			continue
		}
		d := strings.ToLower(s.Description + " " + shorten(s.Extract, 200))
		ok := false
		for _, w := range words {
			ok = ok || strings.Contains(d, w)
		}
		if !ok {
			continue
		}
		img := s.Original.Source
		if img == "" {
			img = s.Thumb.Source
		}
		out = append(out, Candidate{Source: "wikipedia", Ref: s.Title, Title: s.Title, Sub: "Wikipedia · " + s.Description,
			Image: s.Thumb.Source, Art: img, Description: shorten(cleanText(s.Extract), 480)})
		if len(out) >= 4 {
			break
		}
	}
	return out
}

// -------------------------------------------------------------- downloads

// download saves the first address that returns an image and gives back the file path.
func download(cands []string, destNoExt string) string {
	for _, u := range cands {
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			continue
		}
		resp, err := httpGet(u)
		if err != nil {
			continue
		}
		ext := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}[strings.Split(resp.Header.Get("Content-Type"), ";")[0]]
		if resp.StatusCode != 200 || ext == "" {
			resp.Body.Close()
			continue
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		resp.Body.Close()
		if err != nil || len(data) < 1024 {
			continue
		}
		os.MkdirAll(filepath.Dir(destNoExt), 0o755)
		// A new name each time, so the interface never shows a cached old picture.
		file := fmt.Sprintf("%s-%d%s", destNoExt, time.Now().UnixNano()%1e9, ext)
		if os.WriteFile(file, data, 0o644) != nil {
			continue
		}
		olds, _ := filepath.Glob(destNoExt + "-*")
		for _, ext := range []string{".jpg", ".png", ".webp"} {
			olds = append(olds, destNoExt+ext)
		}
		for _, o := range olds {
			if o != file {
				os.Remove(o)
			}
		}
		return file
	}
	return ""
}

// ----------------------------------------------------------------- games

var lookupMu sync.Mutex // one online lookup at a time keeps us polite to the services

// autoArt reports whether a picture was downloaded by Lumen (and may be replaced).
func (a *App) autoArt(p string) bool {
	if p == "" {
		return true
	}
	// Pictures picked in the background chooser are the user's choice too.
	return strings.HasPrefix(filepath.Clean(p), filepath.Join(a.dataDir, "art")+string(filepath.Separator)) && !strings.Contains(filepath.Base(p), "-chosen")
}

func (a *App) gameByID(id string) (Game, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, x := range a.cfg.Games {
		if x.ID == id {
			return x, true
		}
	}
	return Game{}, false
}

// matchGame finds a game automatically: Steam first with several spellings
// of the name, then Wikipedia for at least a description.
func matchGame(g Game) (*gameInfo, error) {
	if g.SteamID != 0 && g.Store == "steam" { // imported from Steam: the id is exact
		if in, err := steamDetails(fmt.Sprint(g.SteamID)); err == nil && in != nil && in.SteamID != 0 {
			return in, nil
		}
	}
	names := []string{g.Name}
	if g.SearchName != "" {
		names = []string{g.SearchName}
	} else if pn := productName(g.Path); pn != "" {
		names = append(names, pn)
	}
	variants := nameVariants(names...)
	reached := false
	for _, v := range variants {
		cands, err := searchSteam(v)
		if err != nil {
			continue
		}
		reached = true
		best, bestScore := "", 0.0
		for i, c := range cands {
			sc := similarity(v, c.Title) - float64(i)*0.01
			if sc > bestScore {
				best, bestScore = c.Ref, sc
			}
		}
		if bestScore >= 0.66 {
			in, err := steamDetails(best)
			if err == nil && in != nil {
				return in, nil
			}
		}
	}
	for _, v := range variants[:min(2, len(variants))] {
		if s := wikiFind(v, "video game", "video game", "game"); s != nil {
			reached = true
			in := &gameInfo{Description: shorten(cleanText(s.Extract), 480)}
			if s.Original.Source != "" {
				in.Cover = []string{s.Original.Source} // usually box art: a cover, not a backdrop
			}
			return in, nil
		}
	}
	if !reached {
		return nil, errors.New("could not reach the internet to look up game details")
	}
	return &gameInfo{}, nil
}

// applyGameInfo stores looked-up details and downloads art for empty slots
// (or slots that only hold art Lumen downloaded earlier when replace is set).
func (a *App) applyGameInfo(id string, in *gameInfo, replace bool, searchName *string) bool {
	g, ok := a.gameByID(id)
	if !ok {
		return false
	}
	artDir := filepath.Join(a.dataDir, "art")
	slot := func(cur string) bool { return cur == "" || (replace && a.autoArt(cur)) }
	var cover, hero, logo string
	if slot(g.Cover) {
		cover = download(in.Cover, filepath.Join(artDir, g.ID+"-cover"))
	}
	if slot(g.Background) {
		hero = bestBackground(in, filepath.Join(artDir, g.ID+"-background"))
	}
	if slot(g.Logo) {
		logo = download(in.Logo, filepath.Join(artDir, g.ID+"-logo"))
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := range a.cfg.Games {
		c := &a.cfg.Games[i]
		if c.ID != id {
			continue
		}
		c.InfoFetched = time.Now().Unix()
		if searchName != nil {
			c.SearchName = *searchName
		}
		if in.SteamID != 0 {
			c.SteamID = in.SteamID
			c.ReqMin, c.ReqRec, c.ReqFetched = in.ReqMin, in.ReqRec, 1
		}
		if in.Description != "" {
			c.Description = in.Description
		}
		if in.SteamID != 0 || replace {
			c.Developer, c.Genres, c.Released = in.Developer, in.Genres, in.Released
		}
		if cover != "" {
			c.Cover = cover
		}
		if hero != "" {
			c.Background = hero
		}
		if logo != "" {
			c.Logo = logo
		} else if replace && in.SteamID != 0 && a.autoArt(c.Logo) {
			c.Logo = "" // a logo from a previous (wrong) match must not stay
		}
	}
	a.saveLocked()
	return in.Description != "" || in.SteamID != 0
}

// fetchInfo fills in a game's details from the internet. It runs once per game
// unless forced; the result (even "nothing found") is remembered.
func (a *App) fetchInfo(id string, force bool) (bool, error) {
	g, ok := a.gameByID(id)
	if !ok {
		return false, errors.New("game not found")
	}
	if g.InfoFetched != 0 && !force {
		return g.Description != "", nil
	}
	lookupMu.Lock()
	in, err := matchGame(g)
	lookupMu.Unlock()
	if err != nil {
		return false, err
	}
	return a.applyGameInfo(id, in, force, nil), nil
}

// searchGames lists matches for a name the user typed.
func searchGames(term string) ([]Candidate, error) {
	lookupMu.Lock()
	defer lookupMu.Unlock()
	var out []Candidate
	steam, err := searchSteam(term)
	if err == nil {
		out = append(out, steam...)
	}
	out = append(out, searchWikiCandidates(term, "video game", "video game")...)
	if err != nil && len(out) == 0 {
		return nil, errors.New("could not reach the internet to search")
	}
	if len(out) > 12 {
		out = out[:12]
	}
	return out, nil
}

// pickGame applies a search result the user chose.
func (a *App) pickGame(id string, c Candidate, term string) error {
	var in *gameInfo
	var err error
	lookupMu.Lock()
	if c.Source == "steam" {
		in, err = steamDetails(c.Ref)
	} else if s := wikiPage(c.Ref); s != nil {
		in = &gameInfo{Description: shorten(cleanText(s.Extract), 480)}
		if s.Original.Source != "" {
			in.Cover = []string{s.Original.Source} // usually box art: a cover, not a backdrop
		}
	}
	lookupMu.Unlock()
	if err != nil {
		return errors.New("could not reach the internet to load the details")
	}
	if in == nil {
		return errors.New("that result has no details")
	}
	a.applyGameInfo(id, in, true, &term)
	return nil
}
