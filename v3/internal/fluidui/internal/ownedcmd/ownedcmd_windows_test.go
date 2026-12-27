//go:build windows

package ownedcmd

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// These run on the lab's Windows node. The parent and its children
// are this test binary run as helpers (TestOwnedHelper).

const (
	helperRole = "OWNEDCMD_TEST_ROLE"
	helperDir  = "OWNEDCMD_TEST_DIR"
)

// TestOwnedHelper is a helper process: a "child" writes its process ID and
// waits; a "parent" starts one child with Start and one with plain exec, then
// waits to be killed.
func TestOwnedHelper(t *testing.T) {
	dir := os.Getenv(helperDir)
	switch os.Getenv(helperRole) {
	case "":
		t.Skip("the helper process of TestChildrenDieWithACrashedParent")
	case "parent":
		owned := Command(context.Background(), os.Args[0], "-test.run=^TestOwnedHelper$", "-test.count=1")
		owned.Env = append(os.Environ(), helperRole+"=child-owned")
		if _, err := Start(owned); err != nil {
			os.Exit(3)
		}
		free := exec.Command(os.Args[0], "-test.run=^TestOwnedHelper$", "-test.count=1")
		free.Env = append(os.Environ(), helperRole+"=child-free")
		if err := free.Start(); err != nil {
			os.Exit(4)
		}
		_ = os.WriteFile(filepath.Join(dir, "parent.ready"), nil, 0o644)
	default:
		name := strings.TrimPrefix(os.Getenv(helperRole), "child-")
		_ = os.WriteFile(filepath.Join(dir, name+".pid"), []byte(strconv.Itoa(os.Getpid())), 0o644)
	}
	time.Sleep(60 * time.Second)
	os.Exit(2)
}

func waitForFile(t *testing.T, path string) []byte {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if b, err := os.ReadFile(path); err == nil && (filepath.Ext(path) != ".pid" || len(b) > 0) {
			return b
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s never appeared", path)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// openPID opens a helper by its process ID; nil when it has already gone.
func openPID(t *testing.T, path string) windows.Handle {
	t.Helper()
	pid, err := strconv.Atoi(string(waitForFile(t, path)))
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return 0
	}
	t.Cleanup(func() {
		_ = windows.TerminateProcess(h, 1)
		windows.CloseHandle(h)
	})
	return h
}

func exited(h windows.Handle, within time.Duration) bool {
	if h == 0 {
		return true
	}
	event, err := windows.WaitForSingleObject(h, uint32(within/time.Millisecond))
	return err == nil && event == windows.WAIT_OBJECT_0
}

// TestChildrenDieWithACrashedParent: a child started by this package dies
// when its parent is killed outright, as a crashed Constructor is, while a
// child started with plain exec keeps running: the job, not the test, ends it.
func TestChildrenDieWithACrashedParent(t *testing.T) {
	dir := t.TempDir()
	parent := exec.Command(os.Args[0], "-test.run=^TestOwnedHelper$", "-test.count=1")
	parent.Env = append(os.Environ(), helperRole+"=parent", helperDir+"="+dir)
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = parent.Process.Kill() })
	waitForFile(t, filepath.Join(dir, "parent.ready"))
	owned, free := openPID(t, filepath.Join(dir, "owned.pid")), openPID(t, filepath.Join(dir, "free.pid"))
	if owned == 0 || free == 0 {
		t.Fatal("a child ended before its parent did")
	}
	if err := parent.Process.Kill(); err != nil { // TerminateProcess: no cleanup runs
		t.Fatal(err)
	}
	_ = parent.Wait()
	if !exited(owned, 10*time.Second) {
		t.Fatal("the owned child outlived its killed parent")
	}
	if exited(free, 500*time.Millisecond) {
		t.Fatal("the plain child died too; the test can't tell the job did it")
	}
}

// TestOutputOnWindows: Output returns standard output, and a failing
// command's standard error in its ExitError, as exec.Cmd.Output does.
func TestOutputOnWindows(t *testing.T) {
	out, err := Output(Command(context.Background(), "cmd", "/c", "echo owned"))
	if err != nil || strings.TrimSpace(string(out)) != "owned" {
		t.Fatalf("Output = %q, %v", out, err)
	}
	_, err = Output(Command(context.Background(), "cmd", "/c", "echo oops 1>&2 & exit 3"))
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 || !strings.Contains(string(exit.Stderr), "oops") {
		t.Fatalf("Output error = %v (%T), want exit 3 with stderr", err, err)
	}
	if err := Adopt(nil); err != nil {
		t.Fatal(err)
	}
}
