package fluidui

import (
	"fmt"
	"math"
	"time"
)

const (
	defaultHoldToConfirmDuration = 1500 * time.Millisecond
	holdToConfirmCancelFeedback  = 350 * time.Millisecond
)

// HoldToConfirmProps configures a destructive or high-consequence action that
// completes only after a sustained press.
//
// Duration defaults to 1.5s. Zero or a negative value selects the default; a
// positive duration is used exactly as supplied. OnConfirm runs once per hold
// after the duration has elapsed. OnCancel runs once if the pointer is released
// or leaves the control, the matching key is released, focus moves away, or the
// control becomes disabled, hidden or loading before completion.
//
// Description overrides the accessible description. The generated description
// explains both the hold duration and the cancellation behaviour.
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}

// HoldToConfirm is a retained action. Element mounts it; Progress and
// Holding expose live state for applications and tests. Pointer and keyboard
// presses share the same UI.AnimationTime clock, so both complete at exactly
// the configured duration.
//
// Pointer: press and hold inside the control; leaving its bounds or releasing
// early cancels. Keyboard: focus it and hold Enter or Space; releasing the
// matching key cancels. Focus loss, disabling and hidden ancestors cancel too.
//
// Visible feedback fills the button from left to right while held and shows the
// elapsed percentage. With UI.ReducedMotion the fill snaps to eighths instead
// of moving continuously, but the hold duration and completion threshold are
// unchanged. A short "Cancelled" state follows each cancelled hold. Assistive
// activation starts the same hold timer rather than bypassing it.
type HoldToConfirm struct {
	element Element
	root    *Widget
	props   HoldToConfirmProps
	ui      *UI
	seconds float64

	active   bool
	fired    bool
	progress float64
	started  float64
	key      Key

	cancelled  bool
	canceledAt float64
	reduced    bool
}

// NewHoldToConfirm creates a compact button with hold-to-confirm
// behaviour. The button keeps its visible text as its accessible name and adds
// instructions for pointer, keyboard and assistive activation.
//
// Generated state is internal; mount Element once and call controller methods
// on the UI goroutine.
// Use Into to reach its *HoldToConfirm.
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element {
	return idNewHoldToConfirm(placeholderID(), text, props)
}

// idNewHoldToConfirm is NewHoldToConfirm with the ID it is given.
func idNewHoldToConfirm(id, text string, props HoldToConfirmProps) Element {
	duration := props.Duration
	if duration <= 0 {
		duration = defaultHoldToConfirmDuration
	}
	h := &HoldToConfirm{props: props, seconds: duration.Seconds()}
	e := idButton(id, text).Variant(props.Variant).Disabled(props.Disabled)
	w := e.Widget
	h.root, h.element = w, e

	description := props.Description
	if description == "" {
		description = fmt.Sprintf("Press and hold the button, Enter or Space for %s. Release early to cancel.", duration.Round(50*time.Millisecond))
		if props.Disabled {
			description = "Unavailable. " + description
		}
	}
	w.Accessibility = &AccessibilityOptions{
		Role:        AccessibilityButton,
		Description: description,
	}
	w.OnPointer = h.pointer
	w.OnKey = h.keyDown
	w.OnKeyUp = h.keyUp
	w.OnEvent = h.event
	w.OnStep = h.step
	w.OnStepPending = func() bool { return h.active || h.cancelled }
	w.PaintControl = h.paint
	return mounted(e, h, func(ui *UI) { h.ui = ui }, nil)
}

// Progress returns the current hold fraction in [0, 1]. It reaches one when the
// action confirms and returns to zero after release or cancellation.
func (h *HoldToConfirm) Progress() float64 { return h.progress }

// Holding reports whether a pointer or keyboard hold is currently active.
func (h *HoldToConfirm) Holding() bool { return h.active }

// Root returns the retained button widget.
func (h *HoldToConfirm) Root() *Widget { return h.root }

func (h *HoldToConfirm) now() float64 {
	if h.ui != nil {
		return h.ui.AnimationTime
	}
	return 0
}

func (h *HoldToConfirm) start(now float64) {
	h.active, h.fired = true, false
	h.progress, h.started = 0, now
	h.cancelled = false
	h.setBusy(true)
}

func (h *HoldToConfirm) reset() {
	h.active, h.fired, h.progress = false, false, 0
	h.key = ""
	h.setBusy(false)
}

func (h *HoldToConfirm) cancel(now float64) bool {
	if !h.active {
		return false
	}
	h.active, h.fired, h.progress = false, false, 0
	h.key = ""
	h.cancelled, h.canceledAt = true, now
	h.setBusy(false)
	if h.props.OnCancel != nil {
		h.props.OnCancel()
	}
	return true
}

