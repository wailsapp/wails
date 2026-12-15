//go:build (!darwin && !linux && !windows) || server || ((ios || android) && !cgo) || (linux && !android && !cgo && !purego && !(fluidui && !gtk3)) || (linux && !android && (gtk3 || gpuview)) || (windows && gpuview)

package window

import "github.com/wailsapp/wails/v3/pkg/application"

// newWindow returns ErrUnsupportedPlatform on hosts without the native adapter.
func newWindow(app *application.App, options WindowOptions) (*Window, error) {
	return nil, ErrUnsupportedPlatform
}
