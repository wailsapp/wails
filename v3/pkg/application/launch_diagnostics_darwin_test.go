//go:build darwin && !ios && !server && !purego

package application

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application/internal/mainthreadharness"
)

// Diagnose only after the release assertion has failed. A graph preserves
// one set of objects and thread indices even as the app continues running.
func diagnoseLaunchTimeout(t *testing.T, launch, control mainthreadharness.WindowRefs) {
	t.Helper()
	var startup, later map[string]uintptr
	InvokeSync(func() { startup, later = launch.Addresses(), control.Addresses() })
	missing, offMain := mainthreadharness.LaunchCalls()
	t.Logf("launch methods missing=%v off-main=%v", missing, offMain)
	if len(startup)+len(later) == 0 {
		t.Log("all objects disappeared before the memory snapshot")
		return
	}

	dir, err := os.MkdirTemp("", "wails-launch-")
	if err != nil {
		t.Logf("create diagnostics directory: %v", err)
		return
	}
	t.Logf("local release diagnostics: %s", dir)
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	graph := filepath.Join(dir, "close.memgraph")
	run := func(name string, args ...string) bool {
		out, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Logf("create %s: %v", name, err)
			return false
		}
		cmd := exec.CommandContext(ctx, "/usr/bin/leaks", append([]string{"--quiet", "--noContent"}, args...)...)
		cmd.Stdout, cmd.Stderr = out, out
		runErr := cmd.Run()
		if closeErr := out.Close(); closeErr != nil {
			t.Logf("close %s: %v", name, closeErr)
			return false
		}
		// leaks(1) exits 1 when it detected leaks, even with valid output.
		var exit *exec.ExitError
		if runErr != nil && (!errors.As(runErr, &exit) || exit.ExitCode() != 1) {
			t.Logf("leaks %s: %v (see %s)", args[0], runErr, name)
			return false
		}
		return true
	}
	if !run("capture.txt", "--outputGraph="+graph, strconv.Itoa(os.Getpid())) {
		return
	}
	var pools []byte
	if run("pools.txt", "--autoreleasePools", graph) {
		pools, err = os.ReadFile(filepath.Join(dir, "pools.txt"))
		if err != nil {
			t.Logf("read autorelease pools: %v", err)
		}
	}
	for label, live := range map[string]map[string]uintptr{"launch": startup, "control": later} {
		for name, addr := range live {
			target := fmt.Sprintf("%#x", addr)
			filename := label + "-" + name + "-" + target + ".txt"
			if run(filename, "--traceTree="+target, graph) {
				t.Logf("reverse references: %s", filename)
			}
			if len(pools) > 0 {
				t.Logf("%s %s %s pool matches: %v", label, name, target, launchPoolMatches(string(pools), target))
			}
		}
	}
	// Keep processing events for a short follow-up observation. This cannot
	// turn a timeout into a pass, even if a pending timer releases the window.
	start := time.Now()
	for {
		var first, second []string
		InvokeSync(func() {
			mainthreadharness.WakeApp()
			first, second = launch.Alive(), control.Alive()
		})
		if len(first)+len(second) == 0 || time.Since(start) >= 5*time.Second || ctx.Err() != nil {
			t.Logf("after diagnostics: launch=%v control=%v", first, second)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Match exact addresses, preserving the entry line so a nested reference
// cannot be mistaken for a direct pool entry.
func launchPoolMatches(report, target string) []string {
	var thread, pool string
	var matches []string
	for line := range strings.SplitSeq(report, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "Thread "):
			thread, pool = line, ""
		case strings.HasPrefix(line, "<@autoreleasepool content "):
			pool = line
		case pool != "" && strings.Contains(line, " "+target+">"):
			matches = append(matches, thread+" / "+pool+" / "+line)
		}
	}
	return matches
}

func TestLaunchPoolMatches(t *testing.T) {
	const report = `Thread 0: Main Thread
    <@autoreleasepool content 0x100>
        0: <WebviewWindow 0xabc0>
        1: <WebviewWindow 0xabc>
Thread 2: Wails activation worker
    <@autoreleasepool content 0x200>
        0: <WebviewWindow 0xdef>
    <@autoreleasepool content 0x300>
        1: <NSKVONotifying_WebviewWindow 0xabc>
Thread 3
    <WebviewWindow 0xabc>`
	want := []string{
		"Thread 0: Main Thread / <@autoreleasepool content 0x100> / 1: <WebviewWindow 0xabc>",
		"Thread 2: Wails activation worker / <@autoreleasepool content 0x300> / 1: <NSKVONotifying_WebviewWindow 0xabc>",
	}
	if got := launchPoolMatches(report, "0xabc"); !slices.Equal(got, want) {
		t.Fatalf("pool matches %q, want %q", got, want)
	}
}
