// Package ownedcmd starts helper commands that must never outlive the process
// that started them: the desktop queries (gdbus, gsettings) and monitors the toolkit
// runs to read the user's appearance and motion preferences, and test-only
// daemons.
//
// On Linux the child is started with Pdeathsig, so the kernel kills it when its
// parent goes, also when the parent is killed or calls os.Exit, and in a process
// group of its own, so a terminal's Ctrl+C reaches the app (which then stops its
// children) rather than the children directly. Pdeathsig follows the thread
// that started the child, not the process, so Output and Start keep the calling
// goroutine on one OS thread until the child has been reaped.
//
// A child that dies with its parent can never hold a descriptor it inherited
// (such as a lock file a script passed down) for longer than the parent itself
// does. Commands that are meant to outlive the app, such as `xdg-open` or a
// clipboard owner like `wl-copy`, must not use this package.
//
// On Windows each child joins a Job Object that kills its members when this
// process ends, crashed or not (own_windows.go). Adopt adds a child
// started some other way, such as Constructor's go build.
//
// Elsewhere these functions are plain exec.CommandContext and cmd.Output.
package ownedcmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"sync"
)

// Adopt makes a child started without Command die with this process where
// that can be arranged after it started: on Windows it joins the job. Call it
// just after cmd.Start; elsewhere it does nothing.
func Adopt(p *os.Process) error { return adopt(p) }

// Command is exec.CommandContext for a child that must die with this process.
func Command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	own(cmd)
	return cmd
}

// Output runs cmd (made by Command) and returns its standard output, keeping
// the calling goroutine on its OS thread from start to reap so that the
// parent-death signal stays tied to a thread that outlives the child.
func Output(cmd *exec.Cmd) ([]byte, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// cmd.Output, with the child adopted between start and wait.
	if cmd.Stdout != nil {
		return nil, errors.New("exec: Stdout already set")
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	captureStderr := cmd.Stderr == nil
	if captureStderr {
		cmd.Stderr = &stderr
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	_ = adopt(cmd.Process) // a child outside the job still runs and is reaped
	err := cmd.Wait()
	var exit *exec.ExitError
	if captureStderr && errors.As(err, &exit) {
		exit.Stderr = stderr.Bytes()
	}
	return stdout.Bytes(), err
}

// Start starts cmd (made by Command) on a goroutine that holds one OS thread
// until the command exits, and returns a wait function that blocks until the
// command has been reaped and reports how it ended. Use it for long-lived
// children; the caller ends one by cancelling cmd's context or killing
// cmd.Process, then calls wait.
func Start(cmd *exec.Cmd) (wait func() error, err error) {
	started := make(chan error, 1)
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := cmd.Start(); err != nil {
			started <- err
			return
		}
		_ = adopt(cmd.Process)
		started <- nil
		done <- cmd.Wait()
	}()
	if err := <-started; err != nil {
		return nil, err
	}
	return sync.OnceValue(func() error { return <-done }), nil
}
