package fluiduidemo

import (
	"fmt"
	"math"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

const dynamicOperationDuration = 3.6

type dynamicOperation struct {
	phase                            string
	now, started, resultAt, progress float64
	previews                         []string
	revealed                         bool
	shape                            *animations.SpringValue
	action, cancel, reset, caption   *fluidui.Widget
}

func dynamicOperationExample(d *Demo) dynamicExample {
	operation := &dynamicOperation{phase: "idle", shape: animations.NewSpringValue(0, animations.SpringStiff())}
	action := fluidui.NewButton("Prepare preview", fluidui.ButtonProps{OnClick: func() { operation.advanceClock(d.UI.AnimationTime); operation.activate(d.UI.ReducedMotion) }}).ID("dynamic-operation-action")
	operation.action = action.Widget
	action.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		operation.paint(r, w, state, d.dynamicLights)
		return true
	}
	action = action.WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(64), MinWidth: fluidui.Px(180), Height: fluidui.Px(48), NoShrink: true})
	cancel := fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		operation.advanceClock(d.UI.AnimationTime)
		operation.cancelJob(d.UI.ReducedMotion)
		_ = d.UI.Focus(operation.action.ID)
	}}).ID("dynamic-operation-cancel")
	reset := fluidui.NewButton("Reset", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { operation.advanceClock(d.UI.AnimationTime); operation.resetJob(d.UI.ReducedMotion) }}).ID("dynamic-operation-reset")
	caption := fluidui.Text("Local sample job · no files written").ID("dynamic-operation-caption").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	operation.cancel, operation.reset, operation.caption = cancel.Widget, reset.Widget, caption.Widget
	operation.sync()
	controls := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter}, cancel, reset).ID("dynamic-operation-controls")
	presentedHeight := 0.0
	return dynamicExample{
		element: dynamicSection("dynamic-operation", "Action → operation → result", "One control, three states", action, controls, caption).WithHeight(fluidui.Px(280)),
		tick: func(now float64) bool {
			changed := operation.tick(now, d.UI.ReducedMotion)
			if operation.phase != "running" && d.UI.Focused() == operation.cancel.ID {
				_ = d.UI.Focus(operation.action.ID)
				changed = true
			}
			// Re-reveal the retained action as its actual laid-out body grows inside
			// a short scroll viewport. FocusWidget preserves focus and emits no second
			// Focus event for an already-focused native control.
			if d.UI.Focused() == operation.action.ID && operation.action.Bounds.H != presentedHeight {
				d.UI.FocusWidget(operation.action.ID)
				presentedHeight = operation.action.Bounds.H
				changed = true
			}
			return changed
		},
		pending: func() bool { return operation.phase == "running" || !operation.shape.Settled() },
	}
}

func (o *dynamicOperation) activate(reduced bool) {
	switch o.phase {
	case "idle", "cancelled":
		o.phase = "running"
		o.started = o.now
		o.progress = 0
		o.previews = nil
		o.revealed = false
		o.target(1, reduced)
		o.sync()
	case "done":
		// A release/double-click which straddles completion must not show a result
		// accidentally. Only a later intentional activation can reveal the previews.
		if o.now-o.resultAt < .4 || o.revealed {
			return
		}
		o.revealed = true
		o.target(3, reduced)
		o.sync()
	}
}

func (o *dynamicOperation) cancelJob(reduced bool) {
	if o.phase != "running" {
		return
	}
	o.phase = "cancelled"
	o.progress = 0
	o.previews = nil
	o.target(0, reduced)
	o.sync()
}

func (o *dynamicOperation) resetJob(reduced bool) {
	if o.phase == "running" {
		return
	}
	o.phase = "idle"
	o.progress = 0
	o.previews = nil
	o.revealed = false
	o.target(0, reduced)
	o.sync()
}

func (o *dynamicOperation) target(value float64, reduced bool) {
	if reduced {
		o.shape = animations.NewSpringValue(value, animations.SpringStiff())
	} else {
		o.shape.Set(value, o.now)
	}
	o.applyShape()
}

func (o *dynamicOperation) tick(now float64, reduced bool) bool {
	if math.IsNaN(now) || math.IsInf(now, 0) || now < o.now {
		return false
	}
	o.now = now
	changed := false
	if reduced && !o.shape.Settled() {
		target := 0.0
		if o.phase == "running" {
			target = 1
		}
		if o.phase == "done" {
			target = 2
		}
		if o.revealed {
			target = 3
		}
		o.target(target, true)
		changed = true
	}
	if o.phase == "running" {
		progress := min(1, max(0, (now-o.started)/dynamicOperationDuration))
		if progress != o.progress {
			o.progress = progress
			changed = true
		}
		if progress == 1 {
			o.phase = "done"
			o.resultAt = now
			o.previews = []string{"cover-preview.png", "detail-preview.png", "thumbnail-preview.png"}
			o.target(2, reduced)
			changed = true
		}
	}
	if o.shape.Step(now) {
		o.applyShape()
		changed = true
	}
	if changed {
		o.sync()
	}
	return changed
}

