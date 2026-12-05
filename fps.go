package main

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// FPS counter. Frame times come from Intel PresentMon (free, open source),
// which reads the frame events Windows records for every game, so nothing is
// injected into the game. The number is drawn in a small pill-shaped window
// over the game (see pill_windows.go).

var errFPSPermission = errors.New("permission")

// fpsDiag records what the FPS reader is doing, for troubleshooting.
var fpsDiag struct {
	sync.Mutex
	Status  string `json:"status"`
	Exe     string `json:"exe"`
	Pid     int    `json:"pid"`
	Detail  string `json:"detail"`
	Visible bool   `json:"visible"`
	FPS     int    `json:"fps"`
	Frames  int    `json:"framesThisSession"`
}

func setFPSDiag(status, exe string, pid int, detail string) {
	fpsDiag.Lock()
	if fpsDiag.Status != status {
		logf("fps: %s (%s) pid=%d %s", status, exe, pid, detail)
	}
	fpsDiag.Status, fpsDiag.Exe, fpsDiag.Pid, fpsDiag.Detail = status, exe, pid, detail
	fpsDiag.Unlock()
}

type presentMon struct {
	cmd     *exec.Cmd
	exe     string
	pid     int
	modern  bool // PresentMon 2.x argument style
	mu      sync.Mutex
	sumMs   float64
	n       int
	rows    int
	hist    frameHist // frame times since the last rate() call
	since   time.Time
	done    chan struct{}
	errText bytes.Buffer
	errMu   sync.Mutex
}

func (pm *presentMon) errString() string {
	pm.errMu.Lock()
	defer pm.errMu.Unlock()
	return strings.TrimSpace(pm.errText.String())
}

func (a *App) findPresentMon() string {
	a.mu.Lock()
	custom := a.cfg.Settings.PresentMon
	a.mu.Unlock()
	d := exeDir()
	cands := []string{custom, filepath.Join(a.dataDir, "PresentMon", "PresentMon.exe"), filepath.Join(d, "PresentMon.exe")}
	for _, pat := range []string{filepath.Join(d, "PresentMon*.exe"), filepath.Join(d, "PresentMon", "PresentMon*.exe"), filepath.Join(d, "PresentMon", "*", "PresentMon*.exe")} {
		m, _ := filepath.Glob(pat)
		cands = append(cands, m...)
	}
	for _, c := range cands {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	if p, err := exec.LookPath("PresentMon"); err == nil {
		return p
	}
	return ""
}

func startPresentMon(exe string, pid int) (*presentMon, error) {
	p := strconv.Itoa(pid)
	variants := []struct {
		modern bool
		args   []string
	}{
		{true, []string{"--process_id", p, "--output_stdout", "--stop_existing_session", "--session_name", "LumenFPS", "--terminate_on_proc_exit", "--v1_metrics"}},
		{true, []string{"--process_id", p, "--output_stdout", "--stop_existing_session", "--session_name", "LumenFPS", "--terminate_on_proc_exit"}},
		{false, []string{"-process_id", p, "-output_stdout", "-stop_existing_session", "-session_name", "LumenFPS", "-terminate_on_proc_exit", "-no_top"}},
	}
	lastErr := errors.New("PresentMon could not start")
	for _, v := range variants {
		pm := &presentMon{exe: exe, pid: pid, modern: v.modern, since: time.Now(), done: make(chan struct{})}
		cmd := exec.Command(exe, v.args...)
		hideWindow(cmd)
		cmd.Stderr = &limitedWriter{mu: &pm.errMu, buf: &pm.errText, max: 8 << 10}
		out, err := cmd.StdoutPipe()
		if err != nil {
			continue
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		pm.cmd = cmd
		go pm.read(out)
		go func() { cmd.Wait(); close(pm.done) }()
		select {
		case <-pm.done: // did not like these arguments, or no permission
			msg := strings.ToLower(pm.errString())
			if strings.Contains(msg, "access denied") || strings.Contains(msg, "administrator") || strings.Contains(msg, "performance log users") || strings.Contains(msg, "elevat") {
				return nil, errFPSPermission
			}
			if msg != "" {
				lastErr = errors.New(pm.errString())
			}
			continue
		case <-time.After(1800 * time.Millisecond):
			return pm, nil
		}
	}
	return nil, lastErr
}

type limitedWriter struct {
	mu  *sync.Mutex
	buf *bytes.Buffer
	max int
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if room := w.max - w.buf.Len(); room > 0 {
		if len(p) > room {
			w.buf.Write(p[:room])
		} else {
			w.buf.Write(p)
		}
	}
	return len(p), nil
}

// read parses PresentMon's CSV output: one row per frame.
func (pm *presentMon) read(r interface{ Read([]byte) (int, error) }) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	col, pidCol := -1, -1
	header := true
	for sc.Scan() {
		f := strings.Split(sc.Text(), ",")
		if header {
			if len(f) < 3 || !strings.Contains(sc.Text(), "Application") {
				continue
			}
			for i, name := range f {
				switch strings.TrimSpace(name) {
				case "MsBetweenPresents", "msBetweenPresents", "FrameTime":
					if col < 0 {
						col = i
					}
				case "ProcessID":
					pidCol = i
				}
			}
			header = false
			continue
		}
		if pidCol >= 0 && pidCol < len(f) && strings.TrimSpace(f[pidCol]) != strconv.Itoa(pm.pid) {
			continue
		}
		pm.mu.Lock()
		pm.rows++
		if col >= 0 && col < len(f) {
			if v, err := strconv.ParseFloat(strings.TrimSpace(f[col]), 64); err == nil && v > 0 && v < 1000 {
				pm.sumMs += v
				pm.n++
				pm.hist.add(v)
			}
		}
		pm.mu.Unlock()
	}
}

// rate returns frames per second since the last call, whether any frames
// arrived, and the frame times seen in that time.
func (pm *presentMon) rate() (float64, bool, frameHist) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	h := pm.hist
	pm.hist = frameHist{}
	var fps float64
	fresh := pm.rows > 0
	switch {
	case pm.n > 0 && pm.sumMs > 0:
		fps = float64(pm.n) * 1000 / pm.sumMs
	case pm.rows > 0:
		fps = float64(pm.rows) / time.Since(pm.since).Seconds()
	}
	pm.sumMs, pm.n, pm.rows, pm.since = 0, 0, 0, time.Now()
	return fps, fresh, h
}

