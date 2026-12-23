//go:build !windows && !darwin && !js

package clipboard

func platformClipboard() *Clipboard { return nil }
