package fluidui

import (
	"slices"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

// The functions in this file take a uihost.Key, which can only be named inside
// this module. They are how the window host, the renderers and the tools reach
// the toolkit's internals; they are not part of its API.

// HostAccessibilityTree lets the native host supply cleared storage for a
// snapshot. The host may reuse it once the bridge has copied the nodes.
func (ui *UI) HostAccessibilityTree(_ uihost.Key, storage []AccessibilityNode) []AccessibilityNode {
	return ui.accessibilityTree(storage[:0])
}

// HostScrolled reports movement since the start of this UI update, or a wheel or
// touchpad scroll still under way: a fast display updates between its events. A gesture
// with phases is kept after its end, and only counts while it moves.
func (ui *UI) HostScrolled(_ uihost.Key) bool {
	return ui.scrollChanged || ui.scrollGesture != nil && ui.scrollGesture.unphased
}

// HostWheel routes one wheel or touchpad message. Only an existing gesture that
// merely changed the destination of its smooth scroll, or moved a touchpad's exact
// distance, can keep the current layout. A new target, a control, a wheel's direct
// movement, edge pulls and a touchpad scroll the application hears all take the
// ordinary input path.
func (ui *UI) HostWheel(_ uihost.Key, in ScrollInput) (targetOnly bool) {
	g := ui.scrollGesture
	if g == nil || !g.unphased || g.blocked || g.control != nil || g.target == nil ||
		in.Phase != ScrollDelta || in.Momentum || ui.tooltip.owner != "" {
		ui.HandleScroll(in)
		return false
	}
	w := g.target
	before, pull := scrollVisualOffset(w), scrollPull(w)
	ui.scrollHeard = false
	return ui.HandleScroll(in) && ui.scrollGesture == g && !g.blocked && g.target == w && !ui.scrollHeard &&
		(in.Precise || !ui.instantScroll(w) && before == scrollVisualOffset(w)) && pull == scrollPull(w)
}

// HostScrollHeard reports whether the application heard of the last scroll HostWheel
// routed, or of what that brought under the pointer.
func (ui *UI) HostScrollHeard(_ uihost.Key) bool { return ui.scrollHeard }

// HostOwnEvents marks OnEvent as a view file's, which does nothing about a scroll or a
// hover.
func (ui *UI) HostOwnEvents(_ uihost.Key) { ui.ownEvents = true }

// HostPinchStart begins a pinch of two fingers on a touchscreen, with the middle between
// them at a point, and reports whether something there zooms. What the first finger was
// doing is cancelled.
func (ui *UI) HostPinchStart(_ uihost.Key, x, y float64) bool {
	if !finite(x) || !finite(y) {
		return false
	}
	w := ui.pinchTarget(x, y)
	if w == nil {
		return false
	}
	ui.CancelPointer()
	if ui.pinchTarget(x, y) != w { // what was told of it can have opened something over w
		return false
	}
	ui.pinched = w
	return true
}

// HostPinchMove moves the middle between the fingers of a pinch, and multiplies the size
// by factor. The gesture stays with what it began on, until CancelPointer or until that
// no longer zooms.
func (ui *UI) HostPinchMove(_ uihost.Key, fromX, fromY, toX, toY, factor float64) {
	w := ui.pinched
	if w == nil || !finite(fromX) || !finite(fromY) || !finite(toX) || !finite(toY) || !finite(factor) || factor <= 0 {
		return
	}
	if ui.byID[w.ID] != w || !ui.available(w) || !pinches(w) {
		ui.pinched = nil
		return
	}
	ui.pinch(w, flow.XYPosition{X: fromX, Y: fromY}, flow.XYPosition{X: toX, Y: toY}, factor)
}

// ActionsBusy reports whether an action is queued or running, so that a tool can wait
// for what a view's load action sets before it draws the result.
func (ui *UI) ActionsBusy(_ uihost.Key) bool {
	shared := ui.shared()
	shared.mu.Lock()
	defer shared.mu.Unlock()
	return shared.working || len(shared.pending) > 0
}

// ImagesBusy reports whether the picture of an ImageSource is still loading, so that a
// tool can wait for pictures before it draws. Flush shows those that have loaded.
func (ui *UI) ImagesBusy(_ uihost.Key) bool { return ui.imagesBusy() }

// NewGPURenderer keeps the widget API independent of the GPU window adapter.
// Ownership of backend transfers to the renderer only on success.
func NewGPURenderer(_ uihost.Key, width, height int, scale float64, theme Theme, backend uihost.Backend[Rect]) (*Renderer, error) {
	return newGPURenderer(width, height, scale, theme, backend)
}

// WithGPU paints external GPU content within the current clipping and opacity
// state. The callback borrows the backend; it must not close or retain it.
func (r *Renderer) WithGPU(_ uihost.Key, paint func(uihost.Backend[Rect]) error) error {
	return r.withGPU(paint)
}

// RegisterPurePainter marks a PaintControl that paints only from its arguments (and, for a
// closure, values it captured that never change): widgets painted by it can be copied from the
// last frame like the built-in ones. A widget whose PaintControl is not registered is drawn
// every frame.
func RegisterPurePainter(_ uihost.Key, paint func(*Renderer, *Widget, ControlState) bool) {
	registerPurePainter(paint)
}

// RegisterPurePaint marks a Paint that paints only from its bounds and the renderer, as
// RegisterPurePainter does a PaintControl.
func RegisterPurePaint(_ uihost.Key, paint func(*Renderer, Rect)) { registerPurePaint(paint) }

// SettleKeeps waits for saves in progress from Keep and for actions, for up to limit,
// as an application quits. It reports whether they finished.
func SettleKeeps(_ uihost.Key, limit time.Duration) bool { return settleKeeps(limit) }

// SetHostKeys names what hears a key the UI and OnKey have left, which is how a
// window's host reaches what the application bound outside the toolkit.
func (ui *UI) SetHostKeys(_ uihost.Key, keys func(Key, Modifiers) bool) { ui.hostKeys = keys }

// WhenReady runs ready once e and the tree around it are registered, which is when
// something that adds widgets of its own can do so.
func WhenReady(_ uihost.Key, e Element, ready func(*UI) error) Element {
	return mounted(e, nil, nil, ready)
}

// FlushPosted runs one batch between frames on the native UI thread.
// Leave the host's update hooks for the next normal Flush.
func (ui *UI) FlushPosted(_ uihost.Key) bool { return ui.flushPosted() }

// AddFlush has Flush run f as well: a host with work of its own to do on the UI
// thread, inside a UI something else is driving. f reports whether it did anything.
func (ui *UI) AddFlush(_ uihost.Key, f func() bool) { ui.flushers = append(ui.flushers, f) }

// NaturalSize is the size the tree asks for, for a host opening a window to fit it. A
// width or height of zero is free, and the other holds still, which is how a host gets
// the height text wraps to at a width. Zero in the result means no natural size in that
// axis. Call it on a laid-out UI whose measurer is the renderer that will draw it.
func (ui *UI) NaturalSize(_ uihost.Key, width, height float64) (float64, float64) {
	return ui.contentSize(width, height)
}

// ShowBound shows again what the id's named binding holds, after something other
// than the binding changed the control, as a form's held buttons being let go does.
func (ui *UI) ShowBound(_ uihost.Key, id, name string) {
	for _, entry := range slices.Clone(ui.bound[id]) {
		entry.reshow(name)
	}
}