func (pm *presentMon) dead() bool {
	select {
	case <-pm.done:
		return true
	default:
		return false
	}
}

// stop ends PresentMon and removes its recording session from Windows.
func (pm *presentMon) stop() {
	if pm == nil || pm.cmd == nil {
		return
	}
	if !pm.dead() {
		killTree(pm.cmd)
		<-pm.done
	}
	args := []string{"-terminate_existing", "-session_name", "LumenFPS"}
	if pm.modern {
		args = []string{"--terminate_existing_session", "--session_name", "LumenFPS"}
	}
	c := exec.Command(pm.exe, args...)
	hideWindow(c)
	c.Start()
	go func() {
		t := time.AfterFunc(5*time.Second, func() { c.Process.Kill() })
		c.Wait()
		t.Stop()
	}()
}

// runFPS shows the frame rate of a running game until it ends.
func (a *App) runFPS(id string) {
	var pm *presentMon
	var last float64
	var lastData, retryAt time.Time
	told := false
	var session frameHist
	fgSeconds := 0
	started := time.Now()
	defer func() {
		pm.stop()
		setPill("", "", false, "", 0)
		a.recordSession(id, session, fgSeconds, started)
	}()
	for {
		time.Sleep(time.Second)
		if a.currentGameID() != id {
			return
		}
		a.mu.Lock()
		show, measure, pos, h := a.cfg.Settings.FPSCounter, a.cfg.Settings.PerfScore, a.cfg.Settings.FPSPosition, a.gameHwnd
		a.mu.Unlock()
		on := show || measure
		if !on || h == 0 || !isWindow(h) {
			switch {
			case !on:
				setFPSDiag("off in settings", "", 0, "")
			default:
				setFPSDiag("waiting for the game window", "", 0, "Lumen has not seen the game's window in front yet")
			}
			if pm != nil && !on {
				pm.stop()
				pm = nil
			}
			setPill("", "", false, pos, 0)
			continue
		}
		pid := windowPid(h)
		if pm == nil || pm.pid != pid || pm.dead() {
			if pm != nil {
				pm.stop()
				pm = nil
			}
			if time.Now().Before(retryAt) {
				continue
			}
			exe := a.findPresentMon()
			if exe == "" {
				setFPSDiag("PresentMon not found", "", pid, "put PresentMon.exe next to Lumen.exe or choose it in Settings")
				if !told {
					a.broadcast(map[string]any{"type": "fps-error", "reason": "missing"})
					told = true
				}
				retryAt = time.Now().Add(30 * time.Second)
				continue
			}
			p, err := startPresentMon(exe, pid)
			if err != nil {
				setFPSDiag("PresentMon failed", exe, pid, err.Error())
				if !told {
					reason := "failed"
					if err == errFPSPermission {
						reason = "permission"
					}
					a.broadcast(map[string]any{"type": "fps-error", "reason": reason, "detail": err.Error()})
					told = true
				}
				retryAt = time.Now().Add(30 * time.Second)
				continue
			}
			pm, lastData = p, time.Now()
			setFPSDiag("running", exe, pid, "")
		}
		fps, fresh, tick := pm.rate()
		if fresh {
			last, lastData = fps, time.Now()
		}
		inFront := windowPid(foregroundWindow()) == pid
		if inFront && measure { // only frames you actually saw count towards the score
			session.merge(&tick)
			fgSeconds++
		}
		liveFPS.Store(int64(last + 0.5))
		visible := show && time.Since(lastData) < 3*time.Second && last > 0 && inFront
		setPill(strconv.Itoa(int(last+0.5)), "", visible, pos, h)
		fpsDiag.Lock()
		fpsDiag.Visible, fpsDiag.FPS, fpsDiag.Frames = visible, int(last+0.5), session.frames
		if !fresh && time.Since(lastData) > 3*time.Second {
			fpsDiag.Detail = "PresentMon is running but reports no frames: " + pm.errString()
		}
		fpsDiag.Unlock()
	}
}

