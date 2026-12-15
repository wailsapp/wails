//go:build darwin || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview) || (android && cgo)

package wailsui

// terminalStays is about a console that goes with the application, which only Windows
// opens for one.
func terminalStays() bool { return true }

// reachParentTerminal is for a GUI program started from a terminal, which only Windows
// leaves without stderr.
func reachParentTerminal() bool { return false }
