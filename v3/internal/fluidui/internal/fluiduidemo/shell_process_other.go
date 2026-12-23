//go:build !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd && !solaris && !windows

package fluiduidemo

import (
	"errors"
	"os/exec"
)

type hostTerminal interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
	Resize(columns, rows int) error
}

func startHostTerminal(*exec.Cmd, int, int) (hostTerminal, error) {
	return nil, errors.New("pseudo-terminals are not supported on this platform")
}

func waitHostProcess(command *exec.Cmd) error { return command.Wait() }

func killShellProcess(command *exec.Cmd) {
	if command != nil && command.Process != nil {
		_ = command.Process.Kill()
	}
}
