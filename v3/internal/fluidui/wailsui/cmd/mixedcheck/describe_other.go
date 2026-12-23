//go:build !darwin

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// describeWindow is only for macOS, where a test reads AppKit's answer.
func describeWindow(*application.WebviewWindow) string { return "" }
