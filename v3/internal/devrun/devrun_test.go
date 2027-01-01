package devrun

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func take(t *testing.T, project string) *Claim {
	t.Helper()
	claim, err := Take(project)
	if err != nil || claim == nil {
		t.Fatalf("claim %v, err %v", claim, err)
	}
	t.Cleanup(claim.Release)
	return claim
}

func TestAClaimIsFoundAndRefusesAnother(t *testing.T) {
	project := t.TempDir()
	if _, ok := Find(project); ok {
		t.Fatal("found a run on a new project")
	}
	claim := take(t, project)
	run, ok := Find(project)
	if !ok || run.PID != os.Getpid() {
		t.Fatalf("found %+v, %v", run, ok)
	}
	if _, ok := Find(t.TempDir()); ok {
		t.Fatal("another project was taken for this one")
	}
	_, err := Take(project)
	var running *RunningError
	if !errors.As(err, &running) || running.Run.PID != os.Getpid() {
		t.Fatalf("a second claim gave %v", err)
	}
	claim.Release()
	if _, ok := Find(project); ok {
		t.Fatal("a released project is still claimed")
	}
	take(t, project)
}

func TestAProjectIsTheSameThroughALink(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "project")
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(project, link); err != nil {
		t.Skip("no symbolic links here")
	}
	take(t, project)
	if _, ok := Find(link); !ok {
		t.Fatal("the same folder by another path was not found")
	}
}

func record(t *testing.T, project, contents string) string {
	t.Helper()
	path, err := file(project)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(path) })
	return path
}

func TestAStaleRecordBlocksNothing(t *testing.T) {
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := closed.Addr().String()
	closed.Close()

	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	go func() {
		for {
			connection, err := silent.Accept()
			if err != nil {
				return
			}
			defer connection.Close()
		}
	}()

	claimed := t.TempDir()
	other := take(t, claimed)
	otherRun, _ := Find(claimed)
	_ = other

	for name, contents := range map[string]string{
		"garbage":               "not json",
		"empty":                 "",
		"a dead run":            fmt.Sprintf(`{"pid":%d,"address":%q,"token":"x"}`, os.Getpid(), address),
		"a port someone reused": fmt.Sprintf(`{"pid":%d,"address":%q,"token":"x"}`, os.Getpid(), silent.Addr()),
		"another run's port":    fmt.Sprintf(`{"pid":%d,"address":%q,"token":"x"}`, otherRun.PID+1, otherRun.Address),
	} {
		t.Run(name, func(t *testing.T) {
			project := t.TempDir()
			path := record(t, project, contents)
			if _, ok := Find(project); ok {
				t.Fatal("a stale record counted as a run")
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("the stale record stayed: %v", err)
			}
			record(t, project, contents)
			take(t, project)
		})
	}
}

func TestStopAsksTheRunToEnd(t *testing.T) {
	project := t.TempDir()
	claim := take(t, project)
	run, ok := Find(project)
	if !ok {
		t.Fatal("not found")
	}
	result := make(chan error, 1)
	go func() { result <- run.Stop() }()
	select {
	case <-claim.Stopped():
	case <-time.After(5 * time.Second):
		t.Fatal("the run was not told")
	}
	claim.Release()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Stop did not notice the run end")
	}
}

func TestStopNeedsTheToken(t *testing.T) {
	project := t.TempDir()
	claim := take(t, project)
	run, _ := Find(project)
	connection, err := run.connect()
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(connection, "wrong")
	connection.Close()
	select {
	case <-claim.Stopped():
		t.Fatal("stopped without the token")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestStoppingAGoneRunIsFine(t *testing.T) {
	project := t.TempDir()
	claim := take(t, project)
	run, _ := Find(project)
	claim.Release()
	if err := run.Stop(); err != nil {
		t.Fatal(err)
	}
}

func TestANilClaimIsUsable(t *testing.T) {
	var claim *Claim
	claim.Release()
	if claim.Stopped() != nil {
		t.Fatal("a nil claim was stopped")
	}
}

func TestARunStartsWhereTheLastOneLeftItsWindows(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	project := t.TempDir()
	claim, err := Take(project)
	if err != nil || claim == nil {
		t.Fatalf("claim %v, %v", claim, err)
	}
	if err := os.WriteFile(claim.WindowState(), []byte(`{"Home":{"x":40,"focused":true}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	claim.KeepWindows(false)
	state := claim.WindowState()
	claim.Release()
	data, err := os.ReadFile(state)
	if err != nil {
		t.Fatalf("the places went with the run: %v", err)
	}
	if !strings.Contains(string(data), `"focused":false`) || !strings.Contains(string(data), `"x":40`) {
		t.Fatalf("state %s", data)
	}
}

// A terminal's wails3 dev is someone asking to see the window, so it takes the focus
// there, in the place it was left.
func TestARunFromATerminalTakesFocus(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	claim, err := Take(t.TempDir())
	if err != nil || claim == nil {
		t.Fatalf("claim %v, %v", claim, err)
	}
	if err := os.WriteFile(claim.WindowState(), []byte(`{"Home":{"x":40,"focused":false}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	claim.KeepWindows(true)
	state := claim.WindowState()
	claim.Release()
	data, err := os.ReadFile(state)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"focused":true`) || !strings.Contains(string(data), `"x":40`) {
		t.Fatalf("state %s", data)
	}
}
