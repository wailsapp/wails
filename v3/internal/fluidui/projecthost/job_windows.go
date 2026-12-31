//go:build windows

package projecthost

import (
	"os/exec"
	"strconv"
)

// interrupt ends the whole process tree, because Windows has no interrupt to send
// to a process without a console of its own.
func interrupt(cmd *exec.Cmd) error {
	return exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
}
