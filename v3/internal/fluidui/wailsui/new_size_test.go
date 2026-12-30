//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server)

package wailsui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// newSizeChildApp sets a window's size as it opens, and holds it against a window that
// opens at that size.
func newSizeChildApp() {
	checkDevice = func(*gpudevice.Policy) (gpudevice.Info, error) { return gpudevice.Info{}, nil }
	app := application.New(application.Options{
		Name: "New size",
		Mac:  application.MacOptions{ActivationPolicy: application.ActivationPolicyAccessory},
	})
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
	open := func(width, height int) *application.WebviewWindow {
		window, err := NewWindow(app, Options{
			Window: application.WebviewWindowOptions{
				Width: width, Height: height, Frameless: true, ShowInactive: true,
				InitialPosition: application.WindowXY, X: -9000, Y: -9000, // nobody has to see it
			},
			OnError:    fail,
			NewSession: sessionWithImage,
		})
		if err != nil {
			fail(err)
		}
		return window.Native
	}
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		want := open(420, 360)
		window := open(300, 200)
		window.SetSize(420, 360)
		for end := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			width, height := window.Size()
			wantWidth, wantHeight := want.Size()
			if width == wantWidth && height == wantHeight && width > 300 {
				app.Quit()
				return
			}
			if time.Now().After(end) {
				fail(fmt.Errorf("the window is %d×%d, want %d×%d", width, height, wantWidth, wantHeight))
			}
		}
	})
	if err := app.Run(); err != nil {
		fail(err)
	}
}

func TestAWindowKeepsASizeSetWhileItOpens(t *testing.T) {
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
	cmd.Env = append(os.Environ(), childApp+"=new size")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
}
