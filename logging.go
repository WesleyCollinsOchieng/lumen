package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"
)

// A small log in Lumen's folder (lumen.log) and a crash report
// (lumen-crash.log), so problems on someone's PC can be diagnosed.

var (
	logMu   sync.Mutex
	logFile *os.File
)

func startLogging(dir string) {
	p := filepath.Join(dir, "lumen.log")
	if st, err := os.Stat(p); err == nil && st.Size() > 1<<20 {
		os.Rename(p, p+".old")
	}
	logFile, _ = os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if f, err := os.OpenFile(filepath.Join(dir, "lumen-crash.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintf(f, "\n--- Lumen %s started %s ---\n", version, time.Now().Format(time.RFC3339))
		debug.SetCrashOutput(f, debug.CrashOptions{})
	}
}

func logf(format string, args ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	if logFile != nil {
		fmt.Fprintf(logFile, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05.000"), fmt.Sprintf(format, args...))
	}
}

// safeGo runs f in a goroutine and logs (instead of crashing on) a panic.
func safeGo(name string, f func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logf("PANIC in %s: %v\n%s", name, r, debug.Stack())
			}
		}()
		f()
	}()
}
