//go:build windows && !server

package wailsui

import (
	"os"
	"os/exec"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// relaunch starts this application again and leaves this process to end: Windows
// has no way to replace a running process.
func relaunch(environment []string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(executable, os.Args[1:]...)
	cmd.Env = environment
	if err := cmd.Start(); err != nil {
		return err
	}
	// The person has just answered this process, which is about to end.
	w32.AllowSetForegroundWindow(uint32(cmd.Process.Pid))
	return nil
}
