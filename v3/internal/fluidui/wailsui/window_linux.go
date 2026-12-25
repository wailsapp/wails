//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import (
	"fmt"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var linuxPolicy struct {
	once       sync.Once
	value      *gpudevice.Policy
	err        error
	restoreEGL func()
}

// NewWindow creates a Wails GtkApplicationWindow whose content is a GtkGLArea.
// GTK owns the event loop, OpenGL context, frame clock and presentation.
func NewWindow(app *application.App, options Options) (*Window, error) {
	if app == nil || options.NewSession == nil {
		return nil, fmt.Errorf("wailsui requires an app and session factory")
	}
	if options.FrameLimit < 0 || options.ScreenshotPath != "" && options.FrameLimit == 0 {
		return nil, fmt.Errorf("screenshot capture requires a positive frame limit")
	}
	if err := hostAvailable(); err != nil {
		return nil, err
	}
	if err := starting.err(); err != nil {
		return nil, err
	}
	linuxPolicy.once.Do(func() {
		linuxPolicy.value, linuxPolicy.err = devicePolicy(app)
		if linuxPolicy.err == nil && linuxPolicy.value.RequiresHardware() {
			linuxPolicy.restoreEGL = selectEGLVendor()
		}
	})
	if linuxPolicy.err != nil {
		return nil, linuxPolicy.err
	}
	options.NewSession = guarded(options.NewSession)
	result := &Window{done: make(chan struct{}), quit: app.QuitWithError, announce: options.Started}
	var host *surface
	options.Window.NativeContent = heldOpen(settledLast(&application.NativeContentOptions{
		Attach: func(window *application.WebviewWindow) error {
			host = newSurface(window, result, options)
			host.policy = linuxPolicy.value
			return nil
		},
		Close: func(done func()) {
			application.InvokeAsync(func() {
				if host == nil {
					result.complete(nil, options.OnError)
					go done()
					return
				}
				host.stop(done)
			})
		},
		Event: options.OnEvent,
	}, options.Settle))
	options.Window.NativeContent.Sized = options.Sized
	options.Window.NativeContent.Edit = func(action application.EditAction) bool {
		return host != nil && menuEdit(host.session.Game, action, host.schedule.wake)
	}
	if !options.KeepSize {
		options.Window.NativeContent.ContentSize = func(width, height int) (int, int) {
			if host == nil {
				return 0, 0
			}
			return host.contentSize(width, height)
		}
	}
	result.Native = app.Window.NewWithOptions(options.Window)
	// Creating/realizing a second GtkGLArea during Game.Update can bind its
	// framebuffer in the shared context. Resume the suspended source frame
	// with its own attachment and invalidate the renderer's cached GL state.
	restoreActiveSurfaceAfterWindowCreation()
	return result, nil
}
