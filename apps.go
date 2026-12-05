package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// openWhatsApp opens the WhatsApp desktop app if it is installed, otherwise
// WhatsApp Web in its own small window (signed in once, remembered after).
func (a *App) openWhatsApp() error {
	if protocolRegistered("whatsapp") {
		if openDefault("whatsapp://") == nil {
			go raiseWindow(func(t string) bool { return t == "WhatsApp" || strings.HasPrefix(t, "WhatsApp") })
			return nil
		}
	}
	exe := findBrowser()
	if exe == "" {
		return errors.New("Microsoft Edge or Google Chrome is needed to open WhatsApp Web")
	}
	cmd := exec.Command(exe, "--app=https://web.whatsapp.com", "--user-data-dir="+filepath.Join(a.dataDir, "whatsapp"),
		"--no-first-run", "--no-default-browser-check", "--window-size=1180,860", "--disable-extensions")
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	go raiseWindow(func(t string) bool { return strings.Contains(t, "WhatsApp") })
	return nil
}

// raiseWindow waits for a window to appear and brings it in front of Lumen.
func raiseWindow(match func(string) bool) {
	for i := 0; i < 40; i++ {
		time.Sleep(250 * time.Millisecond)
		if h := findWindowMatching(match); h != 0 {
			focusWindow(h)
			return
		}
	}
}

// allowFPSCounter adds this Windows account to "Performance Log Users", the
// built-in group allowed to read frame timings. Windows asks for permission
// once; a sign-out and sign-in afterwards makes it take effect.
func allowFPSCounter() error {
	user := os.Getenv("USERNAME")
	if d := os.Getenv("USERDOMAIN"); d != "" {
		user = d + `\` + user
	}
	user = strings.ReplaceAll(user, "'", "''")
	cmd := "try { Add-LocalGroupMember -SID 'S-1-5-32-559' -Member '" + user + "' -ErrorAction Stop } catch { if ($_.FullyQualifiedErrorId -notlike '*MemberExists*') { throw } }"
	return runElevated("powershell.exe", `-NoProfile -WindowStyle Hidden -Command "`+cmd+`"`)
}
