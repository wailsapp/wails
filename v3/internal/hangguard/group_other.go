//go:build !unix

package hangguard

import (
	"context"
	"os/exec"
	"strconv"
)

func ownGroup(*exec.Cmd) {}

// quit has no SIGQUIT to send here, so the child is only killed.
func quit(*exec.Cmd) bool { return false }

// kill ends cmd and, where taskkill is, what it started, which Process.Kill alone
// leaves running: the program go run builds, for one. taskkill is given a grace, so
// one that stalls cannot hold the deadline: cmd is killed when it ends or is stopped.
func kill(cmd *exec.Cmd) {
	if tree, err := exec.LookPath("taskkill"); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), grace)
		_ = exec.CommandContext(ctx, tree, "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
		cancel()
	}
	_ = cmd.Process.Kill()
}
