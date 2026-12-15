//go:build linux && !cgo && !purego && !(fluidui && !gtk3) && !android && !server && !gpuview

package application

import "fmt"

func (w *linuxWebviewWindow) runNativeContent() {
	globalApplication.handleFatalError(fmt.Errorf("native GPU content on Linux requires a GTK4 host; build with CGO_ENABLED=1 or with the purego tag"))
}