func (h *HoldToConfirm) setBusy(busy bool) {
	if h.root != nil && h.root.Accessibility != nil {
		h.root.Accessibility.Busy = busy
	}
}

func (h *HoldToConfirm) pointer(event PointerEvent) bool {
	switch event.Phase {
	case PointerPress:
		if !h.active {
			if h.fired {
				h.reset()
			}
			h.start(h.now())
		}
		return true
	case PointerMove:
		if h.active && !event.Bounds.Contains(event.X, event.Y) {
			h.cancel(h.now())
		}
		return true
	case PointerRelease:
		if h.active {
			h.cancel(h.now())
		} else if h.fired {
			h.reset()
		}
		return true
	case PointerCancel:
		h.cancel(h.now())
		h.reset()
		return true
	}
	return false
}

func (h *HoldToConfirm) keyDown(key Key, mods Modifiers) bool {
	if key != KeyEnter && key != KeySpace {
		return false
	}
	if mods != (Modifiers{}) {
		return true
	}
	if h.active {
		return true
	}
	if h.fired {
		if h.key == key {
			return true // a repeated key-down from the completed hold
		}
		h.reset()
	}
	h.key = key
	h.start(h.now())
	return true
}

func (h *HoldToConfirm) keyUp(key Key, _ Modifiers) bool {
	if key == "" || key != h.key {
		return false
	}
	if h.active {
		h.cancel(h.now())
		return true
	}
	if h.fired {
		h.reset()
		return true
	}
	h.key = ""
	return false
}

func (h *HoldToConfirm) event(event Event) {
	switch event.Type {
	case Click:
		// Assistive activation has no press/release pair. Start a normal hold so
		// the same duration still applies, then let Step complete it.
		if !h.active && !h.fired {
			h.start(h.now())
		}
	case Blur:
		if h.active {
			h.cancel(h.now())
		} else if h.fired {
			h.reset()
		}
	}
}

func (h *HoldToConfirm) step(u *UI, w *Widget) bool {
	h.ui = u
	changed := h.reduced != u.ReducedMotion
	h.reduced = u.ReducedMotion
	if h.active {
		if !u.Visible(w.ID) || !u.Enabled(w.ID) {
			if h.cancel(u.AnimationTime) {
				changed = true
			}
		} else {
			progress := math.Min(1, math.Max(0, (u.AnimationTime-h.started)/h.seconds))
			if progress != h.progress {
				h.progress = progress
				changed = true
			}
			if progress >= 1 {
				h.active, h.fired, h.progress = false, true, 1
				h.setBusy(false)
				changed = true
				if h.props.OnConfirm != nil {
					h.props.OnConfirm()
				}
			}
		}
	}
	if h.cancelled && u.AnimationTime-h.canceledAt >= holdToConfirmCancelFeedback.Seconds() {
		h.cancelled = false
		changed = true
	}
	return changed
}

func (h *HoldToConfirm) displayProgress() float64 {
	progress := math.Min(1, math.Max(0, h.progress))
	if h.reduced {
		progress = math.Floor(progress*8) / 8
	}
	return progress
}

func (h *HoldToConfirm) paint(r *Renderer, w *Widget, state ControlState) bool {
	r.WithOpacity(state.DisabledOpacity(.45), func() {
		r.paintButtonBody(w, state)

		_, foreground := actionInk(r.Theme, w.Variant)
		bounds := w.Bounds
		progress := h.displayProgress()
		if progress > 0 {
			background, _ := actionInk(r.Theme, w.Variant)
			fill := mixInk(background, RGB(0xffffff), .28)
			if background.A == 0 {
				ink := r.Theme.Primary
				if w.Variant == Destructive {
					ink = r.Theme.Destructive
				}
				fill = mixInk(background, ink, .55)
				fill.A = max(fill.A, 120)
			}
			inner := bounds.Inset(1)
			r.Fill(Rect{X: inner.X, Y: inner.Y, W: inner.W * progress, H: inner.H}, max(0, r.controlRadius()-1), fill)
		}
		if h.cancelled {
			edge := r.Theme.Destructive
			if w.Variant == Destructive {
				edge = mixInk(edge, r.Theme.DestructiveForeground, .5)
			}
			r.Border(bounds.Inset(1), max(0, r.controlRadius()-1), 2, edge)
		}

		label := w.Text
		switch {
		case h.cancelled:
			label = "Cancelled"
		case h.fired:
			label = "Confirmed"
		case h.active:
			label = fmt.Sprintf("%s · %d%%", w.Text, int(math.Round(progress*100)))
		}
		label = fitText(r, label, max(0, bounds.W-16), 13, 500)
		r.Text(bounds, label, 13, 500, foreground, true)
	})
	return true
}
