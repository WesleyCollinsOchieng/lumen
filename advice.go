package main

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Recommended settings per game. Lumen compares your graphics card with the
// game's minimum and recommended cards from its Steam page, using a table of
// typical relative performance, then suggests a preset, resolution, upscaling
// and frame-rate target. Results from your own play sessions refine it.

type GPU struct {
	Name   string  `json:"name"`
	VRAMGB float64 `json:"vramGB"`
	Score  float64 `json:"score"` // relative performance (RTX 4090 = 100); 0 = unknown
}

type PCSpecs struct {
	CPU       string `json:"cpu"`
	Threads   int    `json:"threads"`
	RAMGB     int    `json:"ramGB"`
	GPUs      []GPU  `json:"gpus"`
	GPU       GPU    `json:"gpu"` // the one games use
	ScreenW   int    `json:"screenW"`
	ScreenH   int    `json:"screenH"`
	RefreshHz int    `json:"refreshHz"`
	OS        string `json:"os"`
}

var (
	specsOnce sync.Once
	specs     PCSpecs
)

func pcSpecs() PCSpecs {
	specsOnce.Do(func() {
		specs = detectSpecs()
		for i := range specs.GPUs {
			specs.GPUs[i].Score = gpuScore(specs.GPUs[i].Name)
		}
		// The card games run on: the fastest known one, else the one with most memory.
		best := -1
		for i, g := range specs.GPUs {
			if best < 0 || g.Score > specs.GPUs[best].Score || (g.Score == specs.GPUs[best].Score && g.VRAMGB > specs.GPUs[best].VRAMGB) {
				best = i
			}
		}
		if best >= 0 {
			specs.GPU = specs.GPUs[best]
		}
	})
	return specs
}

// Typical relative performance of graphics cards (RTX 4090 = 100), rounded,
// from widely published benchmark averages. Good enough to pick a preset.
var gpuTable = map[string]float64{
	"rtx 5090": 130, "rtx 5080": 85, "rtx 5070 ti": 76, "rtx 5070": 62, "rtx 5060 ti": 48, "rtx 5060": 42, "rtx 5050": 32,
	"rtx 4090": 100, "rtx 4080 super": 80, "rtx 4080": 78, "rtx 4070 ti super": 70, "rtx 4070 ti": 66, "rtx 4070 super": 62, "rtx 4070": 54, "rtx 4060 ti": 42, "rtx 4060": 36, "rtx 4050": 28,
	"rtx 3090 ti": 66, "rtx 3090": 60, "rtx 3080 ti": 58, "rtx 3080": 55, "rtx 3070 ti": 46, "rtx 3070": 43, "rtx 3060 ti": 38, "rtx 3060": 30, "rtx 3050": 21,
	"rtx 2080 ti": 44, "rtx 2080 super": 38, "rtx 2080": 36, "rtx 2070 super": 33, "rtx 2070": 29, "rtx 2060 super": 27, "rtx 2060": 24,
	"gtx 1660 ti": 21, "gtx 1660 super": 21, "gtx 1660": 19, "gtx 1650 super": 16, "gtx 1650": 13,
	"gtx 1080 ti": 30, "gtx 1080": 24, "gtx 1070 ti": 21, "gtx 1070": 19, "gtx 1060": 14, "gtx 1050 ti": 8, "gtx 1050": 7,
	"gtx 980 ti": 18, "gtx 980": 14, "gtx 970": 12, "gtx 960": 8, "gtx 950": 6, "gtx 780 ti": 10, "gtx 780": 9, "gtx 770": 8, "gtx 760": 6, "gtx 750 ti": 4, "gt 1030": 3,
	"titan rtx": 46, "titan xp": 30, "titan x": 24,
	"rx 9070 xt": 70, "rx 9070": 63, "rx 9060 xt": 45,
	"rx 7900 xtx": 82, "rx 7900 xt": 72, "rx 7900 gre": 62, "rx 7800 xt": 57, "rx 7700 xt": 48, "rx 7600 xt": 34, "rx 7600": 33,
	"rx 6950 xt": 62, "rx 6900 xt": 58, "rx 6800 xt": 55, "rx 6800": 48, "rx 6750 xt": 42, "rx 6700 xt": 40, "rx 6700": 36, "rx 6650 xt": 33, "rx 6600 xt": 32, "rx 6600": 28, "rx 6500 xt": 15, "rx 6400": 11,
	"rx 5700 xt": 31, "rx 5700": 28, "rx 5600 xt": 25, "rx 5500 xt": 15, "rx vega 64": 22, "rx vega 56": 20, "radeon vii": 30,
	"rx 590": 15, "rx 580": 14, "rx 570": 12, "rx 480": 13, "rx 470": 11, "rx 560": 7, "rx 550": 5, "r9 390x": 12, "r9 390": 11, "r9 290x": 10, "r9 290": 9, "r9 380": 8, "r9 280x": 7, "r9 280": 6, "r9 fury x": 15, "r9 fury": 14, "r7 370": 5,
	"arc b580": 38, "arc b570": 33, "arc a770": 34, "arc a750": 31, "arc a580": 27, "arc a380": 11,
	"radeon 890m": 14, "radeon 880m": 12, "radeon 780m": 10, "radeon 760m": 8, "radeon 680m": 8, "radeon 660m": 6, "radeon vega 8": 4, "radeon vega 11": 5, "radeon graphics": 4,
	"arc graphics": 9, "iris xe": 4, "uhd graphics 770": 2, "uhd graphics 730": 2, "uhd graphics 630": 1.6, "uhd graphics 620": 1.4, "uhd graphics": 1.5, "hd graphics 630": 1.5, "hd graphics 4000": 0.5,
	"steam deck": 5, "z1 extreme": 10,
}

