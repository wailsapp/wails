//go:build windows

package main

import (
	"os"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// foregroundWait is how long the application gets to take the foreground. Asking
// returns at once, and it does this on its next frame.
const foregroundWait = 1500 * time.Millisecond

// allowForeground gives away the foreground, which Windows keeps from a process that
// merely asks for it and flashes its taskbar button instead. The person has just
// pressed Show app here, so Constructor has it to give. Every process gets the right,
// because what runs is below wails3 dev and nothing here knows its process ID. It lasts
// until the next input.
func allowForeground() { w32.AllowSetForegroundWindow(w32.ASFW_ANY) }

// foregroundGiven reports when something else has the foreground.
func foregroundGiven() error {
	for deadline := time.Now().Add(foregroundWait); time.Now().Before(deadline); time.Sleep(25 * time.Millisecond) {
		foreground := w32.GetForegroundWindow()
		if foreground == 0 {
			continue
		}
		if _, process := w32.GetWindowThreadProcessId(foreground); process != os.Getpid() {
			return nil
		}
	}
	return constructor.ErrAppStayedBehind
}
