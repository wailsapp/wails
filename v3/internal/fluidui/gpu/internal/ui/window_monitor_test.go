//go:build !android && !ios && !js

package ui

import (
	"image"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/glfw"
)

func TestWindowMonitorMixedRefresh(t *testing.T) {
	slow := &Monitor{boundsInGLFWPixels: image.Rect(-1920, 0, 0, 1080), videoMode: &glfw.VidMode{RefreshRate: 60}}
	fast := &Monitor{boundsInGLFWPixels: image.Rect(0, 0, 2560, 1440), videoMode: &glfw.VidMode{RefreshRate: 120}}
	all := monitors{monitors: []*Monitor{slow, fast}}
	for _, tc := range []struct {
		name           string
		bounds         image.Rectangle
		previous, want *Monitor
	}{
		{"negative coordinates", image.Rect(-1800, 100, -800, 800), fast, slow},
		{"fast display", image.Rect(100, 100, 1100, 800), slow, fast},
		{"top left on slow, majority on fast", image.Rect(-100, 100, 900, 800), slow, fast},
		{"majority on slow", image.Rect(-900, 100, 100, 800), fast, slow},
		{"tie retains fast", image.Rect(-500, 100, 500, 800), fast, fast},
		{"tie retains slow", image.Rect(-500, 100, 500, 800), slow, slow},
		{"tie without history", image.Rect(-500, 100, 500, 800), nil, slow},
		{"outside", image.Rect(3000, 0, 4000, 800), fast, nil},
		{"edge only", image.Rect(-100, -100, 100, 0), slow, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := all.monitorFromWindowBounds(tc.bounds, tc.previous); got != tc.want {
				t.Fatalf("selected %p, want %p", got, tc.want)
			}
		})
	}
	all.monitors = []*Monitor{fast}
	if got := all.monitorFromWindowBounds(image.Rect(-500, 100, 500, 800), slow); got != fast || got.RefreshRate() != 120 {
		t.Fatal("disconnected slow display still controls the window")
	}
}
