//go:build !windows

package commands

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// followDebugTarget notes the application Delve starts, which a stop ends as well:
// Delve gives it a process group of its own, so it outlives a Delve that is killed.
func followDebugTarget(p *manifestProcess) {
	go func() {
		for {
			select {
			case <-p.done:
				return
			case <-time.After(100 * time.Millisecond):
			}
			output, _ := exec.Command("pgrep", "-P", strconv.Itoa(p.cmd.Process.Pid)).Output()
			var targets []int
			for _, field := range strings.Fields(string(output)) {
				if pid, err := strconv.Atoi(field); err == nil {
					targets = append(targets, pid)
				}
			}
			if len(targets) > 0 {
				p.mu.Lock()
				p.targets = targets
				p.mu.Unlock()
				return
			}
		}
	}()
}

// killDebugTargets ends what Delve started. Delve ends it itself when it stops
// cleanly, and then there is nothing left to end.
func killDebugTargets(p *manifestProcess) {
	if p == nil || p.debug == nil {
		return
	}
	p.mu.Lock()
	targets := p.targets
	p.mu.Unlock()
	for _, pid := range targets {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}
