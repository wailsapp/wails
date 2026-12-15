package constructor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBuildDuringARunOffersToStopIt(t *testing.T) {
	e := consoleEditor(t)
	stops, builds := 0, 0
	e.OnStop = func() { stops++ }
	e.OnBuild = func() { builds++ }
	job := running(e, RunJob, "task: [run] ./bin/x-dev")
	e.ShowStage(stageDeploy)
	e.Tick()
	if e.widgets[deployBuild].Disabled {
		t.Fatal("Build should stay live while the app runs")
	}
	editorClick(t, e, deployBuild)
	if stops != 0 || builds != 0 {
		t.Fatal("pressing Build stopped the app without asking")
	}
	e.Tick()
	action := e.widgets["editor:console-action"]
	if action.Hidden || action.Text != "Stop it and build" {
		t.Fatalf("offer %+v", e.console.banner)
	}
	editorClick(t, e, "editor:console-action")
	if stops != 1 || builds != 0 {
		t.Fatalf("%d stops, %d builds before the app has gone", stops, builds)
	}
	job.end(e, nil)
	if builds != 1 {
		t.Fatalf("%d builds once it had gone", builds)
	}
}

// Windows refuses to start a program something else has open, as antivirus can a new
// one. That has to cost the person a moment, and not the app.
func TestARunThatCannotStartTriesAgainAndThenSaysWhy(t *testing.T) {
	e := consoleEditor(t)
	runs := 0
	e.OnRun = func() { runs++ }
	refused := func(job *fakeJob) {
		job.say(e, `  ERROR   task: Failed to run task "run": fork/exec C:\p\bin\x-dev.exe: The process cannot access the file because it is being used by another process.`, `  ERROR   process "wails3 task run" exited: exit status 1`)
		job.end(e, errors.New("exit status 1"))
	}
	for attempt := 1; attempt <= startRetries; attempt++ {
		refused(running(e, RunJob, "task: [run] ./bin/x-dev.exe"))
		if runs != attempt {
			t.Fatalf("attempt %d: %d runs", attempt, runs)
		}
	}
	refused(running(e, RunJob, "task: [run] ./bin/x-dev.exe"))
	if runs != startRetries {
		t.Fatalf("%d runs after giving up", runs)
	}
	if headline := e.console.headline; !strings.Contains(headline, "being used by another process") || !strings.Contains(headline, "press Run") {
		t.Fatalf("headline %q", headline)
	}
	// Pressing Run is a fresh start, with its own tries.
	refused(running(e, RunJob, "task: [run] ./bin/x-dev.exe"))
	if runs != startRetries+1 {
		t.Fatalf("%d runs after pressing Run", runs)
	}
}

func TestARunThatStartedIsNotTriedAgain(t *testing.T) {
	e := consoleEditor(t)
	e.OnRun = func() { t.Fatal("the app failing by itself is not a refusal to start it") }
	job := running(e, RunJob, "task: [run] ./bin/x-dev", "panic: boom")
	job.end(e, errors.New("exit status 2"))
	if !strings.Contains(e.console.headline, "The app stopped") {
		t.Fatalf("headline %q", e.console.headline)
	}
}

