//go:build windows && !server

package application

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// Dragging and resizing a frameless window from the page. Both backends do it
// the same way and always have, so it lives here rather than twice: the window
// is handed to Windows' own modal move-or-size loop, which takes over from the
// current mouse position.
//
// Nothing has to be remembered from the mouse-down that started it, which is
// what makes this so much smaller than the macOS equivalent - AppKit's
// performWindowDragWithEvent: demands the originating event, and by the time
// the page has decided the pointer was over a draggable region that event is
// gone. WM_NCLBUTTONDOWN asks for no event at all.

// edgeMap turns the border name the JavaScript runtime sends into the hit-test
// code that starts a resize from that edge.
var edgeMap = map[string]uintptr{
	"n-resize":  w32.HTTOP,
	"ne-resize": w32.HTTOPRIGHT,
	"e-resize":  w32.HTRIGHT,
	"se-resize": w32.HTBOTTOMRIGHT,
	"s-resize":  w32.HTBOTTOM,
	"sw-resize": w32.HTBOTTOMLEFT,
	"w-resize":  w32.HTLEFT,
	"nw-resize": w32.HTTOPLEFT,
}

// windowsStartDrag begins dragging a window by its (absent) title bar.
func windowsStartDrag(hwnd w32.HWND) error {
	if !w32.ReleaseCapture() {
		return errors.New("unable to release mouse capture")
	}
	// Posted rather than sent: WM_NCLBUTTONDOWN runs a modal loop until the
	// drag ends, and the caller is a runtime message that must not block for
	// as long as the user holds the button down.
	w32.PostMessage(hwnd, w32.WM_NCLBUTTONDOWN, w32.HTCAPTION, 0)
	return nil
}

// windowsStartResize begins resizing a window from one of its edges.
func windowsStartResize(hwnd w32.HWND, border string) error {
	if !w32.ReleaseCapture() {
		return errors.New("unable to release mouse capture")
	}
	w32.PostMessage(hwnd, w32.WM_NCLBUTTONDOWN, edgeMap[border], 0)
	return nil
}
