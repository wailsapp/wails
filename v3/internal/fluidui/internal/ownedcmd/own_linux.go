//go:build linux

package ownedcmd

import (
	"os"
	"os/exec"
	"syscall"
)

func own(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL, Setpgid: true}
}

// adopt does nothing: the parent-death signal is set before the child starts.
func adopt(*os.Process) error { return nil }
