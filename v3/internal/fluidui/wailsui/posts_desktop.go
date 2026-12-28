//go:build (windows && !server) || (darwin && !ios)

package wailsui

// A callback can open a modal dialog or close a window. Keep nested
// message loops and teardown out of it just as we do for an update.
func (s *surface) flushPosted() bool {
	game, ok := s.session.Game.(interface{ FlushPosted() bool })
	if !ok || s.closed || desktopRendering != nil || s.frames == 0 {
		return false
	}
	desktopRendering = s
	defer endDesktopFrame()
	s.renderer.Activate()
	return game.FlushPosted()
}