var (
	gpuKeys   []string
	gpuNoise  = regexp.MustCompile(`(?i)\(tm\)|\(r\)|™|®|nvidia|geforce|amd|ati|intel\(?r?\)?|corporation|series|graphics card|gpu|\d+\s*gb|vram|or better|or equivalent|equivalent|higher`)
	gpuSpaces = regexp.MustCompile(`[^a-z0-9]+`)
)

func init() {
	for k := range gpuTable {
		gpuKeys = append(gpuKeys, k)
	}
	sort.Slice(gpuKeys, func(i, j int) bool { return len(gpuKeys[i]) > len(gpuKeys[j]) })
}

func normGPU(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "radeon rx", "rx")
	s = strings.ReplaceAll(s, "radeon r9", "r9")
	s = strings.ReplaceAll(s, "radeon r7", "r7")
	s = gpuNoise.ReplaceAllString(s, " ")
	s = gpuSpaces.ReplaceAllString(s, " ")
	// "rtx3060" -> "rtx 3060", "1060ti" -> "1060 ti"
	s = regexp.MustCompile(`(rtx|gtx|rx|gt|arc)(\d)`).ReplaceAllString(s, "$1 $2")
	s = regexp.MustCompile(`(\d)(ti|xt|xtx|super|gre)\b`).ReplaceAllString(s, "$1 $2")
	return " " + strings.Join(strings.Fields(s), " ") + " "
}

// findGPUs returns every known card mentioned in a text, in order of appearance.
func findGPUs(text string) []string {
	s := normGPU(text)
	type hit struct {
		at  int
		key string
	}
	var hits []hit
	for _, k := range gpuKeys {
		for {
			i := strings.Index(s, " "+k+" ")
			if i < 0 {
				break
			}
			hits = append(hits, hit{i, k})
			s = s[:i+1] + strings.Repeat("_", len(k)) + s[i+1+len(k):] // so shorter names do not match again
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].at < hits[j].at })
	var out []string
	for _, h := range hits {
		out = append(out, h.key)
	}
	return out
}

func gpuScore(name string) float64 {
	ks := findGPUs(name)
	if len(ks) == 0 {
		return 0
	}
	sc := gpuTable[ks[0]]
	l := strings.ToLower(name)
	if strings.Contains(l, "laptop") || strings.Contains(l, "mobile") || strings.Contains(l, "max-q") {
		sc *= 0.75
	}
	return sc
}

// ------------------------------------------------------------ requirements

