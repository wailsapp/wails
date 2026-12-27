package fluidui

import (
	"fmt"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// Component behaviour remains inside the same retained tree and input loop.
// These hooks are private; applications compose Elements and typed controllers.
type componentHooks struct {
	// name is what errors call this widget, where its Kind says nothing.
	name string
	clip bool
	// clipArea replaces the widget's bounds as what clip keeps, on the same coordinates
	// as those. An empty one paints nothing and takes no input.
	clipArea *Rect
	// solid is a panel over other widgets, which a drag cannot reach through: a drop looks
	// past whatever does not accept it, and would land on what the panel covers.
	solid        bool
	surface      bool // an embedded surface: a foreign renderer paints its bounds
	dropPaint    func(*Renderer, *Widget, DragEvent)
	dragSnapshot func(*Renderer)
	state        any
	tabStop      func(*UI, *Widget) bool
	paint        func(*Renderer, *Widget, Rect)
	beforeLayout func(*UI, *Widget)
	afterLayout  func(*UI, *Widget)
	measure      func(*UI, *Widget, float64, float64) (float64, float64)
	// scrollContent is the height a scroll area's rows take, for one that does not
	// keep them all as children.
	scrollContent func() float64
	key           func(*UI, *Widget, Key, Modifiers) bool
	text          func(*UI, *Widget, string, Modifiers)
	pointer       func(*UI, *Widget, pointerPhase, float64, float64) bool
	hover         func(*UI, *Widget, float64, float64)
	capturesWheel func() bool
	edgePan       func(dx, dy float64) bool // a drag near the edge moves what has no scroll
	unscrolled    bool                      // a scroll area whose children are placed some other way
	pinch         func(from, to flow.XYPosition, factor float64)
	wheel         func(*UI, *Widget, float64, float64, float64, float64) bool
	// keepsWheelAxis has wheel called with one axis at a time, a gesture's whole length.
	keepsWheelAxis bool
	step           func(*UI, *Widget) bool
	stepPending    func(*UI, *Widget) bool // nil conservatively polls a component step
	removed        func(*UI, *Widget)
	// hoverOnly is a widget the pointer can be over, for its tooltip, that presses
	// go through to whatever is beneath it.
	hoverOnly bool
	// headerControl is a button in a dock header, which keeps its own presses.
	headerControl bool
	// contextMenu answers the secondary button or Shift+F10 on a descendant, for a
	// component that decides by what was hit. keyboard means x and y are not a point.
	contextMenu func(ui *UI, target *Widget, x, y float64, keyboard bool) bool
	// secondaryDrag offers a secondary press to be held and dragged: true when it has
	// readied a drag, and the context menu waits for the release.
	secondaryDrag func(ui *UI, target *Widget, x, y float64) bool
	// accessible adds to what an accessibility snapshot says of the widget.
	accessible func(*UI, *Widget, *AccessibilityNode)
	// childOrder gives the widget's children in the order they read.
	childOrder func([]*Widget) []*Widget
}

type pointerPhase uint8

const (
	pointerMove pointerPhase = iota
	pointerDown
	pointerUp
)

// Lookup returns the retained widget for advanced applications. Widget state
// belongs to the UI update goroutine; callers must not modify it concurrently.
func (ui *UI) Lookup(id string) (*Widget, bool) {
	w, ok := ui.byID[id]
	return w, ok
}

// Focus moves keyboard focus to an available, focusable widget, revealing its
// carousel slides and scroll-area ancestors when needed.
func (ui *UI) Focus(id string) error {
	w := ui.byID[id]
	if w == nil || !ui.focusAvailable(w) || isOverlay(w) || !w.explicitFocusAllowed() || ui.inHoverCard(w) || ui.comboboxAuxiliary(w) {
		return fmt.Errorf("widget %q cannot receive focus", id)
	}
	ui.setFocus(w, true)
	return nil
}

// Focused returns the ID of the focused widget, or the empty string.
func (ui *UI) Focused() string { return ui.focused }

// Hovered returns the ID of the widget under the pointer, or the empty string.
func (ui *UI) Hovered() string { return ui.hover }

// Blur removes keyboard focus and ends any active text input session.
func (ui *UI) Blur() { ui.setFocus(nil, false) }

// Remove removes a component subtree and cancels interaction with its children.
// Other widgets keep their identity and state. IDs can be reused after removal.
func (ui *UI) Remove(id string) error { return ui.RemoveAll(id) }

// RemoveAll removes each of ids and its descendants as Remove does, in one pass over
// the widgets: removing many widgets one at a time looks at every widget each time.
// Nothing is removed when one of ids is unknown.
func (ui *UI) RemoveAll(ids ...string) error {
	for _, id := range ids {
		if ui.byID[id] == nil {
			return fmt.Errorf("unknown widget %q", id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	removed := make(map[string]*Widget)
	var removedWidgets []*Widget
	var observers []*removalObserver
	inside := ui.descendants(ids...)
	for _, w := range ui.widgets {
		if inside(w) {
			removed[w.ID] = w
			removedWidgets = append(removedWidgets, w)
			observers = append(observers, ui.takeRemovalObservers(w)...)
		}
	}
	var callbacks []func()
	queue := func(w *Widget, kind EventType, value any) {
		if w != nil {
			callbacks = append(callbacks, func() { ui.emit(w, kind, value) })
		}
	}
	closing, oldFocus, clearFocus, returnFocus := ui.removingOverlays(removed)
	if ui.selectMenu != nil && removed[ui.selectMenu.owner] != nil {
		menu := ui.selectMenu
		ui.selectMenu = nil
		ui.menuPointer = false
		ui.menuCapture = 0
		if menu.context && removed[menu.returnFocus] == nil && returnFocus == "" {
			returnFocus = menu.returnFocus
		}
		queue(removed[menu.owner], OpenChange, false)
	}
	ui.removingPointerState(removed, queue)
	if !clearFocus {
		oldFocus = nil
	}
	if oldFocus != nil {
		ui.focused = ""
	}
	closed := ui.detachRemovedWidgets(removed, closing)
	if oldFocus != nil {
		ui.emit(oldFocus, Blur, nil)
	}
	for _, callback := range callbacks {
		callback()
	}
	// Close notifications follow removal, so callbacks may reuse IDs safely.
	for _, w := range closed {
		ui.emit(w, OpenChange, false)
	}
	for _, w := range removedWidgets {
		if w.component != nil && w.component.removed != nil {
			w.component.removed(ui, w)
		}
	}
	if clearFocus && ui.focused == "" {
		if target := ui.byID[returnFocus]; target != nil && ui.available(target) {
			ui.setFocus(target, true)
		}
	}
	notifyRemoved(observers)
	return nil
}

// Removing overlays records their focus destinations before detaching the tree.
func (ui *UI) removingOverlays(removed map[string]*Widget) (map[string]*Widget, *Widget, bool, string) {
	closing := make(map[string]*Widget)
	for _, w := range ui.widgets {
		dependent := w.Kind == HoverCardKind && w.HoverCard != nil && removed[w.HoverCard.AnchorID] != nil
		if removed[w.ID] != nil || dependent {
			if isOverlay(w) && w.Open {
				closing[w.ID] = w
				w.Open = false
			}
			ui.hoverCardClosed(w)
		}
	}
	oldFocus := ui.byID[ui.focused]
	clearFocus := removed[ui.focused] != nil
	returnFocus := ""
	for _, overlay := range ui.overlays {
		if w := closing[overlay]; w != nil && ui.descendant(oldFocus, w.ID) {
			clearFocus = true
			if returnFocus == "" && removed[w.returnFocus] == nil {
				returnFocus = w.returnFocus
			}
		}
	}
	return closing, oldFocus, clearFocus, returnFocus
}

// Only gestures owned by the removed subtree are interrupted.
func (ui *UI) removingPointerState(removed map[string]*Widget, queue func(*Widget, EventType, any)) {
	if removed[ui.captured] != nil {
		ui.captured = ""
		ui.resizing = false
	}
	if removed[ui.hover] != nil {
		ui.hover = ""
	}
	if removed[ui.textSelecting] != nil {
		ui.textSelecting = ""
	}
	if removed[ui.tooltip.owner] != nil || removed[ui.tooltip.pending] != nil {
		ui.closeTooltip()
	}
	if ui.scrollDrag != nil && removed[ui.scrollDrag.owner] != nil {
		ui.scrollDrag = nil
	}
	if ui.carouselDrag != nil && removed[ui.carouselDrag.owner] != nil {
		ui.carouselDrag = nil
	}
	if drag := ui.resizableDrag; drag != nil {
		cancel := removed[drag.owner] != nil
		for _, panel := range drag.ids {
			cancel = cancel || removed[panel] != nil
		}
		if cancel {
			ui.resizableDrag = nil
		}
	}
	if drag := ui.drag; drag != nil && (removed[drag.event.Source] != nil || removed[drag.event.Target] != nil) {
		ui.drag = nil
		if drag.active {
			event := drag.event
			event.Cancelled, event.Accepted, event.Dropped = true, false, false
			queue(ui.byID[event.Target], DragLeave, event)
			queue(ui.byID[event.Source], DragEnd, event)
		}
	}
}

func (ui *UI) detachRemovedWidgets(removed, closing map[string]*Widget) []*Widget {
	remaining := ui.widgets[:0]
	for _, w := range ui.widgets {
		if removed[w.ID] != nil {
			w.parentLookup = widgetParentLookup{}
			delete(ui.byID, w.ID)
		} else {
			remaining = append(remaining, w)
		}
	}
	clear(ui.widgets[len(remaining):])
	ui.widgets = remaining
	ui.widgetsGen++
	for id := range ui.raised {
		if removed[id] != nil {
			delete(ui.raised, id)
		}
	}
	var closed []*Widget
	for i := len(ui.overlays) - 1; i >= 0; i-- {
		if w := closing[ui.overlays[i]]; w != nil {
			closed = append(closed, w)
		}
	}
	stack := ui.overlays[:0]
	for _, overlay := range ui.overlays {
		if removed[overlay] == nil && closing[overlay] == nil {
			stack = append(stack, overlay)
		}
	}
	ui.overlays = stack
	return closed
}

// Update advances timers from an application's monotonic elapsed time and
// reports whether a repaint is needed. It never starts background goroutines.
// Native adapters call it automatically; headless callers control the clock.
func (ui *UI) Update(elapsed time.Duration) bool {
	ui.scrollChanged = false
	ui.AnimationTime = max(0, elapsed.Seconds())
	changed := ui.StepMenus()
	ui.notePopup()
	changed = ui.StepEffects() || changed
	changed = ui.stepTooltips() || changed
	changed = ui.stepHoverCards() || changed
	changed = ui.stepScrollbars() || changed
	changed = ui.stepCustomElements(elapsed) || changed
	surface := false
	for _, w := range append([]*Widget(nil), ui.widgets...) {
		if ui.byID[w.ID] != w {
			continue
		}
		// Custom steps also run while hidden so they can settle timers instead
		// of resuming stale progress when an ancestor becomes visible again.
		if w.OnStep != nil && w.OnStep(ui, w) {
			changed = true
		}
		// Any of these callbacks can remove, hide or scroll away the widget, or turn
		// motion off, and the next is not for one that has gone.
		for _, step := range w.onFrame {
			if ui.byID[w.ID] != w || !ui.framePending(w) {
				break
			}
			changed = step(ui.AnimationTime) || changed
		}
		if ui.byID[w.ID] != w {
			continue
		}
		if !ui.visible(w) {
			continue
		}
		if ui.stepShimmer(w) {
			changed = true
		}
		if w.Kind == ImageKind && ui.stepSVG(w) {
			changed = true
		}
		if w.component != nil && w.component.step != nil {
			ui.repaint.stepSurface = false
			if !w.component.step(ui, w) {
				continue
			}
			if ui.repaint.stepSurface {
				surface = true // (an embedded surface's own content changed)
			} else {
				changed = true
			}
		}
	}
	ui.repaint.surfaceOnly = surface && !changed
	return changed || surface
}

// UpdateSurfaceOnly reports whether the change the last Update found was in the
// content of embedded surfaces alone: the interface around them did not change.
func (ui *UI) UpdateSurfaceOnly() bool { return ui.repaint.surfaceOnly }

func (ui *UI) componentLayout(after bool) {
	for _, w := range append([]*Widget(nil), ui.widgets...) {
		if !after && w.textWrap != nil {
			// As typography's: what a measurer said is good for one layout.
			w.textWrap.measured.clear()
		}
		if ui.byID[w.ID] != w || w.component == nil || ui.skipLayout(w) {
			continue
		}
		callback := w.component.beforeLayout
		if after {
			callback = w.component.afterLayout
		}
		if callback != nil {
			callback(ui, w)
		}
	}
}

func (ui *UI) componentKey(key Key, mods Modifiers) bool {
	widgets := append([]*Widget(nil), ui.widgets...)
	for i := len(widgets) - 1; i >= 0; i-- {
		w := widgets[i]
		if ui.byID[w.ID] == w && w.component != nil && w.component.key != nil && ui.available(w) && w.component.key(ui, w, key, mods) {
			return true
		}
	}
	return false
}

func (ui *UI) componentPointer(phase pointerPhase, x, y float64) bool {
	widgets := append([]*Widget(nil), ui.widgets...)
	for i := len(widgets) - 1; i >= 0; i-- {
		w := widgets[i]
		if ui.byID[w.ID] == w && w.component != nil && w.component.pointer != nil && ui.available(w) && w.component.pointer(ui, w, phase, x, y) {
			return true
		}
	}
	return false
}

// componentHover tells the widget under the pointer where on it the pointer is, for one
// that is a list of things not widgets of their own.
func (ui *UI) componentHover(x, y float64) {
	if w := ui.byID[ui.hover]; w != nil && w.component != nil && w.component.hover != nil {
		w.component.hover(ui, w, x, y)
	}
}

// Visible reports whether a widget is shown: it exists and neither it nor an
// ancestor is hidden, collapsed, an inactive tab or a closed overlay. A host
// uses it to skip work for panels the user cannot see.
func (ui *UI) Visible(id string) bool {
	w := ui.byID[id]
	return w != nil && ui.visible(w)
}

// Enabled reports whether a widget exists and neither it nor an ancestor is
// disabled or loading.
func (ui *UI) Enabled(id string) bool {
	w := ui.byID[id]
	return w != nil && ui.enabled(w)
}
