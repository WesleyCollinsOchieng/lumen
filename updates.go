package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const releasesAPI = "https://api.github.com/repos/WesleyCollinsOchieng/lumen/releases/latest"

// UpdateInfo describes the newest published release, when it is newer than
// the running copy.
type UpdateInfo struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	Notes   string `json:"notes"`
	Checked int64  `json:"checked"`
	Newer   bool   `json:"newer"`
}

var (
	updateMu   sync.Mutex
	lastUpdate UpdateInfo
)

// newerVersion reports whether version a (like "2.1.0" or "v2.1") is newer than b.
func newerVersion(a, b string) bool {
	parse := func(v string) [3]int {
		var out [3]int
		v = strings.TrimPrefix(strings.TrimSpace(v), "v")
		if i := strings.IndexAny(v, "-+ "); i >= 0 {
			v = v[:i]
		}
		for i, p := range strings.SplitN(v, ".", 3) {
			out[i], _ = strconv.Atoi(p)
		}
		return out
	}
	x, y := parse(a), parse(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

func (a *App) checkForUpdate() (UpdateInfo, error) {
	req, _ := http.NewRequest("GET", releasesAPI, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Lumen/"+version)
	c := &http.Client{Timeout: 15 * time.Second}
	res, err := c.Do(req)
	if err != nil {
		return UpdateInfo{}, err
	}
	defer res.Body.Close()
	var rel struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Body    string `json:"body"`
		Draft   bool   `json:"draft"`
		Pre     bool   `json:"prerelease"`
	}
	info := UpdateInfo{Checked: time.Now().Unix()}
	if res.StatusCode == 200 && json.NewDecoder(res.Body).Decode(&rel) == nil && !rel.Draft && !rel.Pre && strings.HasPrefix(rel.HTMLURL, "https://github.com/") {
		info.Version = strings.TrimPrefix(rel.TagName, "v")
		info.URL = rel.HTMLURL
		info.Notes = rel.Body
		if len(info.Notes) > 1200 {
			info.Notes = info.Notes[:1200]
		}
		info.Newer = newerVersion(info.Version, version)
	}
	updateMu.Lock()
	lastUpdate = info
	updateMu.Unlock()
	return info, nil
}

// watchUpdates checks shortly after start and then once a day, and tells the
// interface when a newer Lumen has been published.
func (a *App) watchUpdates() {
	time.Sleep(25 * time.Second)
	told := ""
	for {
		a.mu.Lock()
		on := a.cfg.Settings.CheckUpdates
		a.mu.Unlock()
		if on {
			if info, err := a.checkForUpdate(); err == nil && info.Newer && info.Version != told {
				told = info.Version
				a.broadcast(map[string]any{"type": "update", "version": info.Version, "url": info.URL})
			}
		}
		time.Sleep(24 * time.Hour)
	}
}
