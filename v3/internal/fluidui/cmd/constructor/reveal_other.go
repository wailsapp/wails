//go:build !windows

package main

import "errors"

// selectFileOnWindows is only reached on Windows.
func selectFileOnWindows(string) error { return errors.New("not Windows") }
