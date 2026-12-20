//go:build windows

package edge

import "testing"

// A forced reload can arrive while the web view is being rebuilt. The caller
// needs an error then, so that it can use its fallback.
func TestCallDevToolsWithoutAWebView(t *testing.T) {
	for name, e := range map[string]*Chromium{"never made": {}, "closing": {shuttingDown: true}} {
		err := e.CallDevTools("Page.reload", "{}", func(string, error) { t.Errorf("%s: the callback ran", name) })
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