type Requirements struct {
	MinText, RecText   string
	MinGPU, RecGPU     []string
	MinScore, RecScore float64
	MinRAM, RecRAM     int
}

var (
	reqGraphics = regexp.MustCompile(`(?i)(?:graphics|video card|gpu)\s*:\s*(.*?)(?:\s(?:directx|storage|hard drive|hard disk|network|sound card|additional notes|vr support|os|processor|memory)\s*:|$)`)
	reqMemory   = regexp.MustCompile(`(?i)memory\s*:\s*(\d+)\s*(gb|mb)`)
)

// parseSteamReq reads Steam's pc_requirements, which is an object with
// "minimum"/"recommended" HTML, or an empty array when there are none.
func parseSteamReq(raw json.RawMessage) (min, rec string) {
	var r struct {
		Minimum     string `json:"minimum"`
		Recommended string `json:"recommended"`
	}
	if json.Unmarshal(raw, &r) != nil {
		return "", ""
	}
	return cleanText(strings.ReplaceAll(r.Minimum, "<br>", " ")), cleanText(strings.ReplaceAll(r.Recommended, "<br>", " "))
}

func avgScore(keys []string) float64 {
	if len(keys) == 0 {
		return 0
	}
	t := 0.0
	for _, k := range keys {
		t += gpuTable[k]
	}
	return t / float64(len(keys))
}

func readReq(text string) (gpus []string, ram int) {
	if m := reqGraphics.FindStringSubmatch(text); m != nil {
		gpus = findGPUs(m[1])
	}
	if m := reqMemory.FindStringSubmatch(text); m != nil {
		ram, _ = strconv.Atoi(m[1])
		if strings.EqualFold(m[2], "mb") {
			ram = (ram + 512) / 1024
		}
	}
	return
}

func parseRequirements(min, rec string) Requirements {
	r := Requirements{MinText: min, RecText: rec}
	r.MinGPU, r.MinRAM = readReq(min)
	r.RecGPU, r.RecRAM = readReq(rec)
	r.MinScore, r.RecScore = avgScore(r.MinGPU), avgScore(r.RecGPU)
	return r
}

// ----------------------------------------------------------------- advice

type Advice struct {
	Verdict    string   `json:"verdict"`
	Level      int      `json:"level"` // 0 below minimum .. 4 excellent
	Preset     string   `json:"preset"`
	Resolution string   `json:"resolution"`
	Upscaling  string   `json:"upscaling"`
	FrameRate  string   `json:"frameRate"`
	Textures   string   `json:"textures"`
	Notes      []string `json:"notes"`
	Basis      string   `json:"basis"`
	PC         PCSpecs  `json:"pc"`
	MinGPU     string   `json:"minGPU"`
	RecGPU     string   `json:"recGPU"`
	MinRAM     int      `json:"minRAM"`
	RecRAM     int      `json:"recRAM"`
	SteamID    int      `json:"steamId"`
}

func resName(w, h int) string {
	switch {
	case w >= 3800:
		return "4K"
	case w >= 3400:
		return "3440×1440 ultrawide"
	case w >= 2500:
		return "1440p"
	case w >= 1900:
		return "1080p"
	}
	return fmt.Sprintf("%d×%d", w, h)
}

// resCost is roughly how much more GPU power a resolution needs than 1080p.
func resCost(w, h int) float64 {
	px := float64(w*h) / (1920 * 1080)
	if px <= 0 {
		return 1
	}
	return math.Pow(px, 0.75)
}

func titleList(keys []string) string {
	var out []string
	for _, k := range keys {
		w := strings.Fields(k)
		for i, x := range w {
			switch x {
			case "rtx", "gtx", "rx", "gt", "xt", "xtx", "gre", "r9", "r7":
				w[i] = strings.ToUpper(x)
			case "ti":
				w[i] = "Ti"
			default:
				w[i] = strings.ToUpper(x[:1]) + x[1:]
			}
		}
		out = append(out, strings.Join(w, " "))
	}
	return strings.Join(out, " / ")
}

