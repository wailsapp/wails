//go:build darwin && !ios && !server

package application

import (
	"time"
	"unsafe"
)

type macosRect struct {
	x, y, width, height float64
}

type macosWebviewWindow struct {
	nsWindow unsafe.Pointer // NSWindow*
	parent   *WebviewWindow

	// directMaximiseRestoreFrame preserves the pre-maximise AppKit window frame
	// when a non-resizable (DisableResize: true) window is sized directly to
	// the screen visibleFrame, where AppKit's zoom: is a no-op and does not
	// record a restore frame.
	directMaximiseRestoreFrame    macosRect
	hasDirectMaximiseRestoreFrame bool

	// macosWindowNative is the backend's own state: empty for cgo, which keeps
	// it on the Objective-C side; the purego backend holds it here.
	macosWindowNative
}

func (w *macosWebviewWindow) saveDirectMaximiseRestoreFrame(frame macosRect) {
	if w.hasDirectMaximiseRestoreFrame {
		return
	}
	w.directMaximiseRestoreFrame = frame
	w.hasDirectMaximiseRestoreFrame = true
}

func (w *macosWebviewWindow) takeDirectMaximiseRestoreFrame() (macosRect, bool) {
	if !w.hasDirectMaximiseRestoreFrame {
		return macosRect{}, false
	}
	frame := w.directMaximiseRestoreFrame
	w.hasDirectMaximiseRestoreFrame = false
	return frame, true
}

func (w *macosWebviewWindow) clearDirectMaximiseRestoreFrame() {
	w.hasDirectMaximiseRestoreFrame = false
}

// applyWindowButtonStates applies the title-bar button states, hiding all three
// buttons on a native-frame frameless window.
func (w *macosWebviewWindow) applyWindowButtonStates() {
	states := effectiveMacWindowButtonStates(w.parent.options)
	w.setMinimiseButtonState(states.minimise)
	w.setCloseButtonState(states.close)
	w.setMaximiseButtonState(states.zoom)
}

func (w *macosWebviewWindow) handleKeyEvent(acceleratorString string) {
	// Parse acceleratorString
	accelerator, err := parseAccelerator(acceleratorString)
	if err != nil {
		globalApplication.error("unable to parse accelerator: %w", err)
		return
	}
	w.parent.processKeyBinding(accelerator.String())
}

// backdropMaterial is the material to give a translucent backdrop's effect view
// for m, set in the option named field. A value that is not a material is
// reported and leaves AppKit's default.
func (w *macosWebviewWindow) backdropMaterial(m NSVisualEffectMaterial, field string) int {
	material, known := effectViewMaterial(m)
	if !known {
		globalApplication.warning("window %d: %s %d is not a macOS backdrop material; using the default", w.parent.id, field, int(m))
	}
	return material
}

func (w *macosWebviewWindow) hideMenuBar() {}

func (w *macosWebviewWindow) isNormal() bool {
	return !w.isMinimised() && !w.isMaximised() && !w.isFullscreen()
}

// notchAnimation reports whether the window animates, and the show duration in
// seconds.
func (w *macosWebviewWindow) notchAnimation() (bool, float64) {
	if w.parent.notchWindow == nil {
		return false, 0
	}
	return w.parent.notchWindow.animated,
		float64(w.parent.notchWindow.animationSpeed) / float64(time.Second)
}

func (w *macosWebviewWindow) setMenu(_ *Menu) {}

func (w *macosWebviewWindow) showMenuBar() {}

func (w *macosWebviewWindow) snapAssist() {}

func (w *macosWebviewWindow) toggleMenuBar() {}

// checkUnconditionalClose reports whether the window may close without asking.
func checkUnconditionalClose(windowId uint) bool {
	window, _ := globalApplication.Window.GetByID(windowId)
	if window == nil {
		globalApplication.debug("windowShouldUnconditionallyClose: window not found", "windowId", windowId)
		return false
	}
	unconditionallyClose := window.shouldUnconditionallyClose()
	globalApplication.debug("windowShouldUnconditionallyClose check", "windowId", windowId, "unconditionallyClose", unconditionallyClose)
	return unconditionallyClose
}

func (w *macosWebviewWindow) setZoom(zoom float64) {
	zoom, ok := zoomFactor(zoom, w.parent.options.Frameless)
	if !ok {
		return
	}
	w.setNativeZoom(zoom)
}
