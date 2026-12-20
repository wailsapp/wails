//go:build cef && !server

package application

import "testing"

// Closing the last window ends the application, unless the options say
// otherwise. Found by closing the window of the same application on both
// backends: the default build's process went away and the CEF build's did not,
// leaving its subprocesses behind.
func TestQuitsWhenTheLastWindowCloses(t *testing.T) {
	// The options that change the default of each platform.
	changed := Options{}
	changed.Windows.DisableQuitOnLastWindowClosed = true
	changed.Linux.DisableQuitOnLastWindowClosed = true
	changed.Mac.ApplicationShouldTerminateAfterLastWindowClosed = true

	for goos, want := range map[string]bool{"windows": true, "linux": true, "darwin": false} {
		if got := cefShouldQuitOnClose(Options{}, 0, goos); got != want {
			t.Errorf("%s: the application quits with its last window: %v, want %v", goos, got, want)
		}
		if got := cefShouldQuitOnClose(changed, 0, goos); got == want {
			t.Errorf("%s: the option that changes this does nothing", goos)
		}
		for _, options := range []Options{{}, changed} {
			if cefShouldQuitOnClose(options, 1, goos) {
				t.Errorf("%s: the application quits while a window is open", goos)
			}
		}
	}
}
