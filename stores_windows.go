//go:build windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

const hkeyCurrentUser = 0x80000001

func steamDir() string {
	for _, k := range []struct {
		root uintptr
		path string
		name string
	}{
		{hkeyCurrentUser, `Software\Valve\Steam`, "SteamPath"},
		{hkeyLocalMachine, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"},
		{hkeyLocalMachine, `SOFTWARE\Valve\Steam`, "InstallPath"},
	} {
		if h, ok := regOpen(k.root, k.path); ok {
			p := regString(h, k.name)
			pRegCloseKey.Call(h)
			if p != "" {
				return filepath.Clean(p)
			}
		}
	}
	return ""
}

func epicManifestDir() string {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	d := filepath.Join(base, "Epic", "EpicGamesLauncher", "Data", "Manifests")
	if st, err := os.Stat(d); err == nil && st.IsDir() {
		return d
	}
	return ""
}

// regSubkeys lists the names of a key's sub-keys.
func regSubkeys(h uintptr) []string {
	var out []string
	for i := 0; i < 2000; i++ {
		buf := make([]uint16, 256)
		n := uint32(len(buf))
		if r, _, _ := pRegEnumKeyEx.Call(h, uintptr(i), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)), 0, 0, 0, 0); r != 0 {
			break
		}
		out = append(out, syscall.UTF16ToString(buf[:n]))
	}
	return out
}

// gogGames reads GOG Galaxy's install records from the registry.
func gogGames() []StoreGame {
	var out []StoreGame
	for _, root := range []string{`SOFTWARE\WOW6432Node\GOG.com\Games`, `SOFTWARE\GOG.com\Games`} {
		h, ok := regOpen(hkeyLocalMachine, root)
		if !ok {
			continue
		}
		for _, id := range regSubkeys(h) {
			k, ok := regOpen(hkeyLocalMachine, root+`\`+id)
			if !ok {
				continue
			}
			name, exe, dir, args := regString(k, "gameName"), regString(k, "exe"), regString(k, "path"), regString(k, "launchParam")
			if dir == "" {
				dir = regString(k, "workingDir")
			}
			pRegCloseKey.Call(k)
			if name == "" || exe == "" {
				continue
			}
			if _, err := os.Stat(exe); err != nil {
				continue
			}
			out = append(out, StoreGame{Store: "gog", StoreID: id, Name: name, Path: exe, Dir: dir, Args: args})
		}
		pRegCloseKey.Call(h)
		if len(out) > 0 {
			break
		}
	}
	return out
}
