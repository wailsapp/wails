//go:build windows && !server

package application

import (
	"sync/atomic"

	"github.com/wailsapp/wails/v3/internal/webview2/pkg/edge"
)

// guardStore holds a NavigationGuard behind a pointer so that the WebView2 event
// thread and the goroutine replacing the guard can exchange it atomically. The
// callback never dereferences the payload it found, it only loads the pointer
// and calls through it, so no synchronization beyond the atomic pointer is
// needed.
type guardStore = atomic.Pointer[NavigationGuard]

// SetNavigationGuard installs a guard consulted before every navigation.
//
// The guard runs on the WebView2 event thread, i.e. before any page script gets
// a chance to run, so it keeps working on pages loaded from a different origin,
// where the Wails runtime is not present. Pass nil to remove the guard.
//
// It may be called before the window starts: the guard is held on the window,
// not on the platform layer, and is adopted when the controller is created.
// Calling it during application setup therefore still applies to the window's
// first navigation.
func (w *WebviewWindow) SetNavigationGuard(guard NavigationGuard) {
	if w == nil {
		return
	}
	w.navigationGuard.Store(&guard)
	if w.impl == nil || w.isDestroyed() {
		// Not started yet, or already gone: the window keeps the value and
		// setupChromium adopts it, so an early guard is not lost.
		return
	}
	if impl, ok := w.impl.(*windowsWebviewWindow); ok {
		reinstallNavigationGuard(impl)
	}
}

// RunExternalJS executes js in the window's page, bypassing the runtimeReady
// gate that ExecJS observes.
//
// ExecJS queues scripts until the page posts "wails:runtime:ready", which only
// pages that actually loaded the Wails runtime do. A window that navigates to a
// different origin - a remote web application hosted elsewhere, a third-party
// login page - never posts it, so ExecJS silently never runs anything there. Use
// this method when the target page is not Wails-hosted and the script has to run
// regardless.
//
// The script runs on the UI thread and is fire-and-forget: failures are reported
// through the WebView2 log, not to the caller.
func (w *WebviewWindow) RunExternalJS(js string) {
	if w == nil || w.impl == nil || w.isDestroyed() {
		return
	}
	impl, ok := w.impl.(*windowsWebviewWindow)
	if !ok {
		return
	}
	globalApplication.dispatchOnMainThread(func() {
		// Read the controller on the UI thread: recovery installs a replacement
		// in rebuildWebView, and a controller captured earlier may already be
		// closed by the time this runs.
		if chromium := impl.chromium; chromium != nil {
			chromium.Eval(js)
		}
	})
}

// reinstallNavigationGuard points the window's current controller at the guard
// stored on the window. Safe to call before the controller exists.
func reinstallNavigationGuard(impl *windowsWebviewWindow) {
	if impl == nil {
		return
	}
	chromium := impl.chromium
	globalApplication.dispatchOnMainThread(func() {
		wireNavigationGuard(chromium, &impl.parent.navigationGuard)
	})
}

// wireNavigationGuard connects store to the WebView2 navigation callback.
//
// The callback is installed on the controller, which recovery replaces wholesale,
// so this is called every time a controller is created rather than relying on a
// pointer into the platform layer surviving.
func wireNavigationGuard(chromium *edge.Chromium, store *guardStore) {
	if chromium == nil {
		return
	}
	chromium.NavigationStartingWithArgsCallback = func(_ *edge.ICoreWebView2, args *edge.ICoreWebView2NavigationStartingEventArgs) {
		if args == nil || store == nil {
			return
		}
		guard := store.Load()
		if guard == nil || *guard == nil {
			return
		}
		target, err := args.GetUri()
		if err != nil || target == "" {
			return
		}
		initiated, _ := args.GetIsUserInitiated()
		// Load once: the payload must not be re-read between the check above and
		// the call, or a concurrent SetNavigationGuard could swap in nil.
		if (*guard)(target, initiated) {
			_ = args.PutCancel(true)
		}
	}
}
