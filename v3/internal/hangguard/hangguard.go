// Package hangguard runs a child process with a deadline. A child still running when
// the deadline passes is sent SIGQUIT, so a Go program prints every goroutine's stack
// to its standard error, and is then killed. A test that builds and runs an app, or
// runs a toolkit command, fails in minutes and says where the child was stuck, rather
// than waiting out the test binary's own timeout.
package hangguard

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"
)

// Limit is how long a test lets a built app run.
const Limit = 2 * time.Minute

// ToolLimit is how long a test lets a toolkit command run: go run may first
// compile the toolkit, which can take most of a minute.
const ToolLimit = Limit + time.Minute

// grace is how long a child has to print its goroutines after SIGQUIT.
const grace = 5 * time.Second

// ErrDeadline is the error a child that outran its deadline ends with.
var ErrDeadline = errors.New("still running at its deadline")

// Run runs cmd, which must not have started, as cmd.Run does. When it is still
// running after limit, it and what it started are sent SIGQUIT, given a moment to
// print their goroutines to cmd's standard error, and killed, and Run returns an
// error wrapping ErrDeadline.
//
// cmd.Stdin, if set, is a file, as os.Stdin is, which the child reads itself. A
// reader of any other kind is copied to the child by a goroutine that cmd.Wait waits
// for, so one whose Read never returns would hold Run past its deadline.
func Run(cmd *exec.Cmd, limit time.Duration) error {
	if err := Start(cmd); err != nil {
		return err
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case err := <-exited:
		return err
	case <-timer.C:
	}
	if !stop(cmd, exited) {
		// Once cmd is dead, Wait ends within its WaitDelay, even when something
		// that escaped the group holds its output open; the output is whole then.
		<-exited
	}
	return fmt.Errorf("%s was %w, %v: it was sent SIGQUIT, and the stacks it printed are in its output", filepath.Base(cmd.Path), ErrDeadline, limit)
}

// CombinedOutput is cmd.CombinedOutput with Run's deadline.
func CombinedOutput(cmd *exec.Cmd, limit time.Duration) ([]byte, error) {
	if cmd.Stdout != nil || cmd.Stderr != nil {
		return nil, errors.New("hangguard: Stdout or Stderr already set")
	}
	var output bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &output
	err := Run(cmd, limit)
	return output.Bytes(), err
}

// Start starts cmd in a process group of its own, so that Quit reaches what it
// starts too, as the program go run builds. Wait gives up on cmd's output a grace
// after cmd ends, should something it started keep that output open.
func Start(cmd *exec.Cmd) error {
	ownGroup(cmd)
	if cmd.WaitDelay == 0 {
		cmd.WaitDelay = grace
	}
	return cmd.Start()
}

// Output is cmd.Output with Run's deadline. What the child printed to its standard
// error, where a Go program's stacks go, follows the error.
func Output(cmd *exec.Cmd, limit time.Duration) ([]byte, error) {
	if cmd.Stdout != nil || cmd.Stderr != nil {
		return nil, errors.New("hangguard: Stdout or Stderr already set")
	}
	var output, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &errs
	if err := Run(cmd, limit); err != nil {
		if errs.Len() > 0 {
			return output.Bytes(), fmt.Errorf("%w\n%s", err, errs.Bytes())
		}
		return output.Bytes(), err
	}
	return output.Bytes(), nil
}

// Quit stops a started cmd whose Wait sends to exited: it and its group are sent
// SIGQUIT, where there is one, and killed once they have printed their goroutines
// or the grace has passed. A test calls it on a child it gives up on, so the child's
// log says where it was. It waits a grace at most for exited, which the caller may
// have read already.
func Quit(cmd *exec.Cmd, exited <-chan error) {
	if !stop(cmd, exited) {
		select {
		case <-exited:
		case <-time.After(2 * grace):
		}
	}
}

// stop asks cmd and its group for their goroutines, then kills them, and says
// whether it read cmd's end from exited.
func stop(cmd *exec.Cmd, exited <-chan error) bool {
	if cmd.Process == nil {
		return true
	}
	if quit(cmd) {
		select {
		case <-exited:
			kill(cmd) // what it started may outlive it
			return true
		case <-time.After(grace):
		}
	}
	kill(cmd)
	return false
}
