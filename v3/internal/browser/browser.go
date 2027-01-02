// Package browser provides functions to open URLs and files in the default browser.
package browser

import (
	"errors"
	"runtime"
)

// OpenURL opens the named URL in the default browser.
func OpenURL(url string) error {
	return open(url)
}

// OpenFile opens the named file in the default browser or file handler.
func OpenFile(path string) error {
	if runtime.GOOS == "js" {
		return errors.New("files cannot be opened in the browser")
	}
	return open(path)
}
