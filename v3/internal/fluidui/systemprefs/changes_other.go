//go:build !linux || android

package systemprefs

// Changes returns nil where the host polls for preferences.
func Changes() <-chan struct{} { return nil }
