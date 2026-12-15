//go:build gpuview || server || (!windows && !(darwin && !ios) && !(linux && (cgo || purego || fluidui) && !android && !gtk3))

package window

func WorkspaceWindowsSupported() bool { return false }
