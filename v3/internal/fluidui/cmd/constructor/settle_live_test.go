package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestLiveConstructorSettles watches the real binary with a real window. Automation
// keeps frames running, so this one has no MCP session.
func TestLiveConstructorSettles(t *testing.T) {
	binary := os.Getenv("FLUIDUI_CONSTRUCTOR_LIVE")
	if binary == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_LIVE to an absolute Constructor binary path")
	}
	if runtime.GOOS == "windows" {
		t.Skip("reads CPU time with ps")
	}
	cmd := exec.Command(binary, "--project="+filepath.Join(t.TempDir(), "constructor.json"), "--state="+t.TempDir())
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	cpu := func() time.Duration {
		out, err := exec.Command("ps", "-o", "cputime=", "-p", strconv.Itoa(cmd.Process.Pid)).Output()
		if err != nil {
			t.Fatal(err)
		}
		var minutes int
		var seconds float64
		if _, err := fmt.Sscanf(strings.ReplaceAll(strings.TrimSpace(string(out)), ":", " "), "%d %f", &minutes, &seconds); err != nil {
			t.Fatalf("ps said %q: %v", out, err)
		}
		return time.Duration(minutes)*time.Minute + time.Duration(seconds*float64(time.Second))
	}
	time.Sleep(6 * time.Second) // starting up is not idling
	const window = 8 * time.Second
	before := cpu()
	time.Sleep(window)
	used := cpu() - before
	if share := float64(used) / float64(window); share > .10 {
		t.Fatalf("idle Constructor used %.0f%% of a core", share*100)
	}
	t.Logf("idle: %v of CPU in %v", used, window)
}
