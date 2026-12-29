package main

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestFreeLoopbackAddressIsFree(t *testing.T) {
	address, err := freeLoopbackAddress()
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	listener.Close()
	if !strings.HasPrefix(address, "127.0.0.1:") {
		t.Fatalf("address %q is not loopback", address)
	}
}

func TestAdHocSignatureIsRecognised(t *testing.T) {
	if !adHocSigned("Identifier=com.example.x\nSignature=adhoc\nTeamIdentifier=not set\n") {
		t.Fatal("an ad-hoc signature went unnoticed")
	}
	if adHocSigned("Authority=Developer ID Application: Wails\nTeamIdentifier=ABCDE12345\n") {
		t.Fatal("a Developer ID signature was called ad-hoc")
	}
	if describeResult("/project/bin/x") != "" {
		t.Fatal("a bare binary is not an application bundle")
	}
}

func runnerEditor(t *testing.T) *constructor.Editor {
	t.Helper()
	doc, err := constructor.NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	editor, err := constructor.NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	return editor
}

func TestOnlyViewProjectsCanBeRun(t *testing.T) {
	editor := runnerEditor(t)
	runner := attachProjectRunner(editor, "wails3")
	if editor.OnRun != nil || editor.OnBuild != nil || editor.OnPackage != nil || editor.OnStop != nil {
		t.Fatal("a constructor.json project was offered commands")
	}
	view := filepath.Join(t.TempDir(), "main"+viewdoc.ViewFileSuffix)
	editor.SetPath(view)
	runner.projectChanged(view)
	if editor.OnRun == nil || editor.OnBuild == nil || editor.OnPackage == nil || editor.OnStop == nil {
		t.Fatal("a view project was not offered commands")
	}
}

// fakeProject is a view project and a wails3 that runs until it is interrupted.
func fakeProject(t *testing.T) (view, wails3 string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script")
	}
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	wails3 = filepath.Join(directory, "wails3")
	if err := os.WriteFile(wails3, []byte("#!/bin/sh\ntrap 'exit 0' INT\nwhile :; do sleep 0.05; done\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(directory, "main"+viewdoc.ViewFileSuffix), wails3
}

func TestRunKeepsAutomationOnLoopback(t *testing.T) {
	view, wails3 := fakeProject(t)
	seen := filepath.Join(filepath.Dir(view), "address")
	script := "#!/bin/sh\necho \"$WAILS_FLUIDUI_MCP\" > '" + seen + ".tmp'\nmv '" + seen + ".tmp' '" + seen + "'\ntrap 'exit 0' INT\nwhile :; do sleep 0.05; done\n"
	if err := os.WriteFile(wails3, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	editor := runnerEditor(t)
	editor.SetPath(view)
	runner := attachProjectRunner(editor, wails3)
	runner.run()
	t.Cleanup(runner.close)
	var address []byte
	for deadline := time.Now().Add(5 * time.Second); len(address) == 0 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		address, _ = os.ReadFile(seen)
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(string(address)))
	if err != nil {
		t.Fatalf("the app was given %q: %v", address, err)
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		t.Fatalf("the app was given %q, which is not loopback", address)
	}
	if note := automationNote(string(address)); !strings.Contains(note, "this computer only") {
		t.Fatalf("the Console does not say who can reach it: %q", note)
	}
}

func TestRunOffersToReplaceARunningDev(t *testing.T) {
	view, wails3 := fakeProject(t)
	project := filepath.Dir(view)
	claim, err := devrun.Take(project)
	if err != nil || claim == nil {
		t.Fatalf("claim %v, err %v", claim, err)
	}
	t.Cleanup(claim.Release)
	editor := runnerEditor(t)
	editor.SetPath(view)
	runner := attachProjectRunner(editor, wails3)
	t.Cleanup(runner.close)
	runner.run()
	if editor.JobRunning() {
		t.Fatal("started a second run")
	}
	if !strings.Contains(editor.Status, "already running") {
		t.Fatalf("status %q", editor.Status)
	}

	// Stop it and run.
	other, ok := devrun.Find(project)
	if !ok {
		t.Fatal("the run was not found")
	}
	runner.replace(other)
	if !editor.JobRunning() {
		t.Fatal("the Console is not following the stop")
	}
	select {
	case <-claim.Stopped():
	case <-time.After(5 * time.Second):
		t.Fatal("the other run was not asked to stop")
	}
	claim.Release()
	for deadline := time.Now().Add(5 * time.Second); runner.job == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("Run did not follow the stop: %s", editor.Status)
		}
		editor.Tick()
	}
}

