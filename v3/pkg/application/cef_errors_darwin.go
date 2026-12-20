//go:build cef && !server && darwin

package application

import (
	"fmt"
)

// cefBundleError is returned when the CEF framework is missing from the
// application bundle.
type cefBundleError struct {
	path string
}

func (e *cefBundleError) Error() string {
	return fmt.Sprintf(
		"cef: Chromium Embedded Framework not found at %q.\n"+
			"CEF builds must be packaged as an application bundle containing the\n"+
			"framework and its helper apps. Run `wails3 package` for a CEF build.",
		e.path)
}
