//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package fluiduidemo

import (
	"github.com/creack/pty"
	"os"
	"os/exec"
)

type hostTerminal interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
	Resize(columns, rows int) error
}

type unixHostTerminal struct{ *os.File }

func (t unixHostTerminal) Resize(columns, rows int) error {
	return pty.Setsize(t.File, &pty.Winsize{Cols: uint16(columns), Rows: uint16(rows)})
}

func startHostTerminal(command *exec.Cmd, columns, rows int) (hostTerminal, error) {
	file, err := pty.StartWithSize(command, &pty.Winsize{Cols: uint16(columns), Rows: uint16(rows)})
	if err != nil {
		return nil, err
	}
	return unixHostTerminal{File: file}, nil
}

func waitHostProcess(command *exec.Cmd) error { return command.Wait() }

func killShellProcess(command *exec.Cmd) {
	if command != nil && command.Process != nil {
		_ = command.Process.Kill()
	}
}