func (o *dynamicOperation) applyShape() {
	if o.action == nil || o.action.Flex == nil {
		return
	}
	shape := max(0, min(3, o.shape.Value().Get()))
	o.action.Flex.Width = fluidui.Percent(64 + 36*min(1, shape))
	o.action.Flex.Height = fluidui.Px(48 + 36*min(1, shape) + 16*max(0, shape-1))
}

func (o *dynamicOperation) sync() {
	switch o.phase {
	case "running":
		o.action.Text = fmt.Sprintf("Preparing sample %d of 3", min(3, int(o.progress*3)+1))
	case "done":
		o.action.Text = "Show result"
		if o.revealed {
			o.action.Text = "Three previews ready"
		}
	case "cancelled":
		o.action.Text = "Prepare again"
	default:
		o.action.Text = "Prepare preview"
	}
	if o.action.Accessibility == nil {
		o.action.Accessibility = &fluidui.AccessibilityOptions{}
	}
	o.action.Accessibility.Busy = o.phase == "running"
	description := "Local sample job prepares three preview names in memory. No files are written."
	if o.phase == "running" {
		description = fmt.Sprintf("Local sample preparation, %.0f percent complete. Cancel is available.", o.progress*100)
	}
	if o.phase == "done" {
		description = "Three sample previews prepared in memory. Activate to show their names; Reset clears them."
	}
	if o.revealed {
		description = "Prepared previews: " + strings.Join(o.previews, ", ") + ". Reset clears them."
	}
	if o.phase == "cancelled" {
		description = "Cancelled. Partial previews discarded; activate to prepare again."
	}
	o.action.Accessibility.Description = description
	o.cancel.Disabled = o.phase != "running"
	o.reset.Disabled = o.phase == "running"
	o.caption.Text = "Local sample job · no files written"
	if o.phase == "cancelled" {
		o.caption.Text = "Cancelled · previews discarded"
	}
	if o.phase == "done" {
		o.caption.Text = "Complete · Reset clears the previews"
	}
}

func (o *dynamicOperation) paint(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState, lights bool) {
	b := w.Bounds
	amount := max(0, min(1, o.shape.Value().Get()))
	radius := 24 - 16*amount
	accent := r.Theme.Primary
	if o.phase == "done" {
		accent = fluidui.RGB(0x398779)
	}
	background := mixTone(r.Theme.Card, accent, .08)
	if state.Hovered {
		background = mixTone(background, accent, .05)
	}
	if state.Pressed {
		background = mixTone(background, accent, .1)
	}
	// Light belongs behind the opaque body, including its antialiased rim.
	if lights && o.phase != "idle" && o.phase != "cancelled" {
		dynamicGlow(r, b, accent, radius, .18)
	}
	r.Fill(b, radius, background)
	r.Border(b, radius, 1, mixTone(r.Theme.Border, accent, .32))
	if state.Focused {
		r.Border(b.Inset(3), max(0, radius-3), 1, r.Theme.Ring)
	}
	if amount < .3 {
		r.Text(b, w.Text, 13, 600, r.Theme.Foreground, true)
		return
	}
	header := fluidui.Rect{X: b.X + 16, Y: b.Y + 10, W: max(0, b.W-32), H: 24}
	r.Text(header, w.Text, 13, 600, r.Theme.Foreground, false)
	if o.phase == "running" {
		track := fluidui.Rect{X: b.X + 16, Y: b.Y + 43, W: max(0, b.W-32), H: 5}
		r.Fill(track, 2, r.Theme.Border)
		track.W *= o.progress
		r.Fill(track, 2, accent)
		r.Text(fluidui.Rect{X: b.X + 16, Y: b.Y + 53, W: max(0, b.W-32), H: 20}, fmt.Sprintf("Local preview job · %.0f%%", o.progress*100), 11, 400, r.Theme.MutedForeground, false)
	} else if o.phase == "done" {
		text := "3 previews ready · click to inspect"
		if o.revealed {
			for i, name := range o.previews {
				r.Text(fluidui.Rect{X: b.X + 16, Y: b.Y + 40 + float64(i)*21, W: max(0, b.W-32), H: 20}, name, 11, 400, r.Theme.Foreground, false)
			}
		} else {
			r.Text(fluidui.Rect{X: b.X + 16, Y: b.Y + 43, W: max(0, b.W-32), H: 28}, text, 11, 400, r.Theme.MutedForeground, false)
		}
	}
}

// The host may sleep while an example is idle; input still arrives with the
// current UI clock. Starting from the last animated frame would finish a new
// job immediately after a long idle interval.
func (o *dynamicOperation) advanceClock(now float64) {
	if !math.IsNaN(now) && !math.IsInf(now, 0) && now > o.now {
		o.now = now
	}
}