// liveFPS is the latest frame rate, shown in the game overlay.
var liveFPS atomic.Int64

// frameHist counts frame times in 0.5 ms steps up to 200 ms.
type frameHist struct {
	bins   [400]uint32
	frames int
	sumMs  float64
}

func (h *frameHist) add(ms float64) {
	i := int(ms * 2)
	if i >= len(h.bins) {
		i = len(h.bins) - 1
	}
	h.bins[i]++
	h.frames++
	h.sumMs += ms
}

func (h *frameHist) merge(o *frameHist) {
	for i, v := range o.bins {
		h.bins[i] += v
	}
	h.frames += o.frames
	h.sumMs += o.sumMs
}

// stats returns the average FPS and the "1% low" (the frame rate of the
// slowest 1% of frames), the usual measure of stutter.
func (h *frameHist) stats() (avg, low1 float64) {
	if h.frames == 0 || h.sumMs == 0 {
		return 0, 0
	}
	avg = float64(h.frames) * 1000 / h.sumMs
	need, seen := (h.frames+99)/100, 0
	for i := len(h.bins) - 1; i >= 0; i-- {
		seen += int(h.bins[i])
		if seen >= need {
			low1 = 1000 / (float64(i)/2 + 0.25)
			break
		}
	}
	return avg, math.Min(low1, avg)
}

// perfScore rates a session from 0 to 100: mostly the average frame rate
// (60 FPS and up scores full marks), plus how smooth it was.
func perfScore(avg, low1 float64) (int, string) {
	if avg <= 0 {
		return 0, ""
	}
	s1 := clamp01((avg-20)/40) * 60
	s2 := clamp01((low1-15)/30) * 25
	s3 := clamp01((low1/avg-0.3)/0.45) * 15
	sc := int(math.Round(s1 + s2 + s3))
	return sc, perfGrade(sc)
}

func perfGrade(sc int) string {
	switch {
	case sc >= 90:
		return "Excellent"
	case sc >= 75:
		return "Great"
	case sc >= 60:
		return "Good"
	case sc >= 40:
		return "Playable"
	}
	return "Struggling"
}

// recordSession saves a measured session (at least a minute of play in front).
func (a *App) recordSession(id string, h frameHist, fgSeconds int, started time.Time) {
	if fgSeconds < 60 || h.frames < 600 {
		return
	}
	avg, low1 := h.stats()
	sc, grade := perfScore(avg, low1)
	ps := PerfSession{At: started.Unix(), Minutes: int(time.Since(started).Minutes() + 0.5), AvgFPS: math.Round(avg*10) / 10, Low1: math.Round(low1*10) / 10, Score: sc}
	a.mu.Lock()
	for i := range a.cfg.Games {
		if a.cfg.Games[i].ID == id {
			g := &a.cfg.Games[i]
			g.Sessions = append(g.Sessions, ps)
			if len(g.Sessions) > 20 {
				g.Sessions = g.Sessions[len(g.Sessions)-20:]
			}
		}
	}
	a.saveLocked()
	a.mu.Unlock()
	a.broadcast(map[string]any{"type": "perf", "id": id, "score": sc, "grade": grade, "avg": ps.AvgFPS, "low1": ps.Low1})
}

var presentMonRe = regexp.MustCompile(`(?i)^presentmon-[\d.]+-x64\.exe$`)

// downloadPresentMon fetches the official PresentMon console app from Intel's
// GitHub releases into Lumen's own folder.
func (a *App) downloadPresentMon() (string, error) {
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if err := getJSON(envOr("LUMEN_PRESENTMON_API", "https://api.github.com/repos/GameTechDev/PresentMon/releases/latest"), &rel); err != nil {
		return "", errors.New("could not reach GitHub to download PresentMon")
	}
	pick := ""
	for _, as := range rel.Assets {
		if presentMonRe.MatchString(as.Name) {
			pick = as.URL
			break
		}
	}
	if pick == "" { // fall back to any x64 console build
		for _, as := range rel.Assets {
			n := strings.ToLower(as.Name)
			if strings.HasSuffix(n, ".exe") && strings.Contains(n, "x64") && strings.HasPrefix(n, "presentmon") {
				pick = as.URL
				break
			}
		}
	}
	if pick == "" {
		return "", errors.New("the latest PresentMon release has no x64 console app")
	}
	resp, err := httpGet(pick)
	if err != nil {
		return "", errors.New("PresentMon could not be downloaded")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", errors.New("PresentMon could not be downloaded")
	}
	dir := filepath.Join(a.dataDir, "PresentMon")
	os.MkdirAll(dir, 0o755)
	dest := filepath.Join(dir, "PresentMon.exe")
	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	n, err := io.Copy(f, io.LimitReader(resp.Body, 80<<20))
	f.Close()
	if err != nil || n < 100<<10 {
		os.Remove(tmp)
		return "", errors.New("PresentMon could not be downloaded")
	}
	os.Remove(dest)
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	return dest, nil
}
