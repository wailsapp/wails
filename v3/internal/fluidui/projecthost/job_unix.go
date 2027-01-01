//go:build !windows

package projecthost

import (
	"os"
	"os/exec"
)

// interrupt lets wails3 stop what it started. Killing it would orphan the app.
func interrupt(cmd *exec.Cmd) error { return cmd.Process.Signal(os.Interrupt) }
