package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"time"
)

// ElementSize is a size in logical pixels, independent of device scale.
type ElementSize struct{ Width, Height float64 }

// ElementConstraints describes the space proposed by native flex layout. It is
// not a hard maximum: return the intrinsic size and let FlexStyle apply limits.
// Either dimension can be +Inf when unconstrained. Measure must be pure; layout
// may ask several times. Negative/NaN proposals are normalised to zero.
type ElementConstraints struct{ AvailableWidth, AvailableHeight float64 }

// CustomElement is a retained native leaf primitive. Create one implementation
// per registered element. Measure supplies intrinsic size, Layout caches local
// geometry for the allocated size, and Paint draws that geometry. Layout can run
// repeatedly; Paint must neither mutate state nor retain its renderer/context.
// Compose children with native Element containers, not a second widget tree.
// This phase separation is inspired by GPUI; the toolkit retains the implementation
// across frames instead of rebuilding a frame-local element tree.
type CustomElement interface {
	Measure(ElementConstraints) ElementSize
	Layout(ElementSize)
	Paint(*Renderer, CustomPaintContext)
}

// CustomPaintContext is a transient display snapshot. Bounds is in world logical
// coordinates (including parent offsets and scrolling); transforms and clipping
// are already installed on the renderer. Offset local geometry by Bounds.X/Y
// once. State.Focused means the native keyboard focus ring should be visible.
// The implementation owns all paint, including its focus indicator.
type CustomPaintContext struct {
	Bounds Rect
	State  ControlState
}

// CustomElementOptions configures native participation. Focusable controls must
// supply meaningful Accessibility metadata and implement keyboard behaviour.
// Pointer input is enabled by implementing CustomElementInput. All custom paint
// is clipped to the allocated bounds; reserve inset space for focus rings.
type CustomElementOptions struct {
	Focusable     bool
	Accessibility *AccessibilityOptions
	// KeepWheelAxis gives CustomWheel events one axis at a time: the one a gesture
	// started along, until it ends, as a two-axis scroll area moves. Use it where the axes
	// mean different things. Without it a diagonal gesture arrives as it is.
	KeepWheelAxis bool
}

// CustomElementInput is optional. Pointer events use native hit testing and
// capture; a press captures until release/cancel, including outside bounds.
// Return true for handled keys/wheel; false leaves key/wheel routing to the
// native UI. Pointer/focus/text notifications ignore the result. Text is committed
// text only; compose native Input/Textarea for editing, selection and IME.
type CustomElementInput interface {
	HandleEvent(CustomElementContext, CustomElementEvent) bool
}

// CustomElementUpdater is optional and runs even while hidden/disabled. elapsed
// is the host's monotonic total time, not a delta. Return true after changing
// state to request layout and paint from a native host calling UI.Update.
type CustomElementUpdater interface {
	Update(CustomElementContext, time.Duration) bool
}

// CustomElementLifecycle is optional. Removed runs once per removal, after the
// element is detached, including RemoveTree/Replace. Release owned resources and
// reset transient state here. Failed registration never invokes it. There is no
// mount callback: allocate state at construction, geometry in Layout, and do
// deferred work in Update. Dispose unregistered resources in the calling app.
type CustomElementLifecycle interface{ Removed() }

// CustomEventKind identifies an input notification. Pointer carries the existing
// PointerEvent payload; Enter/Leave carry local position but no pointer phase.
type CustomEventKind uint8

const (
	CustomPointer CustomEventKind = iota
	CustomPointerEnter
	CustomPointerLeave
	CustomKeyDown
	CustomKeyUp
	CustomText
	CustomFocus
	CustomBlur
	CustomWindowFocus
	CustomWheel
)

type CustomElementEvent struct {
	Kind           CustomEventKind
	Pointer        PointerEvent
	Key            Key
	Modifiers      Modifiers
	Text           string
	DeltaX, DeltaY float64 // local logical pixels, for wheel events
	Precise        bool
	WindowFocused  bool
}

// CustomElementContext grants scoped update operations, never raw tree access.
// Use only on the UI update goroutine. A retained context becomes inert when its
// widget incarnation is removed/replaced, even if the same ID/pointer returns.
type CustomElementContext struct {
	ui          *UI
	widget      *Widget
	incarnation AccessibilityID
}

func (c CustomElementContext) valid() bool {
	return c.ui != nil && c.widget != nil && c.ui.byID[c.widget.ID] == c.widget && c.widget.accessibilityID == c.incarnation
}

// Invalidate requests layout and paint on the next UI.Update. A custom host must
// honour Update's result and call Layout before DrawPrepared.
func (c CustomElementContext) Invalidate() {
	if c.valid() {
		c.widget.custom.dirty = true
	}
}

// Focus uses native focus availability, scroll reveal and keyboard-ring behaviour.
func (c CustomElementContext) Focus() bool {
	return c.valid() && c.widget.custom.options.Focusable && c.ui.FocusWidget(c.widget.ID)
}
func (c CustomElementContext) Visible() bool { return c.valid() && c.ui.visible(c.widget) }
func (c CustomElementContext) Enabled() bool { return c.valid() && c.ui.enabled(c.widget) }