func buildAdvice(pc PCSpecs, req Requirements, g Game) Advice {
	a := Advice{PC: pc, MinGPU: titleList(req.MinGPU), RecGPU: titleList(req.RecGPU), MinRAM: req.MinRAM, RecRAM: req.RecRAM, SteamID: g.SteamID}
	S := pc.GPU.Score
	rtx := strings.Contains(strings.ToLower(pc.GPU.Name), "rtx")
	arc := strings.Contains(strings.ToLower(pc.GPU.Name), "arc")
	up := "FSR"
	switch {
	case rtx:
		up = "DLSS"
	case arc:
		up = "XeSS"
	}

	R, M := req.RecScore, req.MinScore
	a.Basis = "the game's Steam requirements and your PC"
	switch {
	case R == 0 && M > 0:
		R = M * 1.8
	case R == 0 && M == 0:
		R = 30 // a typical recent big release targets an RTX 3060-class card
		if strings.Contains(strings.ToLower(g.Genres), "indie") {
			R = 12
		}
		a.Basis = "your PC only (this game lists no graphics requirements)"
	}
	if M == 0 {
		M = R / 1.8
	}
	if S == 0 {
		a.Verdict = "Could not identify your graphics card"
		a.Notes = append(a.Notes, "Lumen did not recognise "+orUnknown(pc.GPU.Name)+". Start with the game's default (auto-detected) settings.")
		return a
	}
	// Steam's recommended card is taken as "1080p, High, about 60 FPS". Try
	// preset + upscaling combinations from best-looking down and pick the
	// first one your card can hold at 60 FPS on your screen.
	cost := resCost(pc.ScreenW, pc.ScreenH)
	native := resName(pc.ScreenW, pc.ScreenH)
	big := pc.ScreenW >= 2500 // strong upscaling only looks good from 1440p up
	hz := pc.RefreshHz
	if hz < 30 {
		hz = 60
	}
	type combo struct {
		preset, mode string
		presetCost   float64
		modeCost     float64
	}
	combos := []combo{
		{"Ultra", "", 1.3, 1}, {"Ultra", "Quality", 1.3, 0.6},
		{"High", "", 1, 1}, {"High", "Quality", 1, 0.6}, {"High", "Balanced", 1, 0.5},
		{"Medium", "", 0.75, 1}, {"Medium", "Quality", 0.75, 0.6}, {"Medium", "Balanced", 0.75, 0.5},
		{"High", "Performance", 1, 0.4}, {"Medium", "Performance", 0.75, 0.4},
		{"Low", "Quality", 0.55, 0.6}, {"Low", "Balanced", 0.55, 0.5}, {"Low", "Performance", 0.55, 0.4},
	}
	pick, head := -1, 0.0
	for i, c := range combos {
		if !big && (c.mode == "Balanced" || c.mode == "Performance") {
			continue
		}
		h := S / R / (cost * c.presetCost * c.modeCost)
		if h >= 1 {
			pick, head = i, h
			break
		}
	}
	below := S < M*0.9
	if pick < 0 || below {
		last := len(combos) - 1
		if !big {
			last = 10 // Low + Quality
		}
		pick, head = last, S/R/(cost*combos[last].presetCost*combos[last].modeCost)
	}
	c := combos[pick]
	a.Preset = c.preset
	a.Resolution = native
	if c.mode == "" {
		a.Resolution += " (native)"
		a.Upscaling = "Not needed"
		if rtx && pick == 0 {
			a.Upscaling = "Not needed (use DLAA if offered)"
		} else if head < 1.3 {
			a.Upscaling = "Optional: " + up + " Quality for extra frames"
		}
	} else {
		a.Upscaling = up + " " + c.mode
	}
	switch {
	case pick == 0 && hz > 60:
		a.FrameRate = fmt.Sprintf("60 FPS or more - raise the cap toward your %d Hz screen if it holds", hz)
	case head >= float64(hz)/60 && hz > 60:
		a.FrameRate = fmt.Sprintf("Should reach your %d Hz screen: cap at %d FPS with G-Sync/FreeSync or V-Sync", hz, hz)
	case head >= 1:
		a.FrameRate = "Target 60 FPS (cap at 60 for smoothness)"
	case head >= 0.7:
		a.FrameRate = "Expect 40-60 FPS; capping at 40 or 45 keeps it steady"
	default:
		a.FrameRate = "Lock to 30 FPS for steady play"
	}
	switch {
	case below:
		a.Level, a.Verdict = 0, "Below the minimum requirements"
		if !big {
			a.Resolution = "1080p, or 720p if it stutters"
		}
	case pick <= 1:
		a.Level, a.Verdict = 4, "Runs great on your PC"
	case pick <= 4:
		a.Level, a.Verdict = 3, "Runs well"
	case pick <= 7:
		a.Level, a.Verdict = 2, "Runs well with a few compromises"
	case head >= 1:
		a.Level, a.Verdict = 1, "Playable with lower settings"
	default:
		a.Level, a.Verdict = 1, "Will struggle - expect lower frame rates"
	}
	v := pc.GPU.VRAMGB
	switch {
	case v == 0:
		a.Textures = "High"
	case v < 3.5:
		a.Textures = "Low"
	case v < 5:
		a.Textures = "Medium"
	case v < 7:
		a.Textures = "High (Medium in the newest big releases)"
	case v < 11:
		a.Textures = "High"
	default:
		a.Textures = "Ultra"
	}
	if req.RecRAM > 0 && pc.RAMGB > 0 && pc.RAMGB < req.RecRAM {
		a.Notes = append(a.Notes, fmt.Sprintf("Your %d GB of memory is below the recommended %d GB: close browsers and other apps before playing.", pc.RAMGB, req.RecRAM))
	}
	if pc.Threads > 0 && pc.Threads < 6 && a.Level >= 2 {
		a.Notes = append(a.Notes, "Your processor has few cores; if FPS drops in busy scenes, lower crowd/simulation and shadow settings first.")
	}
	if a.Level >= 1 && a.Level <= 2 {
		a.Notes = append(a.Notes, "Biggest wins: shadows, volumetric fog/clouds and ray tracing. Textures cost memory, not speed, so keep them as high as your card's memory allows.")
	}
	if rtx && a.Level >= 3 {
		a.Notes = append(a.Notes, "Ray tracing: try it on with "+up+" Quality if your frame rate stays above 60.")
	}
	// Learn from real play sessions.
	if n := len(g.Sessions); n > 0 {
		last := g.Sessions[n-1]
		switch {
		case last.AvgFPS > 0 && last.AvgFPS < 45 && a.Level >= 2:
			a.Notes = append([]string{fmt.Sprintf("Your last session averaged %.0f FPS - lower one step from this suggestion, or use a stronger %s mode.", last.AvgFPS, up)}, a.Notes...)
		case last.AvgFPS > float64(hz)*1.3 && a.Level < 4:
			a.Notes = append([]string{fmt.Sprintf("Your last session averaged %.0f FPS - there is room to raise settings a step.", last.AvgFPS)}, a.Notes...)
		}
		a.Basis += " plus your play sessions"
	}
	return a
}

func orUnknown(s string) string {
	if s == "" {
		return "your graphics card"
	}
	return s
}

// gameAdvice gathers what is needed and builds the advice for a game.
func (a *App) gameAdvice(id string) (Advice, error) {
	g, ok := a.gameByID(id)
	if !ok {
		return Advice{}, fmt.Errorf("game not found")
	}
	if g.ReqFetched == 0 {
		lookupMu.Lock()
		in, err := a.steamInfoFor(g)
		lookupMu.Unlock()
		a.mu.Lock()
		for i := range a.cfg.Games {
			if a.cfg.Games[i].ID == id {
				c := &a.cfg.Games[i]
				if err == nil && in != nil {
					c.ReqMin, c.ReqRec = in.ReqMin, in.ReqRec
					if in.SteamID != 0 {
						c.SteamID = in.SteamID
					}
				}
				// Remember the answer unless the internet could not be reached.
				if err == nil || !strings.HasPrefix(err.Error(), "could not reach") {
					c.ReqFetched = 1
				}
				g = *c
			}
		}
		a.saveLocked()
		a.mu.Unlock()
	}
	return buildAdvice(pcSpecs(), parseRequirements(g.ReqMin, g.ReqRec), g), nil
}
