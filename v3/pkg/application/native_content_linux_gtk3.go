//go:build linux && (cgo || purego) && gtk3 && !android && !server && !gpuview

package application

import "fmt"

func (w *linuxWebviewWindow) runNativeContent() {
	globalApplication.handleFatalError(fmt.Errorf("native GPU content requires the GTK4 Linux host; remove the gtk3 build tag"))
}
