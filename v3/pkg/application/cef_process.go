//go:build cef && !server && (darwin || windows || linux)

package application

import (
	"os"
	"strconv"
	"strings"
)

// isCefSubprocess reports whether this process was spawned by CEF as one of
// the helper processes it spreads an application over. They are recognised by
// the "--type=" switch Chromium passes them and handed straight to
// cef_execute_process before Wails does anything else.
func isCefSubprocess() bool {
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "--type=") {
			return true
		}
	}
	return false
}

// cefDevToolsPort returns the port CEF should expose its remote debugging
// endpoint on, or 0 to disable it.
//
// This is off unless WAILS_CEF_DEVTOOLS_PORT is set, in development builds as
// well as production ones. The DevTools protocol allows arbitrary JavaScript
// execution in the application, so it is a listening socket worth opting into
// deliberately rather than getting by default.
func cefDevToolsPort() int {
	v := os.Getenv("WAILS_CEF_DEVTOOLS_PORT")
	if v == "" {
		return 0
	}
	p, err := strconv.Atoi(v)
	if err != nil || p < 0 || p > 65535 {
		return 0
	}
	return p
}
