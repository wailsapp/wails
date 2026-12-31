package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// builtDevApp is what wails3 dev runs for a project made by newLiveProject.
const builtDevApp = "liverun"

// processRunning asks the system rather than the application's automation port, which
// closes before the process has gone and says nothing of a file it still holds.
func processRunning(name string) bool {
	if runtime.GOOS == "windows" {
		output, _ := exec.Command("tasklist", "/NH", "/FI", "IMAGENAME eq "+name+".exe").Output()
		return strings.Contains(strings.ToLower(string(output)), strings.ToLower(name)+".exe")
	}
	return exec.Command("pgrep", "-x", name).Run() == nil
}

func stopProcess(name string) {
	if runtime.GOOS == "windows" {
		_ = exec.Command("taskkill", "/F", "/T", "/IM", name+".exe").Run()
		return
	}
	_ = exec.Command("pkill", "-x", name).Run()
}

// refuseWrites takes away the right to create anything in a folder. Windows ignores
// the mode bits on a folder, so it needs an access control entry.
func refuseWrites(t *testing.T, folder string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		if err := os.Chmod(folder, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(folder, 0o755) })
		return
	}
	if output, err := exec.Command("icacls", folder, "/deny", "Everyone:(WD,AD)").CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v\n%s", err, output)
	}
	t.Cleanup(func() { _ = exec.Command("icacls", folder, "/remove:d", "Everyone").Run() })
}

// executablePath is a built program's name on this system.
func executablePath(path string) string {
	if runtime.GOOS == "windows" {
		return path + ".exe"
	}
	return path
}

// waitProcess fails a test unless the process starts.
func waitProcess(t *testing.T, name string) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); !processRunning(name); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%s did not start", name)
		}
	}
}

// waitProcessGone fails a test that leaves the process running.
func waitProcessGone(t *testing.T, name string) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); processRunning(name); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%s is still running", name)
		}
	}
}

// kill ends Constructor as a crash would, with no chance to stop what it ran.
func (a *constructorLive) kill() {
	a.t.Helper()
	if err := a.process.Kill(); err != nil {
		a.t.Fatal(err)
	}
	<-a.exited
}

// runPastALeftover presses Run, and stops what it finds still running if it asks to.
func (a *constructorLive) runPastALeftover() {
	a.t.Helper()
	a.showStage("test")
	a.click(a.widget(a.inspect(), "editor:run-app"))
	running := func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:console-state").Text == "Running"
	}
	state := a.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return running(s) || hasWidget(s, "editor:console-action") && findConstructorWidget(s, "editor:console-action").Text == "Stop it and run"
	})
	if !running(state) {
		a.t.Log("Run found the last one still going, and offered to stop it")
		a.click(a.widget(state, "editor:console-action"))
		a.waitLonger(buildLimit, running)
	}
}

// replaceable is what the next build needs of the last one's file, which Windows
// refuses while anything has it open.
func replaceable(t *testing.T, path string) {
	t.Helper()
	aside := path + ".aside"
	var err error
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if err = os.Rename(path, aside); err == nil {
			if err = os.Rename(aside, path); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("the next build could not replace it: %v", err)
}

// TestLiveDefaultWindowKeepsToTheScreen is an agent driving someone's real window: asked
// for no size, it must not open larger than the screen it is on. The other tests name
// a size, and get it.
func TestLiveDefaultWindowKeepsToTheScreen(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("reads the screen through Windows Forms")
	}
	output, err := exec.Command("powershell", "-NoProfile", "-Command",
		`Add-Type -AssemblyName System.Windows.Forms; $a = [System.Windows.Forms.Screen]::PrimaryScreen.WorkingArea; "$($a.Width) $($a.Height)"`).Output()
	if err != nil {
		t.Fatal(err)
	}
	var width, height float64
	if _, err := fmt.Sscan(string(output), &width, &height); err != nil {
		t.Fatalf("%q: %v", output, err)
	}
	liveNamesSize = false
	t.Cleanup(func() { liveNamesSize = true })
	app := launchConstructor(t)
	chrome := app.widget(app.settled(), "editor:chrome").Bounds
	t.Logf("screen %v by %v, window content %v by %v", width, height, chrome.W, chrome.H)
	if chrome.W > width || chrome.H > height {
		t.Fatalf("the window is %v by %v on a screen of %v by %v", chrome.W, chrome.H, width, height)
	}
}

// TestLiveRunLeavesNothingBehind asks the system what is left when a run ends each way
// it can. A process left over holds its file on Windows, and then the next build fails.
func TestLiveRunLeavesNothingBehind(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t)
	root := newLiveProject(t, wails3)
	t.Cleanup(func() { stopProcess(builtDevApp) })
	built := executablePath(filepath.Join(root, ".wails", "dev", runtime.GOOS+"-"+runtime.GOARCH, builtDevApp))
	page := filepath.Join(root, "views", "preferences.view.json")

	app := launchProject(t, page, liveWindow(wails3)...)
	app.settled()

	// Stop.
	first := app.run()
	if !processRunning(builtDevApp) {
		t.Fatalf("%s is not what this run started", builtDevApp)
	}
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
	first.waitGone(t)
	waitProcessGone(t, builtDevApp)
	replaceable(t, built)

	// The application closing by itself leaves the toolbar on Run, and nothing else.
	second := app.run()
	second.call("close_window", nil)
	second.waitGone(t)
	app.waitRunnable()
	waitProcessGone(t, builtDevApp)
	replaceable(t, built)

	// Closing the editor, with the run going.
	third := app.run()
	app.call("close_window", nil)
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:close-dialog").Open })
	app.click(app.widget(state, "editor:close-stop"))
	select {
	case err := <-app.exited:
		if err != nil {
			t.Fatalf("Constructor did not exit cleanly: %v", err)
		}
	case <-time.After(closeWait + 2*time.Second):
		t.Fatal("the window did not close")
	}
	third.waitGone(t)
	waitProcessGone(t, builtDevApp)
	replaceable(t, built)

	// Constructor killed, as a crash or Task Manager would. The next Run has to work
	// whatever was left: it must not fail on a file the last run still holds.
	crashed := launchProject(t, page, liveWindow(wails3)...)
	crashed.settled()
	crashed.run()
	crashed.kill()
	time.Sleep(2 * time.Second)
	t.Logf("after a crash, %s running: %v", builtDevApp, processRunning(builtDevApp))
	next := launchProject(t, page, liveWindow(wails3)...)
	next.settled()
	next.runPastALeftover()
}
