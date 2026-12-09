//go:build !windows

package main

import "os"

// Test hooks: point LUMEN_STEAM_DIR / LUMEN_EPIC_DIR at sample folders.
func steamDir() string        { return os.Getenv("LUMEN_STEAM_DIR") }
func epicManifestDir() string { return os.Getenv("LUMEN_EPIC_DIR") }
func gogGames() []StoreGame   { return nil }