// ReducedMotion reports the host's accessibility preference for animation.
func (c CustomElementContext) ReducedMotion() bool { return !c.valid() || c.ui.ReducedMotion }

// NewCustomElement adapts a public implementation to native retained layout,
// paint, input and removal. Add with UI.AddTree; nil (including typed nil) is a
// registration error. Do not replace its Kind, PaintControl or lifecycle hooks.
// NewCustom remains the simpler paint-only decoration constructor.
func NewCustomElement(element CustomElement, options CustomElementOptions) Element {
	return idNewCustomElement(placeholderID(), element, options)
}

// idNewCustomElement is NewCustomElement with the ID it is given.
func idNewCustomElement(id string, element CustomElement, options CustomElementOptions) Element {
	if nilCustomElement(element) {
		return Element{Widget: &Widget{ID: id, Kind: CustomKind}, err: fmt.Errorf("custom element %q has a nil implementation", id)}
	}
	b := &customElementBinding{element: element, options: options}
	w := &Widget{ID: id, Kind: CustomKind, Accessibility: options.Accessibility, custom: b}
	w.PaintControl = func(r *Renderer, display *Widget, state ControlState) bool {
		r.Clip(display.Bounds, 0, func() { element.Paint(r, CustomPaintContext{Bounds: display.Bounds, State: state}) })
		return true
	}
	w.component = &componentHooks{
		tabStop: func(*UI, *Widget) bool { return options.Focusable },
		measure: func(_ *UI, w *Widget, width, height float64) (float64, float64) {
			size := element.Measure(ElementConstraints{customAvailable(width), customAvailable(height)})
			if w.preferred.W > 0 {
				size.Width = w.preferred.W
			}
			if w.preferred.H > 0 {
				size.Height = w.preferred.H
			}
			return customDimension(size.Width), customDimension(size.Height)
		},
		afterLayout: func(_ *UI, w *Widget) {
			if w.custom != nil {
				element.Layout(ElementSize{w.Bounds.W, w.Bounds.H})
			}
		},
		text: func(u *UI, w *Widget, text string, mods Modifiers) {
			u.customEvent(w, CustomElementEvent{Kind: CustomText, Text: text, Modifiers: mods})
		},
		keepsWheelAxis: options.KeepWheelAxis,
		wheel: func(u *UI, w *Widget, x, y, dx, dy float64) bool {
			dx, dy = u.inputVector(w, dx, dy)
			return u.customEvent(w, CustomElementEvent{Kind: CustomWheel, Pointer: u.customPointer(w, "", x, y), DeltaX: dx, DeltaY: dy, Precise: u.wheelPrecise || u.ReducedMotion})
		},
		removed: func(u *UI, w *Widget) {
			// Removal is silent to ordinary widget events, but a custom primitive must
			// release any press/hover state before disposing its resources.
			u.cancelCustomInteraction(w)
			if lifecycle, ok := element.(CustomElementLifecycle); ok {
				lifecycle.Removed()
			}
		},
	}
	return Element{Widget: w}
}

type customElementBinding struct {
	element                 CustomElement
	options                 CustomElementOptions
	dirty, pressed, hovered bool
	hover                   PointerEvent // the hover motion it was last told of
}

// pending reports work the next Update has for this element without any input.
func (b *customElementBinding) pending() bool {
	_, polled := b.element.(CustomElementUpdater)
	return polled || b.dirty || b.pressed
}

