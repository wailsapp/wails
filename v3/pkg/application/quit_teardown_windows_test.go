//go:build windows && !server

package application

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

var teardownTestClass atomic.Uint32

func TestWindowsQuitTeardown(t *testing.T) {
	for _, path := range []string{"queued-quit", "last-window"} {
		t.Run(path, func(t *testing.T) {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()

			a := &App{cancel: func() {}}
			a.options.Windows.WndClass = fmt.Sprintf("WailsTeardownTest%d", teardownTestClass.Add(1))
			m := &windowsApp{parent: a, instance: w32.GetModuleHandle(""),
				windowMap: make(map[w32.HWND]*windowsWebviewWindow), systrayMap: make(map[w32.HWND]*windowsSystemTray)}
			prev := globalApplication
			globalApplication, a.impl = a, m
			defer func() { globalApplication = prev }()
			m.init()
			defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(m.windowClass.ClassName)), uintptr(m.instance))
			m.initMainLoop()
			newHWND := func() w32.HWND {
				h := w32.CreateWindowEx(0, m.windowClass.ClassName, nil, 0, 0, 0, 0, 0, 0, 0, m.instance, nil)
				if h == 0 {
					t.Fatal("CreateWindowEx failed")
				}
				return h
			}
			dispatchHWND, windowHWND, trayHWND := m.mainThreadWindowHWND, newHWND(), newHWND()
			win := &windowsWebviewWindow{parent: &WebviewWindow{}, hwnd: windowHWND}
			m.registerWindow(win)
			m.registerSystemTray(&windowsSystemTray{hwnd: trayHWND})
			hooks := 0
			a.shutdownTasks = []func(){func() { InvokeSync(func() { hooks++ }); a.Quit() }}

			var unexpected atomic.Bool
			posted := make(chan struct{})
			go func() {
				if path == "queued-quit" {
					InvokeAsync(a.Quit)
				} else {
					InvokeAsync(win.destroy)
				}
				InvokeAsync(func() { unexpected.Store(true) })
				close(posted)
			}()
			<-posted
			call := func() error { return InvokeSyncWithError(func() error { unexpected.Store(true); return nil }) }
			done := make(chan error, 1)
			go func() { done <- call() }()
			deadline := time.Now().Add(dispatchWait)
			for {
				m.dispatch.Lock()
				n := len(m.dispatch.pending)
				m.dispatch.Unlock()
				if n == 3 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("sync caller did not reach the queue")
				}
				time.Sleep(time.Millisecond)
			}

			m.runMainLoop()
			select {
			case err := <-done:
				if err != errDispatchStopped {
					t.Fatalf("pending call: %v", err)
				}
			case <-time.After(dispatchWait):
				t.Fatal("pending InvokeSync hung")
			}
			if err := call(); err != errDispatchStopped {
				t.Fatalf("late inline call: %v", err)
			}
			go func() { done <- call() }()
			select {
			case err := <-done:
				if err != errDispatchStopped {
					t.Fatalf("late background call: %v", err)
				}
			case <-time.After(dispatchWait):
				t.Fatal("late InvokeSync hung")
			}
			if unexpected.Load() || hooks != 1 {
				t.Fatalf("unexpected work: %v, shutdown hooks: %d", unexpected.Load(), hooks)
			}
			for _, hwnd := range []w32.HWND{windowHWND, trayHWND, dispatchHWND} {
				if w32.IsWindow(hwnd) {
					t.Errorf("HWND %#x survived the message loop", hwnd)
				}
			}
		})
	}
}
