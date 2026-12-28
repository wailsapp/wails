//go:build windows && !server

package application

import (
	"context"
	"io"
	"log/slog"
	"runtime"
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Guards #6368: closing the last window on Windows must run the application
// shutdown hooks (OnShutdown and the tasks registered through it), as Linux
// and macOS do, instead of just posting WM_QUIT.
func TestUnregisterLastWindowRunsShutdown(t *testing.T) {
	tests := []struct {
		name     string
		options  Options
		wantHook bool
	}{
		{
			name:     "default options run shutdown hooks",
			options:  Options{},
			wantHook: true,
		},
		{
			name: "DisableQuitOnLastWindowClosed keeps app alive",
			options: Options{
				Windows: WindowsOptions{DisableQuitOnLastWindowClosed: true},
			},
			wantHook: false,
		},
		{
			name:     "ShouldQuit false keeps app alive",
			options:  Options{ShouldQuit: func() bool { return false }},
			wantHook: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// cleanup() dispatches through InvokeSync. Reporting the current
			// thread as the main thread makes it execute inline; without the
			// lock the goroutine could migrate before that check.
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()

			previous := globalApplication
			t.Cleanup(func() {
				globalApplication = previous
			})

			app := &App{
				ctx:     context.Background(),
				cancel:  func() {},
				options: tt.options,
				Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
			}
			wa := &windowsApp{
				parent:               app,
				windowMap:            make(map[w32.HWND]*windowsWebviewWindow),
				mainThreadID:         w32.GetCurrentThreadId(),
				mainThreadWindowHWND: w32.HWND(1),
			}
			app.impl = wa
			globalApplication = app

			var hookCalls atomic.Int32
			app.OnShutdown(func() {
				hookCalls.Add(1)
			})

			fakeWindow := &windowsWebviewWindow{hwnd: w32.HWND(0xBEEF)}
			wa.windowMap[fakeWindow.hwnd] = fakeWindow

			wa.unregisterWindow(fakeWindow)

			// A second call must not run the hooks again.
			if tt.wantHook {
				wa.unregisterWindow(fakeWindow)
			}

			// destroy() leaves WM_QUIT on this thread's queue; drain it so it
			// cannot leak into another test running on the same thread.
			var msg w32.MSG
			for w32.PeekMessage(&msg, 0, 0, 0, w32.PM_REMOVE) {
			}

			got := hookCalls.Load()
			if tt.wantHook {
				if got != 1 {
					t.Fatalf("shutdown hook ran %d times, want exactly 1", got)
				}
				if !app.performingShutdown {
					t.Error("performingShutdown = false after closing the last window, want true")
				}
			} else {
				if got != 0 {
					t.Errorf("shutdown hook ran %d times, want 0", got)
				}
				if app.performingShutdown {
					t.Error("performingShutdown = true, want false")
				}
			}
		})
	}
}

// Destroying the main thread window quits the application again. That must not
// ask ShouldQuit again: it used to be called more than 30 times (#6645).
func TestQuitAsksShouldQuitOnce(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := globalApplication
	defer func() { globalApplication = previous }()

	asked, hooks := 0, 0
	app := &App{
		ctx:    context.Background(),
		cancel: func() {},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		options: Options{
			ShouldQuit: func() bool {
				asked++
				if asked < 10 {
					globalApplication.Quit() // as if requested while a dialog is open
				}
				return asked > 1
			},
			Windows: WindowsOptions{WndClass: "WailsQuitTest"},
		},
	}
	wa := &windowsApp{
		parent:    app,
		instance:  w32.GetModuleHandle(""),
		windowMap: make(map[w32.HWND]*windowsWebviewWindow),
	}
	app.impl = wa
	globalApplication = app
	wa.init()
	defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wa.windowClass.ClassName)), uintptr(wa.instance))
	wa.initMainLoop()
	app.OnShutdown(func() { hooks++ })

	app.Quit()
	if asked != 1 || hooks != 0 || !w32.IsWindow(wa.mainThreadWindowHWND) {
		t.Fatalf("after a refused quit: asked %d times, %d hooks ran, window exists: %v",
			asked, hooks, w32.IsWindow(wa.mainThreadWindowHWND))
	}

	app.Quit()
	var msg w32.MSG
	quit := false
	for w32.PeekMessage(&msg, 0, 0, 0, w32.PM_REMOVE) {
		quit = quit || msg.Message == w32.WM_QUIT
	}
	if asked != 2 || hooks != 1 {
		t.Errorf("after an accepted quit: asked %d times in total, want 2; %d hooks ran, want 1", asked, hooks)
	}
	if !quit || w32.IsWindow(wa.mainThreadWindowHWND) {
		t.Errorf("WM_QUIT posted: %v, main thread window still exists: %v", quit, w32.IsWindow(wa.mainThreadWindowHWND))
	}
}

// A window that has not finished starting is not in windowMap, but it counts:
// closing another window must not quit the application.
func TestClosingAWindowWhileAnotherStartsKeepsAppRunning(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	previous := globalApplication
	defer func() { globalApplication = previous }()

	asked := 0
	starting := &WebviewWindow{id: 1}
	starting.runRequested.Store(true)
	onlyAdded := &WebviewWindow{id: 2}
	app := &App{
		options: Options{ShouldQuit: func() bool { asked++; return false }},
		windows: map[uint]Window{1: starting, 2: onlyAdded},
	}
	wa := &windowsApp{
		parent:       app,
		windowMap:    make(map[w32.HWND]*windowsWebviewWindow),
		mainThreadID: w32.GetCurrentThreadId(),
	}
	app.impl = wa
	globalApplication = app

	wa.unregisterWindow(&windowsWebviewWindow{hwnd: 1})
	if asked != 0 {
		t.Error("tried to quit while a window was starting")
	}
	starting.markAsDestroyed()
	wa.unregisterWindow(&windowsWebviewWindow{hwnd: 2})
	if asked != 1 {
		t.Errorf("asked to quit %d times after the last window closed, want 1", asked)
	}
}
