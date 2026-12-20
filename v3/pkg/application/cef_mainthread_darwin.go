//go:build cef && !server && darwin

package application

/*
#include <pthread.h>
*/
import "C"

// mainThreadHandle identifies the OS thread the Go runtime pinned the main
// goroutine to (see init_desktop.go, which calls runtime.LockOSThread from an
// init function). CEF requires that all browser and window calls are made on
// that thread.
var mainThreadHandle C.pthread_t

func captureMainThread() {
	mainThreadHandle = C.pthread_self()
}

func onMainThread() bool {
	return C.pthread_equal(C.pthread_self(), mainThreadHandle) != 0
}
