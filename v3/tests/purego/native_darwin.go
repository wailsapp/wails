//go:build darwin

package main

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// checkPlatform reads back native state the Go API does not expose. It uses
// purego/objc, so it works with either backend.
func checkPlatform(app *application.App, window *application.WebviewWindow) error {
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
	return checkWindowLevels(app)
}

// checkWindowLevels checks that windows shown by a system tray keep their level
// while the page loads and the window becomes key (#6749).
func checkWindowLevels(app *application.App) error {
	tray := app.SystemTray.New()
	defer tray.Destroy()
	for _, test := range []struct {
		name   string
		hidden bool
		level  application.MacWindowLevel
		want   int
	}{
		{name: "no level", hidden: true, want: 101},                               // NSPopUpMenuWindowLevel
		{name: "status level", level: application.MacWindowLevelStatus, want: 25}, // NSStatusWindowLevel
		{name: "status level, created hidden", hidden: true, level: application.MacWindowLevelStatus, want: 25},
	} {
		window := app.Window.NewWithOptions(application.WebviewWindowOptions{
			Title: test.name, Width: 200, Height: 120, Hidden: test.hidden, HTML: "<p>" + test.name,
			Mac: application.MacWindow{WindowLevel: test.level},
		})
		var got int
		tray.AttachWindow(window)
		tray.ShowWindow()
		changed := eventually(func() bool {
			application.InvokeSync(func() {
				got = objc.Send[int](objc.ID(window.NativeWindow()), objc.RegisterName("level"))
			})
			return got != test.want
		})
		window.Close()
		if changed {
			return fmt.Errorf("tray window, %s: level %d, want %d", test.name, got, test.want)
		}
	}
	return nil
}
