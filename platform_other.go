//go:build !windows

// Stubs so the project builds and the interface can be developed on
// Linux/macOS. Capture and hotkeys are Windows-only.
package main

import (
	"errors"
	"fmt"
	"os/exec"
	"time"
)

func platformInit()                 {}
func messageBox(title, text string) { fmt.Println(title+":", text) }
func beep(freq int)                 {}
func listDrives() []string          { return []string{"/"} }
func hideWindow(cmd *exec.Cmd)      {}
func reveal(path string)            {}
func startHotkeys(cb func(id int))  {}

func startGamepad(windowPid func() int, capture func() bool, emit func(key string, focused bool)) {}

func foregroundWindow() uintptr              { return 0 }
func windowPid(h uintptr) int                { return 0 }
func windowTitle(h uintptr) string           { return "" }
func isWindow(h uintptr) bool                { return false }
func findWindowByTitle(title string) uintptr { return 0 }
func focusWindow(h uintptr)                  {}
func minimizeWindow(h uintptr)               {}
func closeWindow(h uintptr)                  {}
func allowForeground()                       {}
func killPid(pid int)                        {}
func processName(pid int) string             { return "" }
func processPath(pid int) string             { return "" }
func productName(path string) string         { return "" }

func instanceLock(d time.Duration) bool                                    { return true }
func closeStrayUI() int                                                    { return 0 }
func pidsWithWindowsIn(dir string) []int                                   { return nil }
func setPill(text, badge string, visible bool, pos string, anchor uintptr) {}
func findWindowMatching(fn func(string) bool) uintptr                      { return 0 }
func runElevated(exe, args string) error                                   { return errors.New("only available on Windows") }
func protocolRegistered(name string) bool                                  { return false }

func killTree(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		cmd.Process.Kill()
	}
}

func shellStart(path, args string) *exec.Cmd {
	return exec.Command("sh", "-c", `"`+path+`" `+args)
}

func openDefault(url string) error { return exec.Command("xdg-open", url).Start() }

func takeScreenshot(file string) error {
	return errors.New("screenshots are only available on Windows")
}
