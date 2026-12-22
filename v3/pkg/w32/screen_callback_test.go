//go:build windows

package w32

import "testing"

// TestGetAllScreensReusesCallback is the regression test for the crash where
// every GetAllScreens call created a new syscall.NewCallback. Go never frees
// those and a process may only create 2000, so an app that re-cached screens
// on every WM_DISPLAYCHANGE eventually died with "too many callback
// functions". Calling it well past that limit must keep working.
//
// EnumDisplayMonitors may fail on a headless runner; only the callback limit
// matters here, and exceeding it is a fatal runtime throw, not an error.
func TestGetAllScreensReusesCallback(t *testing.T) {
	first, firstErr := GetAllScreens()
	for i := 0; i < 2100; i++ {
		screens, err := GetAllScreens()
		if (err == nil) != (firstErr == nil) {
			t.Fatalf("call %d: error changed from %v to %v", i, firstErr, err)
		}
		if len(screens) != len(first) {
			t.Fatalf("call %d: got %d screens, want %d", i, len(screens), len(first))
		}
	}
}
