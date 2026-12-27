//go:build unix

package hangguard

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The deadline reaches what the child started, as the program go run builds and
// runs: it is stopped too, not left running.
func TestTheDeadlineReachesWhatTheChildStarted(t *testing.T) {
	cmd := child("hang-with-child")
	output, err := CombinedOutput(cmd, 2*time.Second)
	if !errors.Is(err, ErrDeadline) {
		t.Fatalf("a hung child ended with %v", err)
	}
	line, _ := bufio.NewReader(strings.NewReader(string(output))).ReadString('\n')
	pid, perr := strconv.Atoi(strings.TrimSpace(line))
	if perr != nil {
		t.Fatalf("the child printed no pid first:\n%s", output)
	}
	deadline := time.Now().Add(5 * time.Second)
	for running(pid) {
		if time.Now().After(deadline) {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("the child's own child, %d, outlived the deadline", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// escapeWithOutput starts a hung child in a session of its own, beyond the group's
// signals, that keeps this process's output open, and prints its pid.
func escapeWithOutput() {
	child := exec.Command(os.Args[0])
	child.Env = append(os.Environ(), helper+"=hang")
	child.Stdout, child.Stderr = os.Stdout, os.Stderr
	child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := child.Start(); err != nil {
		os.Exit(4)
	}
	fmt.Println(child.Process.Pid)
}

// Something the child started that escapes its group, keeping the output open,
// does not hold Run past its deadline and grace, and the output Run gives is
// whole, which the race detector checks.
func TestAnEscapedChildHoldingTheOutputDoesNotHoldRun(t *testing.T) {
	start := time.Now()
	output, err := CombinedOutput(child("hang-with-escaped-child"), time.Second)
	took := time.Since(start)
	line, _, _ := strings.Cut(string(output), "\n")
	pid, perr := strconv.Atoi(strings.TrimSpace(line))
	if perr != nil {
		t.Fatalf("the child printed no escaped child's pid first, so nothing held its output:\n%s", output)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	if !running(pid) {
		t.Fatalf("the escaped child, %d, had ended when Run returned, so nothing held its output", pid)
	}
	if !errors.Is(err, ErrDeadline) {
		t.Fatalf("a hung child ended with %v", err)
	}
	if took > time.Second+3*grace {
		t.Fatalf("Run took %v with an escaped child holding its output", took)
	}
}

// running says whether pid is a live process: one that has ended but that nothing
// has reaped yet, as where no init reaps orphans, is not.
func running(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return true // no /proc, as on macOS
	}
	_, state, _ := strings.Cut(string(stat), ") ")
	return !strings.HasPrefix(state, "Z")
}
