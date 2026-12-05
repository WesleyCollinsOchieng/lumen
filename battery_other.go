//go:build !windows

package main

import "os"

// Test hooks: LUMEN_FAKE_BATTERY=percent[,charging] and LUMEN_FAKE_PAD=1.
func pcBattery() (int, bool, bool) {
	v := os.Getenv("LUMEN_FAKE_BATTERY")
	if v == "" {
		return 0, false, false
	}
	p := 0
	for _, c := range v {
		if c < '0' || c > '9' {
			break
		}
		p = p*10 + int(c-'0')
	}
	return p, len(v) > 3 && v[len(v)-1] == 'c', true
}

func padBatteries() []PadBattery {
	if os.Getenv("LUMEN_FAKE_PAD") != "" {
		return []PadBattery{{Slot: 1, Level: 2}}
	}
	return []PadBattery{}
}