func TestRunIgnoresAStaleRun(t *testing.T) {
	view, wails3 := fakeProject(t)
	claim, err := devrun.Take(filepath.Dir(view))
	if err != nil || claim == nil {
		t.Fatalf("claim %v, err %v", claim, err)
	}
	claim.Release()
	editor := runnerEditor(t)
	editor.SetPath(view)
	runner := attachProjectRunner(editor, wails3)
	t.Cleanup(runner.close)
	runner.run()
	if !editor.JobRunning() {
		t.Fatalf("nothing started: %s", editor.Status)
	}
}

func TestLeavingAProjectStopsItsJob(t *testing.T) {
	view, wails3 := fakeProject(t)
	editor := runnerEditor(t)
	editor.SetPath(view)
	runner := attachProjectRunner(editor, wails3)
	runner.run()
	if !editor.JobRunning() {
		t.Fatalf("nothing started: %s", editor.Status)
	}
	job := runner.job
	t.Cleanup(runner.close)

	runner.projectChanged(filepath.Join(filepath.Dir(view), "other"+viewdoc.ViewFileSuffix))
	select {
	case <-job.Done():
		t.Fatal("another view of the project stopped the app")
	case <-time.After(150 * time.Millisecond):
	}

	elsewhere := filepath.Join(t.TempDir(), "main"+viewdoc.ViewFileSuffix)
	if err := os.WriteFile(filepath.Join(filepath.Dir(elsewhere), "go.mod"), []byte("module y\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runner.projectChanged(elsewhere)
	select {
	case <-job.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("the app outlived its project")
	}
}

func TestCloseWaitsForTheJob(t *testing.T) {
	view, wails3 := fakeProject(t)
	editor := runnerEditor(t)
	editor.SetPath(view)
	runner := attachProjectRunner(editor, wails3)
	runner.run()
	job := runner.job
	runner.close()
	if job.Running() {
		t.Fatal("closing left the job running")
	}
}

func TestMissingWails3IsReportedInTheConsole(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	editor := runnerEditor(t)
	editor.SetPath(filepath.Join(t.TempDir(), "main"+viewdoc.ViewFileSuffix))
	runner := attachProjectRunner(editor, "")
	runner.run()
	if !strings.Contains(editor.Status, "wails3 was not found") {
		t.Fatalf("status %q", editor.Status)
	}
	if editor.JobRunning() {
		t.Fatal("nothing should be running")
	}
	runner.stop()
	runner.close()
}

func TestEachRunRecordsToAFileOfItsOwn(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	r := &projectRunner{}
	first, err := r.newTrace()
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Dir(first)
	info, err := os.Stat(folder)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("anyone can read %s: %v", folder, info.Mode())
	}
	second, err := r.newTrace()
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("the runs share a file")
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Fatalf("the last run's file stayed: %v", err)
	}
	r.close()
	if _, err := os.Stat(filepath.Dir(second)); !os.IsNotExist(err) {
		t.Fatalf("closing left the recording behind: %v", err)
	}
}

// A phone's buttons each have one way of asking Wake: an .ipa is only made through a
// profile, an .aab through a format, and signing is a command of its own.
func TestAPhonesButtonsRunTheRightCommand(t *testing.T) {
	view, wails3 := fakeProject(t)
	seen := filepath.Join(filepath.Dir(view), "arguments")
	script := "#!/bin/sh\necho \"$*\" >> '" + seen + "'\n"
	if err := os.WriteFile(wails3, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	editor := runnerEditor(t)
	editor.SetPath(view)
	runner := attachProjectRunner(editor, wails3)
	t.Cleanup(runner.close)
	for _, step := range []struct {
		press func()
		want  string
	}{
		{func() { editor.OnPackageProfile("ios-device") }, "build ios-device"},
		{func() { editor.OnBuildTarget("ios/arm64") }, "build --targets ios/arm64"},
		{func() { editor.OnPackageTarget("android/arm64", []string{"aab"}) }, "package --targets android/arm64 --formats aab"},
		{func() { editor.OnSignTarget("android/arm64", []string{"aab"}) }, "sign --targets android/arm64 --formats aab"},
	} {
		if err := os.Remove(seen); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		step.press()
		var got []byte
		for deadline := time.Now().Add(5 * time.Second); len(got) == 0 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			got, _ = os.ReadFile(seen)
		}
		if strings.TrimSpace(string(got)) != step.want {
			t.Fatalf("ran %q, want %q", got, step.want)
		}
		for deadline := time.Now().Add(5 * time.Second); editor.JobRunning() && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			editor.Tick()
		}
	}
}
