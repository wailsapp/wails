//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview

package wailsui

// GtkGLArea runs Update inside its snapshot. Mutate sibling native widgets in
// the next idle turn so GTK never snapshots an invalidated allocation.
func deferWebViewPublish(publish func()) func() {
	return idleOnce(newHostHandle(publish))
}

func webViewsPublish(handle uintptr) { hostHandle(handle).(func())() }
