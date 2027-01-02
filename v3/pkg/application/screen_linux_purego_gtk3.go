//go:build linux && purego && gtk3 && !android && !server

package application

// getAllScreens returns every monitor without needing an application pointer.
func getAllScreens() ([]*Screen, error) {
	return getScreens(nil)
}
