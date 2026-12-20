//go:build cef && !server && windows

package application

import (
	"fmt"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// A frameless window on Windows keeps the whole overlapped window style and
// simply lets the client area take the entire window, by returning zero from
// WM_NCCALCSIZE. The title bar goes with the non-client area, and the styles
// DWM keys its animations on - minimise and restore, Aero snap, the resize
// borders - stay where they are. That is what the system webview backend does,
// and there is nothing WebView2 about any of it.
//
// Dragging and resizing are shared outright rather than copied; see
// dragresize_windows.go.

// framelessWithDecorations reports whether this window wants the frame's
// styling - its shadow and rounded corners - without its title bar.
func (w *cefWebviewWindow) framelessWithDecorations() bool {
	options := w.parent.options
	return options.Frameless && !options.Windows.DisableFramelessWindowDecorations
}

// applyFramelessFrame tells Windows the frame has changed, which is what
// provokes the WM_NCCALCSIZE that actually removes it. A window created
// frameless needs this too: WM_CREATE arrives inside CreateWindowEx, before the
// window is registered and so before its messages reach this backend at all.
func (w *cefWebviewWindow) applyFramelessFrame() {
	if w.hwnd == 0 {
		return
	}
	rect := w32.GetWindowRect(w.hwnd)
	if rect == nil {
		return
	}
	w32.SetWindowPos(w.hwnd, 0,
		int(rect.Left), int(rect.Top),
		int(rect.Right-rect.Left), int(rect.Bottom-rect.Top),
		w32.SWP_FRAMECHANGED|w32.SWP_NOZORDER|w32.SWP_NOACTIVATE)
	w.resizeBrowserToClient()
}

// setFrameless turns the frame off or on after the window exists.
//
// The style is rebuilt rather than swapped for a bare WS_POPUP, and the state
// and button bits are preserved through it: the system webview backend learned
// both the hard way. A blanket WS_OVERLAPPEDWINDOW would clear WS_MAXIMIZE and
// WS_MINIMIZE and re-enable buttons the application had disabled, and WS_POPUP
// loses the styles DWM animations are keyed on. What actually removes the frame
// is the WM_NCCALCSIZE handler, which reads options.Frameless - already updated
// by the caller - so the two states differ only in what that returns.
func (w *cefWebviewWindow) setFrameless(frameless bool) {
	if w.hwnd == 0 {
		return
	}
	if w.isFullscreen() {
		// A fullscreen window is WS_POPUP already, and leaving fullscreen puts
		// the style back; changing it here would be undone anyway.
		return
	}
	const preserve = w32.WS_VISIBLE | w32.WS_DISABLED | w32.WS_MAXIMIZE | w32.WS_MINIMIZE |
		w32.WS_MINIMIZEBOX | w32.WS_MAXIMIZEBOX | w32.WS_SYSMENU | w32.WS_THICKFRAME
	current := uint(w32.GetWindowLongPtr(w.hwnd, w32.GWL_STYLE))
	style := (uint(w32.WS_OVERLAPPEDWINDOW) &^ preserve) | (current & preserve)
	w32.SetWindowLongPtr(w.hwnd, w32.GWL_STYLE, uintptr(style))

	if frameless {
		// A frameless window has nowhere to put a menu bar.
		if w.menu != nil && w32.GetMenu(w.hwnd) != 0 {
			w32.SetMenu(w.hwnd, 0)
		}
	} else {
		// The frameless WM_NCCALCSIZE handler is not reached any more, so the
		// pixel it padded the window by has to be given back here - otherwise
		// the browser stays a pixel short of the client area for the rest of
		// the run.
		w.framelessBottomPadding = 0
		if w.menu != nil && w32.GetMenu(w.hwnd) == 0 {
			w32.SetMenu(w.hwnd, w.menu.menu)
		}
	}

	if w.framelessWithDecorations() {
		if err := w32.ExtendFrameIntoClientArea(w.hwnd, true); err != nil {
			w.parent.Error("cef: could not extend the frame into the client area: %s", err)
		}
	}
	w.applyFramelessFrame()
}

// framelessWndProc handles the messages a frameless window needs, and reports
// whether it answered. Only reached while the window is frameless.
func (w *cefWebviewWindow) framelessWndProc(msg uint32, wParam, lParam uintptr) (uintptr, bool) {
	switch msg {
	case w32.WM_ACTIVATE:
		// Extending the DWM client area is what keeps the frame's shadow and
		// rounded corners on a window whose title bar has gone. It survives
		// WM_NCCALCSIZE returning zero, which is why the two work together.
		if w.framelessWithDecorations() {
			if err := w32.ExtendFrameIntoClientArea(w.hwnd, true); err != nil {
				w.parent.Error("cef: could not extend the frame into the client area: %s", err)
			}
		}

	case w32.WM_NCCALCSIZE:
		// Letting the client area take the whole window is what hides the title
		// bar. It also takes the resize borders with it, which is why the page
		// resizes the window through startResize instead; WS_THICKFRAME stays
		// on the window so that Windows will still run the resize loop.
		// See https://learn.microsoft.com/windows/win32/winmsg/wm-nccalcsize#remarks
		if wParam == 0 || lParam == 0 {
			break
		}
		rgrc := (*w32.RECT)(unsafe.Pointer(lParam))
		switch {
		case w.isFullscreen():
			// Nothing to adjust, and the native size may not report the
			// fullscreen bounds yet - which is why isFullscreen answers from a
			// flag set before the window is moved.
			w.framelessBottomPadding = 0
		case w.isMaximised():
			// A maximised frameless window would otherwise extend past the
			// visible part of the monitor, taskbar included. The screen is
			// taken from the rectangle rather than from the window, because
			// while maximising across displays the window still reports the one
			// it is leaving.
			screen := ScreenNearestPhysicalRect(Rect{
				X:      int(rgrc.Left),
				Y:      int(rgrc.Top),
				Width:  int(rgrc.Right - rgrc.Left),
				Height: int(rgrc.Bottom - rgrc.Top),
			})
			if screen == nil {
				break
			}
			area := screen.PhysicalWorkArea
			if max := screen.scale(w.parent.options.MaxWidth, false); max > 0 && area.Width > max {
				area.Width = max
			}
			if max := screen.scale(w.parent.options.MaxHeight, false); max > 0 && area.Height > max {
				area.Height = max
			}
			*rgrc = w32.RECT{
				Left:   int32(area.X),
				Top:    int32(area.Y),
				Right:  int32(area.X + area.Width),
				Bottom: int32(area.Y + area.Height),
			}
			w.framelessBottomPadding = 0
		default:
			// Working around the resize flicker a frameless window with
			// decorations shows: https://stackoverflow.com/a/6558508. The
			// answer there shrinks the window by a pixel, which would cost a
			// pixel of page; growing it instead and padding the browser back
			// down by the same pixel costs nothing visible.
			rgrc.Bottom++
			w.framelessBottomPadding = 1
		}
		return 0, true
	}
	return 0, false
}

// --- dragging and resizing ------------------------------------------------

func (w *cefWebviewWindow) startDrag() error {
	return windowsStartDrag(w.hwnd)
}

func (w *cefWebviewWindow) startResize(border string) error {
	return windowsStartResize(w.hwnd, border)
}

// --- resizability ---------------------------------------------------------

// setResizable turns the resize border on or off, and tells the page.
//
// Both halves matter. The JavaScript runtime will not arm edge resizing until
// the host has told it the window is resizable - it starts out assuming it is
// not - so a frameless window whose page was never told simply cannot be
// resized from its edges, however the window is styled. The system webview
// backend does the two together in one call for the same reason, and this is
// why a CEF build could not resize a frameless window while setResizable was a
// stub: the style was right and the page had never heard.
func (w *cefWebviewWindow) setResizable(resizable bool) {
	if w.hwnd == 0 {
		return
	}
	w.setStyle(resizable, w32.WS_THICKFRAME)
	w.execJS(fmt.Sprintf("window._wails.setResizable(%v);", resizable))
}

// setStyle adds or removes one window style bit, leaving the rest alone, and
// tells Windows the frame changed so the new style takes effect.
func (w *cefWebviewWindow) setStyle(on bool, style int) {
	current := int(w32.GetWindowLongPtr(w.hwnd, w32.GWL_STYLE))
	if current == 0 {
		return
	}
	updated := current &^ style
	if on {
		updated = current | style
	}
	if updated == current {
		return
	}
	w32.SetWindowLongPtr(w.hwnd, w32.GWL_STYLE, uintptr(updated))
	w32.SetWindowPos(w.hwnd, 0, 0, 0, 0, 0,
		w32.SWP_NOMOVE|w32.SWP_NOSIZE|w32.SWP_NOZORDER|w32.SWP_NOACTIVATE|w32.SWP_FRAMECHANGED)
}
