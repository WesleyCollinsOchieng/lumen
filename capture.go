package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Recording is done by ffmpeg, captured with the Desktop Duplication API and
// encoded on the GPU when one is available, so the game keeps its CPU.

type Recorder struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	done  chan struct{}
	File  string
	Start time.Time
}

var recMu sync.Mutex

func exeDir() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(p)
}

func (a *App) findFFmpeg() string {
	a.mu.Lock()
	custom := a.cfg.Settings.FFmpeg
	a.mu.Unlock()
	d := exeDir()
	for _, c := range []string{custom, filepath.Join(d, "ffmpeg.exe"), filepath.Join(d, "ffmpeg", "ffmpeg.exe"), filepath.Join(d, "ffmpeg", "bin", "ffmpeg.exe")} {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		return p
	}
	return ""
}

type pipeline struct {
	name  string
	input []string
	codec []string
}

func pipelines(fps int, quality string) []pipeline {
	q := map[string]int{"high": 19, "balanced": 23, "small": 28}[quality]
	if q == 0 {
		q = 19
	}
	qs, f := strconv.Itoa(q), strconv.Itoa(fps)
	gpu := []string{"-f", "lavfi", "-i", "ddagrab=framerate=" + f}
	cpu := []string{"-f", "lavfi", "-i", "ddagrab=framerate=" + f + ",hwdownload,format=bgra"}
	x264 := []string{"-c:v", "libx264", "-preset", "ultrafast", "-crf", qs, "-pix_fmt", "yuv420p"}
	return []pipeline{
		{"NVIDIA NVENC", gpu, []string{"-c:v", "h264_nvenc", "-preset", "p4", "-rc", "vbr", "-cq", qs, "-b:v", "0"}},
		{"AMD AMF", gpu, []string{"-c:v", "h264_amf", "-quality", "balanced", "-rc", "cqp", "-qp_i", qs, "-qp_p", qs}},
		{"Intel Quick Sync", cpu, []string{"-vf", "format=nv12", "-c:v", "h264_qsv", "-preset", "fast", "-global_quality", qs}},
		{"x264 (CPU)", cpu, x264},
		{"x264 (CPU, GDI capture)", []string{"-f", "gdigrab", "-framerate", f, "-i", "desktop"}, x264},
	}
}

func (a *App) startRecording() (string, error) {
	recMu.Lock()
	defer recMu.Unlock()
	if a.rec != nil {
		return "", errors.New("already recording")
	}
	ff := a.findFFmpeg()
	if ff == "" {
		return "", errors.New("ffmpeg was not found - put ffmpeg.exe next to Lumen.exe or set its path in Settings")
	}
	a.mu.Lock()
	s := a.cfg.Settings
	prefer := a.encoder
	a.mu.Unlock()

	file := filepath.Join(a.captureDir(), a.capturePrefix()+"Recording "+time.Now().Format("2006-01-02 15-04-05")+".mp4")
	ps := pipelines(s.FPS, s.Quality)
	order := make([]int, 0, len(ps))
	if prefer >= 0 && prefer < len(ps) {
		order = append(order, prefer)
	}
	for i := range ps {
		if i != prefer {
			order = append(order, i)
		}
	}
	for _, i := range order {
		p := ps[i]
		args := []string{"-hide_banner", "-loglevel", "error", "-y"}
		args = append(args, p.input...)
		if s.AudioDevice != "" {
			args = append(args, "-f", "dshow", "-i", "audio="+s.AudioDevice)
		}
		args = append(args, p.codec...)
		args = append(args, "-g", strconv.Itoa(s.FPS*2))
		if s.AudioDevice != "" {
			args = append(args, "-c:a", "aac", "-b:a", "192k")
		}
		args = append(args, "-movflags", "+frag_keyframe+empty_moov+default_base_moof", file)

		cmd := exec.Command(ff, args...)
		hideWindow(cmd)
		stdin, err := cmd.StdinPipe()
		if err != nil {
			continue
		}
		if cmd.Start() != nil {
			continue
		}
		done := make(chan struct{})
		go func() { cmd.Wait(); close(done) }()
		select {
		case <-done: // this pipeline is not supported on this machine
			os.Remove(file)
			continue
		case <-time.After(2500 * time.Millisecond):
		}
		r := &Recorder{cmd: cmd, stdin: stdin, done: done, File: file, Start: time.Now()}
		a.rec = r
		a.mu.Lock()
		a.encoder = i
		a.mu.Unlock()
		go func() { // ffmpeg died on its own (e.g. display mode change)
			<-done
			recMu.Lock()
			own := a.rec == r
			if own {
				a.rec = nil
			}
			recMu.Unlock()
			if own {
				a.broadcast(map[string]any{"type": "record", "on": false, "file": file})
			}
		}()
		return p.name, nil
	}
	return "", errors.New("ffmpeg could not start a screen recording on this PC")
}

func (a *App) stopRecording() string {
	recMu.Lock()
	r := a.rec
	a.rec = nil
	recMu.Unlock()
	if r == nil {
		return ""
	}
	io.WriteString(r.stdin, "q\n")
	r.stdin.Close()
	select {
	case <-r.done:
	case <-time.After(6 * time.Second):
		r.cmd.Process.Kill()
	}
	return r.File
}

func (a *App) isRecording() bool {
	recMu.Lock()
	defer recMu.Unlock()
	return a.rec != nil
}

func (a *App) toggleRecording() {
	if a.isRecording() {
		go beep(520)
		file := a.stopRecording()
		a.broadcast(map[string]any{"type": "record", "on": false, "file": file})
		return
	}
	enc, err := a.startRecording()
	if err != nil {
		a.broadcast(map[string]any{"type": "record", "on": false, "error": err.Error()})
		return
	}
	go beep(880)
	a.broadcast(map[string]any{"type": "record", "on": true, "encoder": enc})
}

func (a *App) screenshot() {
	file := filepath.Join(a.captureDir(), a.capturePrefix()+"Screenshot "+time.Now().Format("2006-01-02 15-04-05.000")+".png")
	if err := takeScreenshot(file); err != nil {
		a.broadcast(map[string]any{"type": "capture", "error": fmt.Sprint(err)})
		return
	}
	go beep(1200)
	a.broadcast(map[string]any{"type": "capture", "file": file})
}

// onHotkey: 1 = screenshot (Ctrl+F11), 2 = start/stop recording (Ctrl+F12),
// 3 = game overlay (Ctrl+F10).
func (a *App) onHotkey(id int) {
	switch id {
	case 1:
		a.screenshot()
	case 2:
		a.toggleRecording()
	case 3:
		a.toggleOverlay()
	}
}

// capturePrefix names captures after the running game ("Game - Screenshot ...")
// so each game's hub can show its own.
func (a *App) capturePrefix() string {
	id := a.currentGameID()
	if id == "" {
		return ""
	}
	g, ok := a.gameByID(id)
	if !ok {
		return ""
	}
	n := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) || r < 32 {
			return -1
		}
		return r
	}, g.Name)
	if n = strings.TrimSpace(n); n == "" {
		return ""
	}
	return n + " - "
}
