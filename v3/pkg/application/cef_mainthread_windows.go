//go:build cef && !server && windows

package application

import (
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Main-thread dispatch in a CEF build works exactly as it does in the system
// webview build: a hidden window is created on the main thread and work is
// delivered to it with PostMessage.
//
// A thread message would be simpler, but messages posted to a thread rather
// than a window are dropped while a modal inner loop is running - an open menu,
// a message box - so every runtime call would be lost for as long as one was on
// screen. Wails hit that in v2 (#969); the macOS shim reaches the same
// conclusion from the other direction, scheduling on the run loop rather than
// the main dispatch queue for the same reason.
var (
	wmCefInvokeCallback uint32

	// cefMainThreadWindowHWND is the hidden window dispatched work is posted
	// to. It is created by initCefMainThreadWindow on the main thread.
	cefMainThreadWindowHWND w32.HWND

	// cefMainThreadID identifies the OS thread the Go runtime pinned the main
	// goroutine to (see init_desktop.go, which calls runtime.LockOSThread from
	// an init function). CEF requires that all browser and window calls are
	// made on that thread.
	cefMainThreadID w32.HANDLE
)

func init() {
	wmCefInvokeCallback = w32.RegisterWindowMessage(
		w32.MustStringToUTF16Ptr("WailsV3.CEF.InvokeCallback"))
}

func captureMainThread() {
	cefMainThreadID = w32.GetCurrentThreadId()
}

func onMainThread() bool {
	return cefMainThreadID == w32.GetCurrentThreadId()
}

// initCefMainThreadWindow creates the hidden window. It must be called on the
// main thread, and before anything can be dispatched to it.
func initCefMainThreadWindow() {
	cefMainThreadWindowHWND = w32.CreateWindowEx(
		0,
		w32.MustStringToUTF16Ptr(cefWindowClassName()),
		w32.MustStringToUTF16Ptr("__wails_hidden_mainthread"),
		w32.WS_DISABLED,
		w32.CW_USEDEFAULT,
		w32.CW_USEDEFAULT,
		0,
		0,
		0,
		0,
		w32.GetModuleHandle(""),
		nil)
	if cefMainThreadWindowHWND == 0 {
		globalApplication.fatal("cef: unable to create the main thread window")
	}
}

// dispatchOnMainThread runs the stored function on the main thread, which is
// the thread the CEF message loop runs on.
func (c *cefApp) dispatchOnMainThread(id uint) {
	if onMainThread() {
		invokeMainThreadFunction(id)
		return
	}
	if cefMainThreadWindowHWND == 0 {
		globalApplication.fatal("cef: dispatch before the main thread window existed")
		return
	}
	// One message carries one id. Posted messages are not coalesced, so there
	// is no need to drain the whole store on each of them.
	w32.PostMessage(cefMainThreadWindowHWND, wmCefInvokeCallback, uintptr(id), 0)
}