func nilCustomElement(e CustomElement) bool {
	if e == nil {
		return true
	}
	v := reflect.ValueOf(e)
	switch v.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Interface, reflect.Chan:
		return v.IsNil()
	}
	return false
}
func customAvailable(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	return v
}
func customDimension(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}
func (w *Widget) customInteractive() bool {
	if w.custom == nil {
		return false
	}
	_, input := w.custom.element.(CustomElementInput)
	return input || w.custom.options.Focusable
}
func (ui *UI) customContext(w *Widget) CustomElementContext {
	return CustomElementContext{ui: ui, widget: w, incarnation: w.accessibilityID}
}
func (ui *UI) customEvent(w *Widget, event CustomElementEvent) bool {
	if w.custom == nil {
		return false
	}
	if ui.customEventQueue != nil {
		incarnation := w.accessibilityID
		*ui.customEventQueue = append(*ui.customEventQueue, func() {
			if ui.byID[w.ID] == w && w.accessibilityID == incarnation {
				ui.customEvent(w, event)
			}
		})
		return false
	}
	if input, ok := w.custom.element.(CustomElementInput); ok {
		w.custom.dirty = true
		return input.HandleEvent(ui.customContext(w), event)
	}
	return false
}
func (ui *UI) customPointer(w *Widget, phase PointerPhase, x, y float64) PointerEvent {
	x, y = ui.inputPoint(w, x, y)
	b := ui.worldBounds(w)
	return PointerEvent{Phase: phase, Target: w.ID, X: x - b.X, Y: y - b.Y, Bounds: Rect{W: b.W, H: b.H}}
}
func (ui *UI) customPointerEvent(w *Widget, event PointerEvent) {
	w.custom.pressed = event.Phase == PointerPress || event.Phase == PointerMove && w.custom.pressed
	w.custom.hover = PointerEvent{} // it has heard of the pointer elsewhere since
	ui.customEvent(w, CustomElementEvent{Kind: CustomPointer, Pointer: event, Modifiers: event.Modifiers})
}
func (ui *UI) cancelCustomInteraction(w *Widget) {
	b := w.custom
	if b.pressed {
		b.pressed = false
		ui.customEvent(w, CustomElementEvent{Kind: CustomPointer, Pointer: ui.customPointer(w, PointerCancel, ui.pointerX, ui.pointerY)})
	}
	if b.hovered {
		b.hovered, b.hover = false, PointerEvent{}
		ui.customEvent(w, CustomElementEvent{Kind: CustomPointerLeave, Pointer: ui.customPointer(w, "", ui.pointerX, ui.pointerY)})
	}
}
func (ui *UI) updateCustomElement(w *Widget, elapsed time.Duration, under *pointerHit) bool {
	b := w.custom
	if b.pressed && (ui.captured != w.ID || !ui.available(w)) {
		if ui.captured == w.ID {
			ui.captured = ""
		}
		b.pressed = false
		under.forget()
		ui.customEvent(w, CustomElementEvent{Kind: CustomPointer, Pointer: ui.customPointer(w, PointerCancel, ui.pointerX, ui.pointerY)})
		b.dirty = true
	}
	if ui.byID[w.ID] != w {
		return true
	}
	hovered := ui.available(w) && ui.hasPointer && under.widget(ui) == w
	if hovered != b.hovered {
		b.hovered = hovered
		under.forget()
		kind := CustomPointerLeave
		if hovered {
			kind = CustomPointerEnter
		} else {
			b.hover = PointerEvent{}
		}
		ui.customEvent(w, CustomElementEvent{Kind: kind, Pointer: ui.customPointer(w, "", ui.pointerX, ui.pointerY)})
		b.dirty = true
	}
	if ui.byID[w.ID] != w {
		return true
	}
	if updater, ok := b.element.(CustomElementUpdater); ok {
		under.forget()
		if updater.Update(ui.customContext(w), elapsed) {
			b.dirty = true
		}
	}
	changed := b.dirty
	b.dirty = false
	return changed
}

func (w *Widget) explicitFocusAllowed() bool {
	if w.custom != nil {
		return w.custom.options.Focusable
	}
	return !isDecoration(w.Kind) || w.Draggable || w.OnKey != nil
}

// Hover motion is delivered after native overlays and gestures have had their
// turn. Captured motion continues through the normal widget pointer dispatcher.
func (ui *UI) customHoverMove(x, y float64) {
	if !ui.hasCustom {
		return
	}
	if ui.captured != "" {
		return
	}
	w := ui.hit(x, y)
	if w == nil || w.custom == nil {
		return
	}
	// The host asks again where a resting pointer is after each repaint. Telling the
	// element of that as motion would have it repaint, and the host ask again, for ever.
	event := ui.customPointer(w, PointerMove, x, y)
	if w.custom.hovered && event == w.custom.hover {
		return
	}
	w.custom.hover = event
	ui.customEvent(w, CustomElementEvent{Kind: CustomPointer, Pointer: event})
}

// Keep custom-only scheduling and allocation separate from built-in behaviour.
func (ui *UI) stepCustomElements(elapsed time.Duration) bool {
	if !ui.hasCustom {
		return false
	}
	changed := false
	var under pointerHit
	for _, w := range append([]*Widget(nil), ui.widgets...) {
		if w.custom != nil && ui.byID[w.ID] == w {
			changed = ui.updateCustomElement(w, elapsed, &under) || changed
		}
	}
	return changed
}

// pointerHit is what is under the pointer, found once for all the custom elements an
// update steps rather than by each of them: a search of the whole tree apiece. Anything
// that runs an element's own code forgets it, as that code may change the tree.
type pointerHit struct {
	found bool
	under *Widget
}

func (p *pointerHit) widget(ui *UI) *Widget {
	if !p.found {
		p.under, p.found = ui.hit(ui.pointerX, ui.pointerY), true
	}
	return p.under
}

func (p *pointerHit) forget() { *p = pointerHit{} }
func (ui *UI) layoutCustomRoot(w *Widget, available Rect) {
	if w.custom == nil || w.parent != nil && isFlexKind(w.parent.Kind) {
		return
	}
	width, height := ui.intrinsic(w, available.W, available.H)
	w.Bounds = Rect{available.X + w.preferred.X, available.Y + w.preferred.Y, width, height}
}
