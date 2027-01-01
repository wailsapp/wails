package opengl

// ConsumeImmediatePresent reports whether the last swap was presented without
// waiting for the display because the window was being resized interactively.
// The game loop paces that frame itself instead of treating the early return
// as evidence that vsync is unavailable.
func (g *Graphics) ConsumeImmediatePresent() bool {
	immediate := g.immediatePresent
	g.immediatePresent = false
	return immediate
}
