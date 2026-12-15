//go:build (darwin && !ios) || (windows && !server) || (linux && !android && !server)

package application

import "testing"

// A build tag that dropped the hook would turn a dark desktop light again, with nothing
// to say so.
func TestDesktopsCanAskBeforeRun(t *testing.T) {
	if darkModeBeforeRun == nil {
		t.Fatal("this platform reads the desktop's appearance with no application running")
	}
}
