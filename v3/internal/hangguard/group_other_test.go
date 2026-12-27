//go:build !unix

package hangguard

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// A taskkill that stalls does not hold kill, so the deadline still ends the child:
// taskkill here is this test binary, which hangs, found first on PATH.
func TestAStalledTaskkillDoesNotHoldTheKill(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("taskkill is Windows'")
	}
	cmd := child("hang")
	if err := Start(cmd); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { _ = cmd.Wait(); close(ended) }()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-ended
	})
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "taskkill.exe"), self, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv(helper, "hang")
	done := make(chan struct{})
	go func() { kill(cmd); close(done) }()
	select {
	case <-done:
	case <-time.After(grace + 10*time.Second):
		t.Fatal("kill waited on a taskkill that stalled")
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the child still runs after kill")
	}
}
