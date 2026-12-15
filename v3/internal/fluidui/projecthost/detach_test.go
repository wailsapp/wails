package projecthost

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDetachRunsWithoutWaiting(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	command := fakeWails(t, `sleep 0.2; echo "$@" > "$MARKER"`)
	command.Env = []string{"MARKER=" + marker}
	started := time.Now()
	if err := command.Detach("", "constructor", "/project"); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(started); took > 150*time.Millisecond {
		t.Fatalf("Detach waited %v for the command", took)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(marker); err == nil && strings.TrimSpace(string(data)) == "constructor /project" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the command did not run")
}
