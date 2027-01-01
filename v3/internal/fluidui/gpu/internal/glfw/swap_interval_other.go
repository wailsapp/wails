//go:build darwin || windows

package glfw

// Other native graphics paths retain upstream interval behavior.
func invalidateSwapInterval(*Window) {}

func TraceLayoutSize(float64, float64, int, int) {}
