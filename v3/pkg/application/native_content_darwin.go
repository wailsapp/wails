//go:build darwin && !ios && !server

package application

import (
	"fmt"
	"github.com/ebitengine/purego/objc"
	"math"
	"time"
	"unsafe"
)

type nativeContentPoint struct{ X, Y float64 }
type nativeContentSize struct{ W, H float64 }
type nativeContentRect struct {
	Origin nativeContentPoint
	Size   nativeContentSize
}

// makeNativeContentWindow reuses Wails' registered NSWindow and delegate. No
// WKWebView or WebKit configuration is constructed along this path.
func makeNativeContentWindow(id uint, options WebviewWindowOptions) unsafe.Pointer {
	send := objc.RegisterName
	frame := nativeContentRect{Size: nativeContentSize{float64(options.Width), float64(options.Height)}}
	mask := uintptr(15)
	if options.Frameless {
		mask = 12
	}
	class := "WebviewWindow"
	panel := options.Mac.WindowClass == MacWindowClassPanel
	if panel {
		class = "WebviewPanel"
		if options.Mac.PanelPreferences.NonActivating {
			mask |= 1 << 7
		}
		if options.Mac.PanelPreferences.UtilityWindow {
			mask |= 1 << 4
		}
	}
	window := objc.Send[objc.ID](objc.ID(objc.GetClass(class)), send("alloc"))
	window = objc.Send[objc.ID](window, send("initWithContentRect:styleMask:backing:defer:"), frame, mask, uintptr(2), false)
	if panel {
		objc.Send[struct{}](window, send("setFloatingPanel:"), options.Mac.PanelPreferences.FloatingPanel)
		objc.Send[struct{}](window, send("setBecomesKeyOnlyIfNeeded:"), options.Mac.PanelPreferences.BecomesKeyOnlyIfNeeded)
	}
	delegate := objc.Send[objc.ID](objc.ID(objc.GetClass("WebviewWindowDelegate")), send("new"))
	objc.Send[struct{}](delegate, send("setWindowId:"), uint32(id))
	objc.Send[struct{}](window, send("setDelegate:"), delegate)
	objc.Send[struct{}](delegate, send("release"))
	view := objc.Send[objc.ID](objc.ID(objc.GetClass("NSView")), send("alloc"))
	view = objc.Send[objc.ID](view, send("initWithFrame:"), frame)
	objc.Send[struct{}](view, send("setAutoresizingMask:"), uintptr(18))
	objc.Send[struct{}](window, send("setContentView:"), view)
	objc.Send[struct{}](view, send("release"))
	objc.Send[struct{}](window, send("setAcceptsMouseMovedEvents:"), true)
	objc.Send[struct{}](window, send("setMovableByWindowBackground:"), false)
	return unsafe.Pointer(uintptr(window))
}

// contentChrome is the frame AppKit puts around a content rectangle.
func (w *macosWebviewWindow) contentChrome() (int, int) {
	window := objc.ID(uintptr(w.parent.NativeWindow()))
	frame := objc.Send[nativeContentRect](window, objc.RegisterName("frameRectForContentRect:"), nativeContentRect{})
	return int(math.Ceil(frame.Size.W)), int(math.Ceil(frame.Size.H))
}

// setContentSize does what setSize does not: it sets the content, and does not animate.
func (w *macosWebviewWindow) setContentSize(width, height int) {
	window := objc.ID(uintptr(w.parent.NativeWindow()))
	objc.Send[struct{}](window, objc.RegisterName("setContentSize:"), nativeContentSize{float64(width), float64(height)})
}

// activationWait is how long a first window waits for the application to become active.
const activationWait = 500 * time.Millisecond

// showWhenActive orders a window in once the application is frontmost. A window of
// native content is ready long before a web page has loaded, so it can arrive while the
// application is still starting. It would then appear inactive, and change as it takes
// the keyboard: a different shadow and title bar, a moment after it opened.
func (w *macosWebviewWindow) showWhenActive() {
	show := func() {
		// It may have gone, or been hidden, in the meantime.
		if !w.parent.isDestroyed() && !w.parent.options.Hidden {
			w.parent.Show()
		}
	}
	if w.parent.options.ShowInactive || globalApplication.options.Mac.ActivationPolicy != ActivationPolicyRegular || applicationActive() {
		show()
		return
	}
	go func() {
		for start := time.Now(); time.Since(start) < activationWait; time.Sleep(5 * time.Millisecond) {
			if InvokeSyncWithResult(applicationActive) {
				break
			}
		}
		show()
	}()
}

func applicationActive() bool {
	return objc.Send[bool](objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication")), objc.RegisterName("isActive"))
}

// attachNativeContent reports whether the native path handled window startup.
func (w *macosWebviewWindow) attachNativeContent() bool {
	options := w.parent.options
	native := options.NativeContent
	if native == nil {
		return false
	}
	if native.Attach == nil {
		globalApplication.handleFatalError(fmt.Errorf("native content requires Attach"))
		return true
	}
	w.parent.fitWorkArea()
	if err := native.Attach(w.parent); err != nil {
		globalApplication.handleError(err)
		w.parent.Close()
		return true
	}
	w.parent.sizeToContent()
	w.setHasShadow(!options.Mac.DisableShadow)
	if native.BeforeShow != nil {
		native.BeforeShow()
	}
	if !options.Hidden {
		w.showWhenActive()
	}
	return true
}
