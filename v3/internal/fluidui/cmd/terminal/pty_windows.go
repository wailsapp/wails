//go:build windows

package main

import (
	"context"
	"errors"
	"os/exec"

	"github.com/charmbracelet/x/xpty"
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

type windowsPty struct{ *xpty.ConPty }

func (windowsPty) SetLocalEcho(bool) error {
	return errors.New("ConPTY local echo is controlled by the client process")
}

func startTerminal(command *exec.Cmd, columns, rows int) (terminalPty, error) {
	pty, err := xpty.NewConPty(columns, rows)
	if err != nil {
		return nil, err
	}
	if err := pty.Start(command); err != nil {
		_ = pty.Close()
		return nil, err
	}
	return windowsPty{ConPty: pty}, nil
}

func waitTerminal(command *exec.Cmd) error {
	return xpty.WaitProcess(context.Background(), command)
}
