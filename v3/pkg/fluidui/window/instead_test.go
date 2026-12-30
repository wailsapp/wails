//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server)

package window

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const insteadApp = "FLUIDUI_TEST_INSTEAD_APP" // has a test process be that application

func init() {
	if os.Getenv(insteadApp) != "" {
		runtime.LockOSThread() // the application's main thread
	}
}

func TestMain(m *testing.M) {
	if os.Getenv(insteadApp) == "" {
		os.Exit(m.Run())
	}
	if err := runInsteadApp(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
}

// runInsteadApp has one window, which cannot be drawn, and another that opens instead. That
// takes a while, and the application ends with its last window.
func runInsteadApp() error {
	app := application.New(application.Options{Name: "Instead", Mac: application.MacOptions{
		ActivationPolicy: application.ActivationPolicyAccessory, ApplicationShouldTerminateAfterLastWindowClosed: true,
	}})
	unseen := application.WebviewWindowOptions{
		Width: 300, Height: 200, Frameless: true, ShowInactive: true,
		InitialPosition: application.WindowXY, X: -9000, Y: -9000, // nobody has to see it
	}
	var second *Window
	var failure error
	_, err := NewWindow(app, WindowOptions{
		Window:  unseen,
		NewView: func() (*View, error) { return nil, errors.New("no graphics") },
		instead: func() bool {
			time.Sleep(300 * time.Millisecond)
			options := hosted{content: func() fluidui.Element { return fluidui.Text("Instead") }, settings: collect(nil)}.windowOptions(unseen)
			options.FrameLimit = 3
			second, failure = NewWindow(app, options)
			return true
		},
	})
	if err != nil {
		return err
	}
	if err := app.Run(); err != nil {
		return err
	}
	switch {
	case failure != nil:
		return failure
	case second == nil:
		return errors.New("the application ended with the window that failed")
	}
	select {
	case <-second.Done(): // it drew its frames, and closed
		return second.Err()
	default:
		return errors.New("the application ended while the second window was open")
	}
}

func TestAWindowThatCannotBeDrawnIsReplaced(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("no display")
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable)
	cmd.Env = append(os.Environ(), insteadApp+"=1")
	if runtime.GOOS != "darwin" { // the second window has to draw where there is no graphics card, too
		cmd.Env = append(cmd.Env, "WAILS_FLUIDUI_SOFTWARE=1")
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
}
