//go:build windows

package fluiduidemo

import (
	"context"
	"os/exec"

	"github.com/charmbracelet/x/xpty"
)

type hostTerminal interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
	Resize(columns, rows int) error
}

func startHostTerminal(command *exec.Cmd, columns, rows int) (hostTerminal, error) {
	terminal, err := xpty.NewConPty(columns, rows)
	if err != nil {
		return nil, err
	}
	if err := terminal.Start(command); err != nil {
		_ = terminal.Close()
		return nil, err
	}
	return terminal, nil
}

func waitHostProcess(command *exec.Cmd) error {
	return xpty.WaitProcess(context.Background(), command)
}

func killShellProcess(command *exec.Cmd) {
	if command != nil && command.Process != nil {
		_ = command.Process.Kill()
	}
}
