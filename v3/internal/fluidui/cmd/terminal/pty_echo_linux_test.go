//go:build linux

package main

import (
	"os/exec"
	"testing"

	"golang.org/x/sys/unix"
)

func TestUnixPTYSetLocalEcho(t *testing.T) {
	// sleep leaves the terminal alone; an interactive shell turns echo off at its
	// prompt, which this would see when it starts first.
	command := exec.Command("sleep", "30")
	pty, err := startTerminal(command, 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = pty.Close()
		_ = waitTerminal(command)
	}()

	check := func(want bool) {
		t.Helper()
		state, err := unix.IoctlGetTermios(int(pty.(unixPty).Fd()), unix.TCGETS)
		if err != nil {
			t.Fatal(err)
		}
		got := state.Lflag&unix.ECHO != 0
		if got != want {
			t.Fatalf("PTY local echo = %t, want %t", got, want)
		}
	}
	check(true)
	if err := pty.SetLocalEcho(false); err != nil {
		t.Fatal(err)
	}
	check(false)
	if err := pty.SetLocalEcho(true); err != nil {
		t.Fatal(err)
	}
	check(true)
}
