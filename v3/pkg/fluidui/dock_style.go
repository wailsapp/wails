package fluidui

// DockChrome styles workspace framing without replacing docking, focus or
// retained content. A skin supplies one; the built-in look is the same widget.
// Paint callbacks run during rendering and must not mutate the workspace.
type DockChrome struct {
	Frame, TabBar func(*Renderer, Rect)
	Tab, Control  func(*Renderer, *Widget, ControlState) bool
	// WindowTitle paints the single compact window title without a tab shape.
	WindowTitle    func(*Renderer, *Widget, ControlState) bool
	ContentPadding float64
	// TabWidth sizes a tab from its label. Nil keeps the compact default. The
	// result is clamped to the room the group offers.
	TabWidth func(label string) float64
	// TabOverlap shifts each following tab left by this many pixels, so
	// slanted or flared tab shapes can interlock.
	TabOverlap float64
	// TabBarHeight sets the tab strip height (default 36); tabs are 7 px
	// shorter, at its foot. Group controls sit level with the tabs.
	TabBarHeight float64
	// NewTab, when set, adds a "+" button after each group's last tab (widget
	// ID ending "::add", painted by Control) that calls it with the group ID.
	NewTab func(group string)
	// TabAddWidth is the "+" button width (default 26); it is as tall as a tab
	// when TabBarHeight is set.
	TabAddWidth float64
	// TabAddTuck slides the "+" button left under the last tab by this much.
	TabAddTuck float64
	// TabOverflow stops tab buttons from clipping their own painting, so a
	// chrome can draw shadows that spill past the tab bounds.
	TabOverflow bool
	// TabInset shifts the first tab right (default 3), leaving room for a
	// chrome that draws a rounded container around the tab strip.
	TabInset float64
	// TabTop is how far below a tab's top the Tab painter starts the tab it draws.
	// A group's menu and pinned buttons sit level with the tab as drawn.
	TabTop float64
	// TabFlush starts the first tab at the strip's edge, and sets its TabLeads.
	TabFlush bool
	// TabCloseSize and TabCloseInset size and place a tab's close button, painted
	// by Control (its widget ID ends in "::tabx"), when DockWorkspace.TabClose
	// shows one: it is TabCloseSize square, TabCloseInset from the tab's right edge.
	TabCloseSize, TabCloseInset float64
	// Title, when set, paints a panel alone in its group as a title rather than a tab,
	// as an IDE's tool window has its name and no tab while it holds one thing. Its
	// tab keeps working, for focus, the keyboard and dragging, but has no close button:
	// the panel menu closes it.
	Title func(*Renderer, *Widget, ControlState) bool
	// TabHeight, when set, makes tabs this tall in the strip's middle, rather than 7 px
	// shorter than the strip at its foot: tabs that stand apart, as a browser's
	// pills, rather than tabs that join the panel below.
	TabHeight float64
	// TabGap is the room between one tab and the next, for tabs that stand apart.
	TabGap float64
}

// dockChrome prefers explicit mount options, then the UI's skin, then the built-in
// shaped tabs, so that every dock looks like one.
func dockChrome(ui *UI, options DockMountOptions) *DockChrome {
	base := workspaceChrome()
	chrome := options.Chrome
	if chrome == nil && ui.skin != nil {
		chrome = ui.skin.DockChrome()
	}
	if chrome == nil {
		return base
	}
	// A chrome may style only part of a dock: the rest is the built-in look.
	filled := *chrome
	if filled.Frame == nil {
		filled.Frame = base.Frame
	}
	if filled.TabBar == nil {
		filled.TabBar = base.TabBar
	}
	if filled.Tab == nil {
		filled.Tab = base.Tab
	}
	if filled.Control == nil {
		filled.Control = base.Control
	}
	return &filled
}
