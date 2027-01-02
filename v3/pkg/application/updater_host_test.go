//go:build !wails_no_updater && !ios && !android

package application

import "testing"

// The updater brings its window to the front, and hears if the user has closed it, also
// when that happens while the call waits.
func TestHeadlessUpdaterWindowComesToTheFront(t *testing.T) {
	h := newWinHarness(t)
	w := h.window(WebviewWindowOptions{Name: "w"})
	w.Minimise()
	h.rec.Take()
	handle := w.AsUpdaterWindow().(*updaterWindowHandle)
	if !handle.BringToFront() {
		t.Error("an open window counts as closed")
	}
	assertCalls(t, h.rec.Take(), "window:w.unminimise()", "window:w.show()", "window:w.focus()")

	h.app.impl = &closingApp{h.plat, w}
	if handle.BringToFront() {
		t.Error("a closed window counts as open")
	}
	h.app.impl = h.plat
	assertCalls(t, h.rec.Take())
}
