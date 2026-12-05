//go:build !windows

package main

import (
	"os"
	"runtime"
	"strings"
)

// Hardware detection for development on Linux/macOS. LUMEN_FAKE_GPU and
// LUMEN_FAKE_SCREEN let the recommendations be tried out.
func detectSpecs() PCSpecs {
	s := PCSpecs{Threads: runtime.NumCPU(), OS: runtime.GOOS, ScreenW: 1920, ScreenH: 1080, RefreshHz: 60}
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "model name") {
				s.CPU = strings.TrimSpace(strings.SplitN(l, ":", 2)[1])
				break
			}
		}
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		var kb int
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "MemTotal:") {
				for _, f := range strings.Fields(l)[1:] {
					for _, c := range f {
						if c >= '0' && c <= '9' {
							kb = kb*10 + int(c-'0')
						}
					}
					break
				}
			}
		}
		s.RAMGB = (kb + 512*1024) / (1024 * 1024)
	}
	if c := os.Getenv("LUMEN_FAKE_CPU"); c != "" { // "name|threads|ramGB"
		f := strings.Split(c, "|")
		s.CPU = f[0]
		if len(f) == 3 {
			s.Threads, s.RAMGB = atoiSafe(f[1]), atoiSafe(f[2])
		}
	}
	if g := os.Getenv("LUMEN_FAKE_GPU"); g != "" {
		name, vram, _ := strings.Cut(g, "|")
		v := 8.0
		if vram != "" {
			v = 0
			for _, c := range vram {
				if c >= '0' && c <= '9' {
					v = v*10 + float64(c-'0')
				}
			}
		}
		s.GPUs = []GPU{{Name: name, VRAMGB: v}}
	}
	if sc := os.Getenv("LUMEN_FAKE_SCREEN"); sc == "4k" {
		s.ScreenW, s.ScreenH, s.RefreshHz = 3840, 2160, 120
	}
	return s
}

func atoiSafe(v string) int {
	n := 0
	for _, c := range v {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}
