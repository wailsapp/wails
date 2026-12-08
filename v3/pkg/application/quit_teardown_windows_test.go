//go:build windows && !server

package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"slices"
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

func TestWindowsQuitTeardownCoalescedWakeup(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd := w32.CreateWindowEx(0, w32.MustStringToUTF16Ptr("STATIC"), nil, 0, 0, 0, 0, 0, 0, 0, 0, nil)
	if hwnd == 0 {
		t.Fatal("CreateWindowEx failed")
	}
	defer w32.DestroyWindow(hwnd)
	m := &windowsApp{mainThreadID: w32.GetCurrentThreadId(), mainThreadWindowHWND: hwnd}
	post := func(calls ...func()) {
		done := make(chan struct{})
		go func() {
			defer close(done)
			for _, run := range calls {
				m.dispatchMainThreadCall(mainThreadCall{run: run})
			}
		}()
		<-done
	}
	wake := func() bool {
		var msg w32.MSG
		return w32.PeekMessage(&msg, hwnd, wmInvokeCallback, wmInvokeCallback, w32.PM_REMOVE)
	}

	var order []int
	post(func() {
		order = append(order, 1)
		post(func() { order = append(order, 4) })
		// Simulate a modal pump before the first callback returns.
		if !wake() {
			t.Fatal("nested loop has no wakeup")
		}
		m.invokeCallback()
		order = append(order, 5)
	}, func() { order = append(order, 2) }, func() { order = append(order, 3) })
	if !wake() || wake() {
		t.Fatal("three submissions should post exactly one initial wakeup")
	}
	m.invokeCallback()
	if !slices.Equal(order, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("callback order = %v", order)
	}
}

func TestWindowsQuitTeardownFailedWakeup(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// A stale handle makes the first PostMessage fail deterministically.
	hwnd := w32.CreateWindowEx(0, w32.MustStringToUTF16Ptr("STATIC"), nil, 0, 0, 0, 0, 0, 0, 0, 0, nil)
	if hwnd == 0 || !w32.DestroyWindow(hwnd) {
		t.Fatal("could not create and destroy a test HWND")
	}
	m := &windowsApp{mainThreadWindowHWND: hwnd}
	cancelled := false
	m.dispatchMainThreadCall(mainThreadCall{
		run:    func() { t.Fatal("undeliverable call ran") },
		cancel: func() { cancelled = true },
	})
	if !cancelled || m.dispatch.posted || len(m.dispatch.pending) != 0 {
		t.Fatal("failed wakeup left a pending call or message")
	}
}

type quitThenFailService struct{ start func() error }

func (s *quitThenFailService) ServiceStartup(context.Context, ServiceOptions) error { return s.start() }

func TestWindowsQuitTeardownStartupError(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var hooks []string
	a := newApplication(Options{
		Logger:       slog.Default(),
		Windows:      WindowsOptions{WndClass: fmt.Sprintf("WailsTeardownTest%d", teardownTestClass.Add(1))},
		PostShutdown: func() { hooks = append(hooks, "post") },
	})
	a.bindings = NewBindings(nil, nil)
	prev := globalApplication
	globalApplication = a
	defer func() { globalApplication = prev }()
	want := errors.New("startup failed after quit")
	var hwnd w32.HWND
	a.OnShutdown(func() { hooks = append(hooks, "shutdown") })
	a.RegisterService(NewService(&quitThenFailService{start: func() error {
		hwnd = a.impl.(*windowsApp).mainThreadWindowHWND
		a.Quit()
		return want
	}}))
	err := a.Run()
	m := a.impl.(*windowsApp)
	defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(m.windowClass.ClassName)), uintptr(m.instance))
	if !errors.Is(err, want) {
		t.Fatalf("Run error = %v, want %v", err, want)
	}
	if !slices.Equal(hooks, []string{"shutdown", "post"}) {
		t.Errorf("shutdown hooks = %v", hooks)
	}
	if hwnd == 0 || w32.IsWindow(hwnd) {
		t.Errorf("dispatch HWND %#x missing or still alive", hwnd)
	}
	var msg w32.MSG
	if w32.PeekMessage(&msg, 0, w32.WM_QUIT, w32.WM_QUIT, w32.PM_REMOVE) {
		t.Error("Run left WM_QUIT on the owner thread")
	}
}
