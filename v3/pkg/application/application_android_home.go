//go:build android && cgo && !server

package application

import "os"

// androidHome gives Go's own idea of the user's folders somewhere to be. Android
// sets no HOME for an application's process, so os.UserConfigDir, UserCacheDir
// and UserHomeDir fail, and with them anything that keeps a file there. The
// application's private files folder is that home: only it can read it, and it
// goes when the application is removed. A HOME or XDG_CONFIG_HOME already set is
// kept.
func androidHome() {
	if os.Getenv("HOME") != "" || os.Getenv("XDG_CONFIG_HOME") != "" {
		return
	}
	if dir, ok := androidBridgeString("getStoragePath"); ok && dir != "" {
		os.Setenv("HOME", dir)
	}
}
