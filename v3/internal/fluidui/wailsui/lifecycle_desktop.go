//go:build (windows && !server) || darwin || (android && cgo)

package wailsui

// Native dialogs may pump messages while Update is still using the shared GPU
// device. Defer all windows' frames and teardown until that update returns.
var desktopRendering *surface
var desktopDeferred []func()

func afterDesktopFrame(f func()) {
	if desktopRendering != nil {
		desktopDeferred = append(desktopDeferred, f)
		return
	}
	f()
}
func endDesktopFrame() {
	desktopRendering = nil
	pending := desktopDeferred
	desktopDeferred = nil
	for _, f := range pending {
		f()
	}
}
