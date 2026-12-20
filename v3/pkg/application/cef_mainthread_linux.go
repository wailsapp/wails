//go:build cef && !server && linux

package application

import "golang.org/x/sys/unix"

// mainThreadID identifies the OS thread the Go runtime pinned the main
// goroutine to (see init_desktop.go, which calls runtime.LockOSThread from an
// init function).
//
// This uses a plain syscall rather than cgo. That predates Linux having a real
// CEF backend, which needs cgo regardless; it is kept because gettid answers
// the question directly and costs nothing.
var mainThreadID int

func captureMainThread() {
	mainThreadID = unix.Gettid()
}

func onMainThread() bool {
	return unix.Gettid() == mainThreadID
}
