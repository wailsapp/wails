//go:build linux

package ownedcmd

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func gone(pid int) bool {
	if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
		return true
	}
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true
	}
	fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
	return len(fields) > 0 && fields[0] == "Z" // a zombie has exited
}

func waitGone(t *testing.T, pid int, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	for !gone(pid) {
		if time.Now().After(deadline) {
			syscall.Kill(pid, syscall.SIGKILL) // the test's own child: do not leave it running
			t.Fatalf("process %d is still running %v later", pid, within)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestCommandIsOwned(t *testing.T) {
	cmd := Command(context.Background(), "true")
	if cmd.SysProcAttr == nil || cmd.SysProcAttr.Pdeathsig != syscall.SIGKILL || !cmd.SysProcAttr.Setpgid {
		t.Fatalf("SysProcAttr = %+v, want Pdeathsig SIGKILL and its own process group", cmd.SysProcAttr)
	}
}

func TestOutputReturnsTheOutputAndReapsTheChild(t *testing.T) {
	out, err := Output(Command(context.Background(), "sh", "-c", "echo $$"))
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		t.Fatalf("output %q", out)
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("process %d was not reaped: %v", pid, err)
	}
}

func TestOutputKillsAChildPastItsDeadline(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "pid")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	cmd := Command(ctx, "sh", "-c", `echo $$ > "$0"; exec sleep 300`, pidFile)
	cmd.WaitDelay = 50 * time.Millisecond
	if _, err := Output(cmd); err == nil {
		t.Fatal("a command killed at its deadline reported success")
	}
	data, _ := os.ReadFile(pidFile)
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatalf("pid file held %q", data)
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		syscall.Kill(pid, syscall.SIGKILL)
		t.Fatalf("process %d is still there: %v", pid, err)
	}
}

func TestStartedChildIsReapedOnceKilled(t *testing.T) {
	cmd := Command(context.Background(), "sleep", "300")
	wait, err := Start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	if gone(pid) {
		t.Fatal("the child exited before it was stopped")
	}
	cmd.Process.Kill()
	if err := wait(); err == nil {
		t.Fatal("a killed child reported success")
	}
	wait() // a second wait returns at once
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Fatalf("process %d was not reaped: %v", pid, err)
	}
}

const helperEnv = "OWNEDCMD_TEST_HELPER"

// TestHelperProcess is the parent the parent-death tests kill: it starts a
// child the way its mode says, prints the child's process ID and waits to be
// killed without stopping it (an app killed or calling os.Exit).
func TestHelperProcess(t *testing.T) {
	mode := os.Getenv(helperEnv)
	switch mode {
	case "start":
		cmd := Command(context.Background(), "sleep", "300")
		if _, err := Start(cmd); err != nil {
			os.Exit(3)
		}
		os.Stdout.WriteString(strconv.Itoa(cmd.Process.Pid) + "\n")
		select {}
	case "output":
		// A short query stuck waiting for an answer: the child reports its
		// own ID on stderr, which is relayed to stdout, before blocking.
		cmd := Command(context.Background(), "sh", "-c", `echo $$ >&2; exec sleep 300`)
		r, w, err := os.Pipe()
		if err != nil {
			os.Exit(3)
		}
		cmd.Stderr = w
		go func() {
			line, _ := bufio.NewReader(r).ReadString('\n')
			os.Stdout.WriteString(line)
		}()
		Output(cmd)
		select {}
	default:
		t.Skip("run by the parent-death tests")
	}
}

func killHelperAndWatchChild(t *testing.T, mode string) {
	helper := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$", "-test.count=1")
	helper.Env = append(os.Environ(), helperEnv+"="+mode)
	stdout, err := helper.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { helper.Process.Kill(); helper.Wait() })
	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatalf("the helper did not report its child: %v", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatalf("the helper printed %q", line)
	}
	if gone(pid) {
		t.Fatalf("the child %d exited before its parent", pid)
	}
	if err := helper.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	helper.Wait()
	waitGone(t, pid, 5*time.Second)
}

func TestStartedChildDiesWithItsParent(t *testing.T) { killHelperAndWatchChild(t, "start") }

func TestAQueryDiesWithItsParent(t *testing.T) { killHelperAndWatchChild(t, "output") }
