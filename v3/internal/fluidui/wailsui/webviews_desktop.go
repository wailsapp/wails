//go:build (windows && !server) || darwin || (android && cgo)

package wailsui

// Desktop frames are outside the native view snapshot. Their frame guard also
// prevents nested WebView2 startup loops from destroying an active GPU session.
func deferWebViewPublish(publish func()) func() { publish(); return nil }
