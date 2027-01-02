//go:build linux && cgo && gtk3 && !android && !server && !purego

package application

// getAllScreens returns every monitor without needing an application pointer.
func getAllScreens() ([]*Screen, error) {
	return getScreens(nil)
}
