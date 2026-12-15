//go:build (!darwin && !linux && !windows) || server || ((ios || android) && !cgo) || (linux && !android && !cgo && !purego && !(fluidui && !gtk3)) || (linux && !android && (gtk3 || gpuview)) || (windows && gpuview)

package window

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestUnsupportedWindow(t *testing.T) {
	_, err := NewWindow(nil, WindowOptions{})
	if !errors.Is(err, ErrUnsupportedPlatform) {
		t.Fatalf("got %v", err)
	}
}

func TestAPlatformWithoutTheToolkitSaysSoFromRun(t *testing.T) {
	app := application.New(application.Options{Name: "Unsupported"})
	app.Window.NewFluidWindow(application.FluidWindowOptions{Title: "Notes", Content: Content(func() fluidui.Element { return fluidui.Text("hello", "Hello") })})
	if err := app.Run(); !errors.Is(err, ErrUnsupportedPlatform) {
		t.Fatalf("got %v", err)
	}
}
