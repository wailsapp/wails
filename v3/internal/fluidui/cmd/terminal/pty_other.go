//go:build !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd && !solaris && !windows

package main

import (
	"errors"
	"os/exec"
)

type terminalPty interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
	Resize(columns, rows int) error
	SetLocalEcho(enabled bool) error
}

type terminalShell struct {
	command *exec.Cmd
	pty     terminalPty
}

func startTerminal(*exec.Cmd, int, int) (terminalPty, error) {
	return nil, errors.New("pseudo-terminals are unsupported on this platform")
}

func waitTerminal(command *exec.Cmd) error { return command.Wait() }
