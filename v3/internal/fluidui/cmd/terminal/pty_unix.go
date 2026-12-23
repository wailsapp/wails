//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package main

import (
	"os"
	"os/exec"

	"github.com/creack/pty"
)

type terminalPty interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
	Resize(columns, rows int) error
	SetLocalEcho(enabled bool) error
}

type unixPty struct{ *os.File }

func (p unixPty) Resize(columns, rows int) error {
	return pty.Setsize(p.File, &pty.Winsize{Cols: uint16(columns), Rows: uint16(rows)})
}

func (p unixPty) SetLocalEcho(enabled bool) error {
	return setPtyLocalEcho(int(p.Fd()), enabled)
}

type terminalShell struct {
	command *exec.Cmd
	pty     terminalPty
}

func startTerminal(command *exec.Cmd, columns, rows int) (terminalPty, error) {
	file, err := pty.StartWithSize(command, &pty.Winsize{Cols: uint16(columns), Rows: uint16(rows)})
	if err != nil {
		return nil, err
	}
	return unixPty{File: file}, nil
}

func waitTerminal(command *exec.Cmd) error { return command.Wait() }
