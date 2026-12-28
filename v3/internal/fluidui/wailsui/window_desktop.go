//go:build (windows && !server) || darwin || (android && cgo)

package wailsui

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/application"
	"sync"
)

var desktopPolicy struct {
	sync.Once
	policy *gpudevice.Policy
	err    error
}

func NewWindow(app *application.App, options Options) (*Window, error) {
	if app == nil || options.NewSession == nil {
		return nil, fmt.Errorf("wailsui requires an app and session factory")
	}
	if options.FrameLimit < 0 || options.ScreenshotPath != "" && options.FrameLimit == 0 {
		return nil, fmt.Errorf("screenshot capture requires a positive frame limit")
	}
	desktopPolicy.Do(func() { desktopPolicy.policy, desktopPolicy.err = devicePolicy(app) })
	if desktopPolicy.err != nil {
		return nil, desktopPolicy.err
	}
	if err := starting.err(); err != nil {
		return nil, err
	}
	options.NewSession = guarded(options.NewSession)
	result := &Window{done: make(chan struct{}), quit: app.QuitWithError, announce: options.Started}
	var host *surface
	options.Window.NativeContent = heldOpen(settledLast(&application.NativeContentOptions{
		Attach: func(window *application.WebviewWindow) error {
			var err error
			host, err = newSurface(window, result, options)
			if err != nil {
				result.complete(err, options.OnError)
			}
			return err
		},
		Close: func(done func()) {
			application.InvokeAsync(func() {
				afterDesktopFrame(func() {
					if host != nil {
						result.complete(host.stop(), options.OnError)
					} else {
						result.complete(nil, options.OnError)
					}
					go done()
				})
			})
		},
		Event: options.OnEvent,
	}, options.Settle))
	options.Window.NativeContent.Sized = options.Sized
	options.Window.NativeContent.Edit = func(action application.EditAction) bool {
		return host != nil && menuEdit(host.session.Game, action, host.schedule.wake)
	}
	options.Window.NativeContent.BeforeShow = func() {
		if host != nil {
			host.beforeShow()
		}
	}
	if !options.KeepSize {
		options.Window.NativeContent.ContentSize = func(width, height int) (int, int) {
			if host == nil || host.session.ContentSize == nil {
				return 0, 0
			}
			return host.session.ContentSize(width, height)
		}
	}
	result.Native = app.Window.NewWithOptions(options.Window)
	return result, nil
}
