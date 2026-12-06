//go:build windows && !server

package application

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

var (
	wmInvokeCallback uint32
)

func init() {
	wmInvokeCallback = w32.RegisterWindowMessage(w32.MustStringToUTF16Ptr("WailsV0.InvokeCallback"))
}

// initMainLoop must be called with the same OSThread that is used to call runMainLoop() later.
func (m *windowsApp) initMainLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if m.mainThreadWindowHWND != 0 {
		panic("initMainLoop was already called")
	}

	// We need a hidden window so we can PostMessage to it, if we don't use PostMessage for dispatching to a HWND
	// messages might get lost if a modal inner loop is being run.
	// We had this once in V2: https://github.com/wailsapp/wails/issues/969
	// See: https://devblogs.microsoft.com/oldnewthing/20050426-18/?p=35783
	// See also: https://learn.microsoft.com/en-us/windows/win32/winmsg/using-messages-and-message-queues#creating-a-message-loop
	// > Because the system directs messages to individual windows in an application, a thread must create at least one window before starting its message loop.
	m.mainThreadWindowHWND = w32.CreateWindowEx(
		0,
		w32.MustStringToUTF16Ptr(m.parent.options.Windows.WndClass),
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

	m.mainThreadID, _ = w32.GetWindowThreadProcessId(m.mainThreadWindowHWND)
}

func (m *windowsApp) runMainLoop() int {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if m.invokeRequired() {
		panic("invokeRequired for runMainLoop, the mainloop must be running on the same OSThread as the mainThreadWindow has been created on")
	}

	msg := (*w32.MSG)(unsafe.Pointer(w32.GlobalAlloc(0, uint32(unsafe.Sizeof(w32.MSG{})))))
	defer w32.GlobalFree(w32.HGLOBAL(unsafe.Pointer(msg)))

	for w32.GetMessage(msg, 0, 0, 0) != 0 {
		w32.TranslateMessage(msg)
		w32.DispatchMessage(msg)
	}

	m.finishShutdown()
	return int(msg.WParam)
}

// Posting and stopping share a lock: no sender can retain an HWND across
// destruction. Delivery claims one call so nested loops cannot cancel a
// caller whose callback is already running.
type windowsDispatch struct {
	sync.Mutex
	pending map[uintptr]mainThreadCall
	next    uintptr
	stopped bool
}

func (m *windowsApp) dispatchMainThreadCall(call mainThreadCall) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	q := &m.dispatch
	q.Lock()
	if m.isOnMainThread() && (!q.stopped || m.cleaningUp) && m.mainThreadWindowHWND != 0 {
		q.Unlock()
		call.run() // shutdown hooks and cleanup also dispatch inline
		return
	}
	if !q.stopped && m.mainThreadWindowHWND != 0 && w32.PostMessage(m.mainThreadWindowHWND, wmInvokeCallback, q.next, 0) {
		if q.pending == nil {
			q.pending = make(map[uintptr]mainThreadCall)
		}
		q.pending[q.next] = call
		q.next++
		q.Unlock()
		return
	}
	q.Unlock()
	if call.cancel != nil {
		call.cancel()
	}
}

func (m *windowsApp) stopDispatch() bool {
	q := &m.dispatch
	q.Lock()
	if q.stopped {
		q.Unlock()
		return false
	}
	q.stopped = true
	pending := q.pending
	q.pending = nil
	q.Unlock()
	for _, call := range pending {
		if call.cancel != nil {
			call.cancel()
		}
	}
	return true
}

func (m *windowsApp) invokeRequired() bool {
	mainThreadID := m.mainThreadID
	if mainThreadID == 0 {
		panic("initMainLoop was not called")
	}

	return mainThreadID != w32.GetCurrentThreadId()
}

func (m *windowsApp) invokeCallback(id uintptr) {
	q := &m.dispatch
	q.Lock()
	call, ok := q.pending[id]
	delete(q.pending, id)
	q.Unlock()
	if ok {
		call.run()
	}
}
