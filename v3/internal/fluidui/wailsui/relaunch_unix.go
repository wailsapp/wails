//go:build darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview) || (android && cgo)

package wailsui

import (
	"os"
	"syscall"
)

// relaunch replaces this process, so the same process goes on from the same place.
// That is what an AppImage needs: its executable lives in a mount that goes when the
// process it was started as ends, so a new process would have nothing to run.
func relaunch(environment []string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	return syscall.Exec(executable, os.Args, environment)
}
