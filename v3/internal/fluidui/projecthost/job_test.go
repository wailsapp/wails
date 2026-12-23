package projecthost

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/features"
	"github.com/wailsapp/wails/v3/internal/wake/events"
)

// fakeWails is a script standing in for wails3.
func fakeWails(t *testing.T, script string) Command {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script")
	}
	path := filepath.Join(t.TempDir(), "wails3")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	return Command{Path: path}
}

func collect(t *testing.T, job *Job) []string {
	t.Helper()
	select {
	case <-job.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the job did not finish")
	}
	lines, _ := job.Drain()
	return lines
}

func TestJobStreamsBothOutputsAndReportsFailure(t *testing.T) {
	job, err := fakeWails(t, "echo out; echo err >&2; exit 3\n").Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lines := collect(t, job)
	if got := strings.Join(lines, " "); !strings.Contains(got, "out") || !strings.Contains(got, "err") {
		t.Fatalf("lines = %v", lines)
	}
	var failed *exec.ExitError
	if err := job.Err(); err == nil || !asExit(err, &failed) || failed.ExitCode() != 3 {
		t.Fatalf("err = %v", err)
	}
	if job.Running() {
		t.Fatal("still running")
	}
}

func asExit(err error, target **exec.ExitError) bool {
	exit, ok := err.(*exec.ExitError)
	*target = exit
	return ok
}

func TestJobUsesTheSameWailsFirstOnPath(t *testing.T) {
	command := fakeWails(t, `echo "$PATH"`+"\n")
	job, err := command.Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lines := collect(t, job)
	if len(lines) != 1 || !strings.HasPrefix(lines[0], filepath.Dir(command.Path)) {
		t.Fatalf("PATH = %v", lines)
	}
}

func TestStopLetsTheCommandFinishItself(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "cleaned")
	job, err := fakeWails(t, "trap 'touch "+marker+"; exit 0' INT\necho ready\nwhile :; do sleep 0.05; done\n").Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// An interrupt before the trap is set would end the shell, so wait for it to be.
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if lines, _ := job.Drain(); len(lines) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the command never started")
		}
	}
	job.Stop()
	collect(t, job)
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("the command was killed instead of interrupted")
	}
}

func TestDrainBoundsWhatItHolds(t *testing.T) {
	job, err := fakeWails(t, "i=0; while [ $i -lt 2500 ]; do echo $i; i=$((i+1)); done\n").Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	<-job.Done()
	lines, dropped := job.Drain()
	if len(lines) != maxLines || dropped != 500 {
		t.Fatalf("%d lines, %d dropped", len(lines), dropped)
	}
}

func TestALineTooLongToKeepDoesNotBlockTheCommand(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "finished")
	script := "head -c 2097152 /dev/zero | tr '\\0' x\necho\ntouch " + marker + "\n"
	job, err := fakeWails(t, script).Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	collect(t, job)
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("the command did not get past its long line")
	}
}

func TestStopEndsACommandThatIgnoresIt(t *testing.T) {
	job, err := fakeWails(t, "trap '' INT\nwhile :; do sleep 1; done\n").Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	job.Stop()
	select {
	case <-job.Done():
	case <-time.After(stopGrace + 5*time.Second):
		t.Fatal("Stop waited forever")
	}
}

func TestChildrenPrintNoFooter(t *testing.T) {
	job, err := fakeWails(t, `echo "$WAILS_MCP_CHILD"`+"\n").Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if lines := collect(t, job); len(lines) != 1 || lines[0] != "1" {
		t.Fatalf("WAILS_MCP_CHILD = %v", lines)
	}
}

func TestAWakeJobSeparatesEventsFromOutput(t *testing.T) {
	event, err := events.Encode(events.Event{Kind: events.StepStarted, Step: "compile"})
	if err != nil {
		t.Fatal(err)
	}
	command := fakeWails(t, "echo 'a line'\nprintf '%s\\n' '"+event+"'\nprintf 'half'; printf '%s\\n' '"+event+"'\n")
	command.Events = true
	job, err := command.Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lines := collect(t, job)
	if strings.Join(lines, "|") != "a line|half" {
		t.Fatalf("lines = %q", lines)
	}
	got := job.DrainEvents()
	if len(got) != 2 || got[0].Step != "compile" {
		t.Fatalf("events = %+v", got)
	}
	if job.DrainEvents() != nil {
		t.Fatal("events were given twice")
	}
}

// Stop ends stdin, and that alone: this stand-in ignores the interrupt, which is what
// shows it was not needed. What wails3 does with stdin is tested beside that code.
func TestStoppingAWakeJobEndsItsStdin(t *testing.T) {
	command := fakeWails(t, "trap '' INT\ncat >/dev/null\necho stdin ended\n")
	command.Events = true
	job, err := command.Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	job.Stop()
	if lines := collect(t, job); strings.Join(lines, "") != "stdin ended" {
		t.Fatalf("lines = %q", lines)
	}
	if job.Err() != nil {
		t.Fatalf("the job ended by itself: %v", job.Err())
	}
}

func TestAWakeJobIsToldItIsOne(t *testing.T) {
	command := fakeWails(t, "echo \"$"+events.WireEnv+" $"+features.WakeEnv+"\"\n")
	command.Events = true
	job, err := command.Start(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if lines := collect(t, job); strings.Join(lines, "") != "1 1" {
		t.Fatalf("lines = %q", lines)
	}
}
