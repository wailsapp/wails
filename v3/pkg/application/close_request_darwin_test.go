//go:build darwin && !ios && !server

package application

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestWindowIgnoresCloseRequest compiles testdata/close_request/main.m, which
// drives windowIgnoresCloseRequest from webview_window_darwin.h — whether
// windowShouldClose: refuses a close without emitting WindowShouldClose.
func TestWindowIgnoresCloseRequest(t *testing.T) {
	if _, err := exec.LookPath("xcrun"); err != nil {
		t.Skip("requires Xcode command line tools")
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	executable := filepath.Join(t.TempDir(), "close-request")
	macNativeCommand(t, "xcrun", "clang", "-Werror", "-I", root,
		"testdata/close_request/main.m", "-framework", "Cocoa", "-framework", "WebKit", "-o", executable)
	macNativeCommand(t, executable)
}
