//go:build (!darwin && !linux && !windows && !js) || server || ((ios || android) && !cgo) || (linux && !android && !cgo && !purego && !(fluidui && !gtk3)) || (linux && !android && gtk3)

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
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{Title: "Notes", Content: Content(func() fluidui.Element { return fluidui.Text("Hello").ID("hello") })})
	if err := app.Run(); !errors.Is(err, ErrUnsupportedPlatform) {
		t.Fatalf("got %v", err)
	}
}
