//go:build darwin && !ios && !server && !purego

package application

import (
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// The cgo backend's native-content window. Its window and delegate classes are
// defined in the cgo backend's Objective-C; the purego backend makes its own
// native-content window in webview_window_darwin_purego.go.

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
