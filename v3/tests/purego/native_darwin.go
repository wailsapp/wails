//go:build darwin

package main

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func checkScreenRelativePosition(app *application.App, window *application.WebviewWindow) error {
	screen, err := window.GetScreen()
	if err != nil {
		return err
	}
	if screen == nil {
		return fmt.Errorf("window has no screen")
	}
	// Nonzero DIP offsets catch accidental backing-scale conversion on Retina.
	positioned := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Screen-relative position", HTML: "<p>Window geometry</p>", Width: 200, Height: 100, Hidden: true,
		Screen: screen, InitialPosition: application.WindowXY, X: 64, Y: 32,
	})
	defer positioned.Close()
	positioned.Show()
	if !eventually(positioned.IsVisible) {
		return fmt.Errorf("position probe window did not appear")
	}
	x, y := positioned.Position()
	if x != screen.WorkArea.X+64 || y != screen.WorkArea.Y+32 {
		return fmt.Errorf("screen-relative offset = (%d, %d), want (64, 32)", x-screen.WorkArea.X, y-screen.WorkArea.Y)
	}
	return nil
}

// checkPlatform reads back native state the Go API does not expose. It uses
// purego/objc, so it works with either backend.
func checkPlatform(app *application.App, window *application.WebviewWindow) error {
	if err := checkScreenRelativePosition(app, window); err != nil {
		return err
	}
	hasShadow := func(w *application.WebviewWindow) func() bool {
		return func() bool {
			var shadow bool
			application.InvokeSync(func() {
				shadow = objc.Send[bool](objc.ID(w.NativeWindow()), objc.RegisterName("hasShadow"))
			})
			return shadow
		}
	}
	if !eventually(hasShadow(window)) {
		return fmt.Errorf("shown window has no shadow")
	}
	plain := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "No shadow", Width: 200, Height: 120, Hidden: true,
		Mac: application.MacWindow{DisableShadow: true},
	})
	defer plain.Close()
	plain.Show()
	if !eventually(plain.IsVisible) {
		return fmt.Errorf("DisableShadow window is not visible")
	}
	if eventually(hasShadow(plain)) {
		return fmt.Errorf("DisableShadow window has a shadow after Show")
	}
	return nil
}
