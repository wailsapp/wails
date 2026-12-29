//go:build darwin && !ios && !server

package application

// activateAtLaunch reports whether the application comes forward when it has finished
// launching. A regular application does, unless every window it has made by then asked
// to show behind what is in front: activating would undo ShowInactive, and take the
// keyboard from whatever the person was using. An accessory or prohibited application
// is a background process, which never should.
func (a *App) activateAtLaunch() bool {
	if a.options.Mac.ActivationPolicy != ActivationPolicyRegular {
		return false
	}
	a.windowsLock.RLock()
	defer a.windowsLock.RUnlock()
	if len(a.windows) == 0 {
		return true
	}
	for _, window := range a.windows {
		webview, ok := window.(*WebviewWindow)
		if !ok || !webview.options.ShowInactive {
			return true
		}
	}
	return false
}
