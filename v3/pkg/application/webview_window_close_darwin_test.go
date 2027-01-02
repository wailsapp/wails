//go:build darwin && !ios && !server && !purego

package application

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application/internal/mainthreadharness"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// TestMacOSLaunchPolicyDoesNotPinWindowInWorkerAutoreleasePool covers #6620.
// App.Run starts permanent event readers and AppKit launches only once. Keep
// both the native observers and the application in a fresh process per run.
func TestMacOSLaunchPolicyDoesNotPinWindowInWorkerAutoreleasePool(t *testing.T) {
	const child = "WAILS_TEST_LAUNCH_POLICY"
	if os.Getenv(child) == "1" {
		runLaunchPolicyTest(t)
		return
	}
	if !appKitReady {
		t.Skip("AppKit is not available")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 70*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v", "-test.timeout=60s")
	cmd.Env = append(os.Environ(), child+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("launch subprocess: %v\n%s", err, out)
	}
	// Terminating on last-window close could exit successfully before the
	// lifetime assertions. Require the child test itself to have finished.
	if !bytes.Contains(out, []byte("--- PASS: "+t.Name()+" ")) {
		t.Fatalf("launch subprocess exited before completing the test\n%s", out)
	}
}

func runLaunchPolicyTest(t *testing.T) {
	app := New(Options{
		Name:      "LaunchPolicyLeakTest",
		Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		Transport: nullTransport{},
		Mac: MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
			ActivationPolicy: ActivationPolicyRegular,
		},
	})

	// Hooks finish before listeners start. This guarantees the window is
	// visible when the real ApplicationDidFinishLaunching listener activates
	// the app, regardless of how Go schedules pending windows at startup.
	var launch *macosWebviewWindow
	var launchRefs mainthreadharness.WindowRefs
	ready := make(chan bool, 1)
	app.Event.RegisterApplicationEventHook(events.Mac.ApplicationDidFinishLaunching, func(*ApplicationEvent) {
		InvokeSync(func() {
			launch, launchRefs = newLaunchTestWindow(92001)
			ready <- mainthreadharness.ObserveLaunch()
		})
	})
	done := make(chan error, 1)
	scheduleOnMainForTest(func() { done <- app.Run() })
	var observing bool
	select {
	case observing = <-ready:
	case err := <-done:
		t.Fatalf("App.Run returned before launch: %v", err)
	case <-time.After(10 * time.Second):
		scheduleOnMainForTest(mainthreadharness.StopApp)
		t.Fatal("ApplicationDidFinishLaunching did not arrive")
	}
	defer func() {
		scheduleOnMainForTest(mainthreadharness.StopApp)
		if err := <-done; err != nil {
			t.Errorf("App.Run: %v", err)
		}
	}()
	if !observing {
		t.Fatal("could not observe the native launch methods")
	}
	waitForLaunchCalls(t)
	checkLaunchWindowRelease(t, launch, launchRefs)
}

func waitForLaunchCalls(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); ; {
		missing, offMain := mainthreadharness.LaunchCalls()
		if len(missing) == 0 {
			if len(offMain) != 0 {
				t.Errorf("launch calls made off the main thread: %v", offMain)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("missing launch calls: %v (off main: %v)", missing, offMain)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func checkLaunchWindowRelease(t *testing.T, launch *macosWebviewWindow, launchRefs mainthreadharness.WindowRefs) {
	t.Helper()
	// The control uses exactly the same window and close path, but did not
	// exist during activation. A slow teardown alone cannot identify an owner.
	var controlRefs mainthreadharness.WindowRefs
	InvokeSync(func() {
		control, refs := newLaunchTestWindow(92002)
		controlRefs = refs
		if a, b := launchRefs.Alive(), controlRefs.Alive(); len(a) != 3 || len(b) != 3 {
			t.Errorf("incomplete probes before close: launch=%v control=%v", a, b)
		}
		launch.close()
		control.close()
	})
	defer InvokeSync(func() {
		launchRefs.Free()
		controlRefs.Free()
	})
	start := time.Now()
	for {
		var startup, control []string
		InvokeSync(func() {
			mainthreadharness.WakeApp()
			startup, control = launchRefs.Alive(), controlRefs.Alive()
		})
		if len(startup) == 0 && len(control) == 0 {
			return
		}
		if time.Since(start) >= 10*time.Second {
			t.Errorf("still alive 10s after close: launch=%v control=%v", startup, control)
			diagnoseLaunchTimeout(t, launchRefs, controlRefs)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func newLaunchTestWindow(id uint) (*macosWebviewWindow, mainthreadharness.WindowRefs) {
	opts := WebviewWindowOptions{Title: "LaunchLeakTest", Width: 320, Height: 240}
	win := &macosWebviewWindow{parent: &WebviewWindow{id: id, options: opts}}
	win.nsWindow = win.createContentWindow(opts)
	win.show()
	return win, mainthreadharness.WatchWindow(win.nsWindow)
}