// A build stopped part way leaves a file the next build takes for finished.
func TestAProgramThatCouldNotStartGoesIfItIsTheProjects(t *testing.T) {
	e := consoleEditor(t)
	e.OnRun = func() {}
	directory, err := ProjectDirectory(e.Path)
	if err != nil {
		t.Fatal(err)
	}
	half := filepath.Join(directory, "bin", "x-dev")
	other := filepath.Join(directory, "x-dev")
	if err := os.MkdirAll(filepath.Dir(half), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{half, other} {
		if err := os.WriteFile(path, nil, 0o700); err != nil {
			t.Fatal(err)
		}
		job := running(e, RunJob, "task: [run] ./bin/x-dev", "task: Failed to run task \"run\": fork/exec "+path+": exec format error")
		job.end(e, errors.New("exit status 1"))
	}
	if _, err := os.Stat(half); err == nil {
		t.Fatal("the half-written program is still there")
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatalf("something outside the project's bin went: %v", err)
	}
}

func TestBuildAndPackageWaitForEachOther(t *testing.T) {
	e := consoleEditor(t)
	e.OnBuild, e.OnPackage = func() {}, func() {}
	job := running(e, BuildJob)
	e.Tick()
	for _, id := range []string{"editor:build-app", deployBuild, deployPackage} {
		button := e.widgets[id]
		if !button.Disabled || !strings.Contains(button.Tooltip, "One command") {
			t.Fatalf("%s during a build: disabled %v, tip %q", id, button.Disabled, button.Tooltip)
		}
	}
	job.end(e, nil)
	e.Tick()
	if e.widgets["editor:build-app"].Disabled || e.widgets["editor:build-app"].Tooltip != "" {
		t.Fatal("Build did not come back")
	}
	for _, id := range []string{deployBuild, deployPackage} {
		if button := e.widgets[id]; button.Disabled || button.Tooltip != deployTips[id] {
			t.Fatalf("%s did not come back: disabled %v, tip %q", id, button.Disabled, button.Tooltip)
		}
	}
}

func TestAResultCanBeOpened(t *testing.T) {
	e := consoleEditor(t)
	directory, _ := ProjectDirectory(e.Path)
	made := filepath.Join(directory, "bin", "x")
	if err := os.MkdirAll(filepath.Dir(made), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(made, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	var opened string
	e.OnOpenBuilt = func(path string) { opened = path }
	job := running(e, BuildJob, "task: [build] go build -tags production -o bin/x .")
	job.end(e, nil)
	e.Tick()
	if e.widgets["editor:console-open"].Hidden {
		t.Fatalf("no Open built app beside %+v", e.console.banner)
	}
	editorClick(t, e, "editor:console-open")
	if opened != made {
		t.Fatalf("opened %q, want %q", opened, made)
	}
	running(e, RunJob)
	e.Tick()
	if !e.widgets["editor:console-open"].Hidden {
		t.Fatal("Open built app outlived its result")
	}
}

func TestShowAppSaysWhenTheAppStayedBehind(t *testing.T) {
	e := consoleEditor(t)
	e.OnShowApp = func() error { return fmt.Errorf("asked: %w", ErrAppStayedBehind) }
	running(e, RunJob, "task: [run] ./bin/x")
	e.Tick()
	editorClick(t, e, "editor:show-app")
	for deadline := time.Now().Add(5 * time.Second); e.Status != "Windows kept the app behind: its taskbar button is flashing"; {
		if time.Now().After(deadline) {
			t.Fatalf("status %q", e.Status)
		}
		e.Tick()
	}
}

func TestShowAppIsThereWhileTheAppRuns(t *testing.T) {
	e := consoleEditor(t)
	asked := make(chan bool, 1)
	e.OnShowApp = func() error { asked <- true; return nil }
	e.Tick()
	if !e.widgets["editor:show-app"].Hidden {
		t.Fatal("nothing is running to show")
	}
	job := running(e, RunJob, "task: [run] ./bin/x")
	e.Tick()
	if e.widgets["editor:show-app"].Hidden {
		t.Fatal("no Show app while it runs")
	}
	editorClick(t, e, "editor:show-app")
	<-asked
	for e.Status != "Asked the app to come forward" {
		e.Tick()
	}
	job.end(e, nil)
	e.Tick()
	if !e.widgets["editor:show-app"].Hidden {
		t.Fatal("Show app outlived the app")
	}
}

func TestShowAppStatusDoesNotLinger(t *testing.T) {
	e := consoleEditor(t)
	e.shownApp = make(chan error, 1)
	e.shownApp <- nil
	e.Tick()
	if e.Status != "Asked the app to come forward" {
		t.Fatalf("it says %q", e.Status)
	}
	e.shownAppAt = time.Now().Add(-2 * showAppStatusFor)
	e.Tick()
	if e.Status != stageHint(e.stage) {
		t.Fatalf("it still says %q", e.Status)
	}
	e.shownApp <- nil
	e.Tick()
	e.Status = "Saved"
	e.shownAppAt = time.Now().Add(-2 * showAppStatusFor)
	e.Tick()
	if e.Status != "Saved" {
		t.Fatalf("a newer status was replaced by %q", e.Status)
	}
}
