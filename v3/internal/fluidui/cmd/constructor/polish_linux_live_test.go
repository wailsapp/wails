//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func xdotool(t *testing.T, args ...string) string {
	t.Helper()
	output, err := exec.Command("xdotool", args...).CombinedOutput()
	if err != nil {
		t.Logf("xdotool %v: %v: %s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

// appWindow is the application's window, which is the only one titled just this.
func appWindow(t *testing.T, title string) string {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if ids := strings.Fields(xdotool(t, "search", "--onlyvisible", "--name", title)); len(ids) > 0 {
			return ids[len(ids)-1]
		}
		if time.Now().After(deadline) {
			t.Fatalf("no window called %s", title)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

var windowPlace = regexp.MustCompile(`Position: (-?\d+),(-?\d+)`)

func windowXY(t *testing.T, id string) string {
	t.Helper()
	match := windowPlace.FindStringSubmatch(xdotool(t, "getwindowgeometry", id))
	if match == nil {
		t.Fatalf("no position for %s", id)
	}
	return match[1] + "," + match[2]
}

func waitForActive(t *testing.T, id string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for xdotool(t, "getactivewindow") != id {
		if time.Now().After(deadline) {
			t.Fatalf("window %s never became active, %s is", id, xdotool(t, "getactivewindow"))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// processEnvironment is nil for a process that has gone.
func processEnvironment(pid string) []string {
	data, err := os.ReadFile(filepath.Join("/proc", pid, "environ"))
	if err != nil {
		return nil
	}
	return strings.Split(string(data), "\x00")
}

// TestLiveLinuxRunsAndPackage is the tester's path on X11: Run opens behind Constructor,
// a later Run goes back where the window was and leaves focus alone, Show app raises
// it, and after Package Open built app runs the AppImage with this session's software
// setting, as the README says. Set WAILS_FLUIDUI_SOFTWARE=1, as the README says to for a
// machine with no GPU.
func TestLiveLinuxRunsAndPackage(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	if _, err := exec.LookPath("xdotool"); err != nil {
		t.Skip("needs xdotool")
	}
	useSmallScreen(t)
	liveLimit = 12 * time.Minute
	root := newLiveProject(t, wails3)
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	t.Cleanup(func() { _ = exec.Command("pkill", "-f", "liverun").Run() })

	// The first Run opens behind Constructor, as its rebuilds do.
	constructor := appWindow(t, "^Constructor")
	xdotool(t, "windowactivate", "--sync", constructor)
	waitForActive(t, constructor)
	app.run()
	window := appWindow(t, "^Preferences$")
	time.Sleep(1500 * time.Millisecond)
	if got := xdotool(t, "getactivewindow"); got != constructor {
		t.Fatalf("the first Run took focus: %s is active, not %s", got, constructor)
	}
	first := windowXY(t, window)
	xdotool(t, "windowmove", window, "120", "90")
	time.Sleep(time.Second) // the place is noted every 300ms
	moved := windowXY(t, window)
	if moved == first {
		t.Fatalf("the window did not move from %s", first)
	}
	xdotool(t, "windowactivate", "--sync", constructor)
	waitForActive(t, constructor)

	app.click(app.widget(app.settled(), "editor:show-app"))
	waitForActive(t, window)
	t.Log("Show app raised the window")

	xdotool(t, "windowactivate", "--sync", constructor)
	waitForActive(t, constructor)
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
	xdotool(t, "windowactivate", "--sync", constructor)

	app.run()
	window = appWindow(t, "^Preferences$")
	time.Sleep(1500 * time.Millisecond)
	if got := windowXY(t, window); got != moved {
		t.Fatalf("the later Run opened at %s, not %s", got, moved)
	}
	if got := xdotool(t, "getactivewindow"); got != constructor {
		t.Fatalf("the later Run took focus: %s is active, not %s", got, constructor)
	}
	t.Logf("the later Run came back at %s and left focus on Constructor", moved)
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()

	app.showStage("deploy")
	app.click(app.widget(app.inspect(), "editor:package-app"))
	state := app.waitResult("Packaged ")
	app.screenshot("linux-packaged.png")
	var names []string
	for _, w := range state {
		if strings.HasSuffix(w.ID, ":name") && strings.HasPrefix(w.ID, "editor:console-made:rows:") {
			names = append(names, w.Text)
		}
	}
	t.Logf("banner %q, listed %v", findConstructorWidget(state, "editor:console-banner").Text, names)
	if len(names) == 0 || !strings.HasSuffix(names[0], ".AppImage") {
		t.Fatalf("the AppImage does not lead: %v", names)
	}
	if slices.ContainsFunc(names, func(name string) bool { return strings.Contains(name, "-dev") }) {
		t.Fatalf("a development binary is listed: %v", names)
	}

	app.click(app.widget(state, "editor:console-open"))
	deadline := time.Now().Add(30 * time.Second)
	pid := ""
	var environment []string
	for environment == nil {
		output, _ := exec.Command("pgrep", "-f", names[0]).Output()
		// An AppImage hands over to a child, so the first one found can go at any moment.
		for _, candidate := range strings.Fields(string(output)) {
			if environment = processEnvironment(candidate); environment != nil {
				pid = candidate
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("Open built app did not run the AppImage")
		}
		time.Sleep(200 * time.Millisecond)
	}
	// The choice of software rendering, made before Constructor started, goes with it:
	// a built application refuses a software device unless someone says it may.
	if !slices.Contains(environment, "WAILS_FLUIDUI_SOFTWARE=1") {
		t.Fatal("the packaged application was not given the session's software setting")
	}
	time.Sleep(5 * time.Second)
	app.screenshot("linux-opened.png")
	t.Log(fmt.Sprintf("process %s runs %s with WAILS_FLUIDUI_SOFTWARE=1", pid, names[0]))

	app.click(app.widget(app.inspect(), "editor:console-action"))
	time.Sleep(3 * time.Second)
	t.Logf("windows after Reveal: %s", xdotool(t, "search", "--onlyvisible", "--class", "Thunar"))
}
