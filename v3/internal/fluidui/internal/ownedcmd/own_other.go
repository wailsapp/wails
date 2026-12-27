//go:build !linux && !windows

package ownedcmd

import (
	"os"
	"os/exec"
)

// own does nothing where the kernel has no parent-death signal; callers still
// stop and reap their children.
func own(*exec.Cmd) {}

func adopt(*os.Process) error { return nil }
