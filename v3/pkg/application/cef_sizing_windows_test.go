//go:build cef && !server && windows

package application

import "testing"

// Wails' window sizes are in device-independent pixels; Windows works in
// physical ones. Getting that wrong is invisible on a machine at 100%, which is
// exactly why it needs a test: on a display at 150% a window asked for at
// 1000x618 comes out two thirds the size it should be, and the page inside it
// with it.

// withScreens installs a synthetic display layout so the conversions have a
// scale factor to work from, whatever the machine running the test is set to.
func withScreens(t *testing.T, scale float32) {
	t.Helper()
	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })

	app := &App{}
	app.Screen = newScreenManager(app)
	globalApplication = app

	width, height := 1920, 1080
	err := app.Screen.LayoutScreens([]*Screen{{
		ID:               "1",
		Name:             "test",
		ScaleFactor:      scale,
		X:                0,
		Y:                0,
		Size:             Size{Width: width, Height: height},
		Bounds:           Rect{Width: width, Height: height},
		PhysicalBounds:   Rect{Width: width, Height: height},
		WorkArea:         Rect{Width: width, Height: height},
		PhysicalWorkArea: Rect{Width: width, Height: height},
		IsPrimary:        true,
	}})
	if err != nil {
		t.Fatalf("the synthetic screen layout was rejected: %s", err)
	}
}

func TestInitialBoundsAreScaledToTheScreen(t *testing.T) {
	tests := []struct {
		name       string
		scale      float32
		wantWidth  int
		wantHeight int
	}{
		{"unscaled", 1, 1000, 618},
		{"scaled to 150%", 1.5, 1500, 927},
		{"scaled to 200%", 2, 2000, 1236},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			withScreens(t, test.scale)

			// A position is given, so the result is a real rectangle rather
			// than the "let Windows decide" default.
			got := cefInitialPhysicalBounds(WebviewWindowOptions{
				X: 100, Y: 100, Width: 1000, Height: 618,
			})
			if got.Width != test.wantWidth || got.Height != test.wantHeight {
				t.Errorf("a 1000x618 window on a %v screen was created at %dx%d, want %dx%d",
					test.scale, got.Width, got.Height, test.wantWidth, test.wantHeight)
			}
		})
	}
}

// A window with no position asked for is left where Windows puts it, which is
// what the system webview backend does. CW_USEDEFAULT is not a coordinate, so
// it must not be scaled.
func TestInitialBoundsKeepTheDefaultPosition(t *testing.T) {
	withScreens(t, 2)

	got := cefInitialPhysicalBounds(WebviewWindowOptions{Width: 1000, Height: 618})
	if got.X != w32CWUseDefault || got.Y != w32CWUseDefault {
		t.Errorf("a window with no position asked for was placed at %d,%d rather than left to Windows",
			got.X, got.Y)
	}
	if got.Width != 2000 || got.Height != 1236 {
		t.Errorf("its size came out %dx%d, want 2000x1236", got.Width, got.Height)
	}
}
