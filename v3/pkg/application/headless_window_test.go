//go:build !ios && !android

package application

import "testing"

func TestHeadlessWindowOperations(t *testing.T) {
	h := newHarness(t)
	w := h.window(WebviewWindowOptions{Name: "main", Title: "Start"})

	w.SetTitle("Changed").SetSize(640, 480).SetAlwaysOnTop(true)
	w.SetMinSize(100, 100).SetMaxSize(1000, 900)
	w.Fullscreen()
	w.UnFullscreen()
	w.Hide()
	w.Show()

	h.snapshot("harness/window_operations", map[string]any{
		"calls": h.rec.Calls(),
		"state": h.mock(w).Snapshot(),
	})
}
