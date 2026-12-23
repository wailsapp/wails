package fluidui

import (
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

// windowDragRegions is where a press moves the window. It is a copy of the layout,
// because the native window asks on its own thread, which cannot read the tree.
type windowDragRegions struct{ allow, deny []Rect }

// WindowDrag makes the element a handle that moves the window, for a window with no
// title bar of its own, as --wails-draggable does on a web page. Controls inside it
// still work: a press on one of them is a press on the control. Double-clicking it does
// what double-clicking a title bar does on the platform.
func (e Element) WindowDrag() Element {
	return e.mutate(func(w *Widget) { w.WindowDrag = true })
}

// OnFileDrop runs drop when files are dropped on the element from the system's file
// manager, in the window's action queue, so it can take as long as it needs. The window
// needs EnableFileDrop in application.FluidUIWindowOptions. A drop goes to the nearest
// element under it with OnFileDrop, and it also reaches the window's WindowFilesDropped
// event, with the ID of that element, or of what is under the pointer if none has it.
func (e Element) OnFileDrop(drop func(paths []string) error) Element {
	return e.mutate(func(w *Widget) { w.fileDrop = drop })
}

// publishWindowDrag notes the regions after layout. A window that has none pays for one
// walk over its widgets.
func (ui *UI) publishWindowDrag() {
	marked := slices.ContainsFunc(ui.widgets, func(w *Widget) bool { return w.WindowDrag })
	shared := ui.shared()
	if !marked {
		shared.windowDrag.Store(nil)
		return
	}
	regions := &windowDragRegions{}
	ui.withChildIndex(func() {
		for i, w := range ui.widgets {
			if !w.WindowDrag || !ui.widgetShown(w) {
				continue
			}
			bounds := ui.worldBounds(w)
			regions.allow = append(regions.allow, bounds)
			ui.denyControls(w, regions)
			// What was added after it is over it, even if it is not inside it.
			for _, over := range ui.widgets[i+1:] {
				if !over.acceptsInput() || over.Kind == FlexKind || isFlexContainer(over) || !ui.widgetShown(over) {
					continue
				}
				b := ui.worldBounds(over)
				if b.X < bounds.X+bounds.W && bounds.X < b.X+b.W && b.Y < bounds.Y+bounds.H && bounds.Y < b.Y+b.H {
					regions.deny = append(regions.deny, b)
				}
			}
		}
	})
	shared.windowDrag.Store(regions)
}

// widgetShown reports that nothing keeps w, or what holds it, off the screen.
func (ui *UI) widgetShown(w *Widget) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); w, depth = ui.byID[w.Parent], depth+1 {
		if ui.skipLayout(w) {
			return false
		}
	}
	return true
}

// denyControls leaves what takes input out of a region, however deep it is.
func (ui *UI) denyControls(parent *Widget, regions *windowDragRegions) {
	for _, child := range ui.children(parent.ID) {
		if ui.skipLayout(child) {
			continue
		}
		if child.acceptsInput() && child.Kind != FlexKind && !isFlexContainer(child) {
			regions.deny = append(regions.deny, ui.worldBounds(child))
			continue
		}
		ui.denyControls(child, regions)
	}
}

// notePopup tells the native window whether a menu or a popup is open. While one is, a
// press on a handle is the press that closes it, as clicking off a menu is anywhere
// else, and does not move the window. A dialog leaves the handles as they are.
func (ui *UI) notePopup() {
	top := ui.topOverlay()
	open := ui.selectMenu != nil || top != nil && top.Kind != HoverCardKind && !isModal(top)
	ui.shared().popupOpen.Store(open)
}

// WindowDragDenied reports a control at x, y that a handle around it must leave alone.
func (ui *UI) WindowDragDenied(_ uihost.Key, x, y float64) bool {
	regions := ui.shared().windowDrag.Load()
	return regions != nil && slices.ContainsFunc(regions.deny, func(rect Rect) bool { return rect.Contains(x, y) })
}

// WindowDragAt reports that a press at x, y moves the window. It is for the native
// window, on its own thread.
func (ui *UI) WindowDragAt(_ uihost.Key, x, y float64) bool {
	shared := ui.shared()
	regions := shared.windowDrag.Load()
	if regions == nil || shared.popupOpen.Load() {
		return false
	}
	inside := func(rects []Rect) bool {
		return slices.ContainsFunc(rects, func(rect Rect) bool { return rect.Contains(x, y) })
	}
	return inside(regions.allow) && !inside(regions.deny)
}

// FilesDroppedAt hands paths to what is at x, y, and says which element that was. Call it on
// the UI thread, with Post.
func (ui *UI) FilesDroppedAt(_ uihost.Key, x, y float64, paths []string) string {
	// Not ui.hit, which only finds what takes the pointer: a drop can land on a plain
	// panel. Children come after their parents, so the first found is the deepest.
	for _, w := range slices.Backward(ui.widgets) {
		if w.fileDrop != nil && ui.widgetShown(w) && ui.worldBounds(w).Contains(x, y) {
			drop := w.fileDrop
			ui.Enqueue(Action{Name: "file-drop", Run: func() error { return drop(paths) }})
			return w.ID
		}
	}
	if under := ui.hit(x, y); under != nil {
		return under.ID
	}
	for _, w := range slices.Backward(ui.widgets) {
		if ui.widgetShown(w) && ui.worldBounds(w).Contains(x, y) {
			return w.ID
		}
	}
	return ""
}
