//go:build (!darwin || ios) && !windows && !(linux && !android && !server && ((cgo && !purego && !(fluidui && !gtk3)) || ((purego || fluidui) && !gtk3)))

package systemprefs

func setWindowDark(uintptr, bool) {}
