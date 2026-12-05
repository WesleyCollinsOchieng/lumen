//go:build !windows

package main

// The native overlay is Windows-only; elsewhere the Lumen window is used.
var ovHandler func(kind string, index int)

func ovSupported() bool                      { return false }
func ovVisible() bool                        { return false }
func ovShow(st OverlayState, anchor uintptr) {}
func ovHide()                                {}
