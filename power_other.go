//go:build !windows

package main

import "errors"

func powerAction(action string) error {
	if action == "test" {
		return nil
	}
	return errors.New("power options are only available on Windows")
}
