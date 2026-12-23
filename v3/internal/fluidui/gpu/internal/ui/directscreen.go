package ui

// Keep this an optional interface: ordinary games and VM guests retain their
// original offscreen behavior without acquiring a new mandatory method.
func usesDirectScreen(game Game) bool {
	direct, ok := game.(interface{ DirectScreenRendering() bool })
	return ok && direct.DirectScreenRendering()
}
