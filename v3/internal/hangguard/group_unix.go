//go:build unix

package hangguard

import (
	"os/exec"
	"syscall"
)

func ownGroup(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
}

// quit sends SIGQUIT to cmd's group, which a Go program answers by printing every
// goroutine's stack and exiting, or to cmd alone when it was started outside a group
// of its own.
func quit(cmd *exec.Cmd) bool {
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGQUIT) == nil || syscall.Kill(cmd.Process.Pid, syscall.SIGQUIT) == nil
}

func kill(cmd *exec.Cmd) {
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	_ = cmd.Process.Kill()
}
