package hangguard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// helper is what the test binary does when a test runs it as a child: hang, hang
// with a hanging child of its own, or end with status 3.
const helper = "HANGGUARD_HELPER"

func TestMain(m *testing.M) {
	switch os.Getenv(helper) {
	case "hang":
		hangHere()
	case "hang-with-child":
		child := exec.Command(os.Args[0])
		child.Env = append(os.Environ(), helper+"=hang")
		if err := child.Start(); err != nil {
			os.Exit(4)
		}
		fmt.Println(child.Process.Pid)
		hangHere()
	case "hang-with-escaped-child":
		escapeWithOutput()
		hangHere()
	case "fail":
		os.Exit(3)
	}
	os.Exit(m.Run())
}

// hangHere sleeps for longer than any test runs. A sleep is not a deadlock the
// runtime would end.
func hangHere() {
	time.Sleep(time.Hour)
	os.Exit(5)
}

func child(mode string) *exec.Cmd {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), helper+"="+mode)
	return cmd
}

// A child still running at its deadline is stopped, and says where it was stuck.
func TestAChildThatHangsIsStoppedAtItsDeadline(t *testing.T) {
	start := time.Now()
	output, err := CombinedOutput(child("hang"), time.Second)
	if !errors.Is(err, ErrDeadline) {
		t.Fatalf("a hung child ended with %v", err)
	}
	if took := time.Since(start); took > grace+5*time.Second {
		t.Fatalf("stopping a hung child took %v", took)
	}
	if runtime.GOOS != "windows" && (!strings.Contains(string(output), "goroutine ") || !strings.Contains(string(output), "hangHere")) {
		t.Fatalf("a hung child printed no stacks:\n%s", output)
	}
}

// A child whose standard input is a file that never ends, as os.Stdin can be, is
// stopped at its deadline all the same: the child reads the file itself, so nothing
// waits on it.
func TestAStandardInputThatNeverEndsDoesNotHoldTheDeadline(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reader.Close(); writer.Close() })
	cmd := child("hang")
	cmd.Stdin = reader
	start := time.Now()
	done := make(chan error, 1)
	go func() { done <- Run(cmd, time.Second) }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrDeadline) {
			t.Fatalf("a hung child ended with %v", err)
		}
	case <-time.After(grace + 10*time.Second):
		t.Fatalf("Run was still waiting %v after its deadline, on a standard input that never ends", time.Since(start))
	}
}

// A child that ends in time ends with its own status.
func TestAChildThatEndsInTimeKeepsItsStatus(t *testing.T) {
	_, err := CombinedOutput(child("fail"), time.Minute)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 || errors.Is(err, ErrDeadline) {
		t.Fatalf("a child ending with status 3 gave %v", err)
	}
}

// A test that gives up on a child it started stops it.
func TestQuitStopsAStartedChild(t *testing.T) {
	cmd := child("hang")
	if err := Start(cmd); err != nil {
		t.Fatal(err)
	}
	quitStops(t, cmd)
}

// A child started without Start, outside a group of its own, is stopped all the same.
func TestQuitStopsAChildStartedElsewhere(t *testing.T) {
	cmd := child("hang")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	quitStops(t, cmd)
}

// quitStops gives up on a started cmd, as a test does, and requires that Quit returns
// with cmd ended, not only that it returns. Quit may read the one value exited holds,
// so cmd's end is told apart, by ended. Should the test fail first, cmd is killed.
func quitStops(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	exited, ended := make(chan error, 1), make(chan struct{})
	go func() { exited <- cmd.Wait(); close(ended) }()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-ended
	})
	done := make(chan struct{})
	go func() { Quit(cmd, exited); close(done) }()
	select {
	case <-done:
	case <-time.After(grace + 10*time.Second):
		t.Fatal("Quit did not return")
	}
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("Quit returned with the child still running")
	}
}
