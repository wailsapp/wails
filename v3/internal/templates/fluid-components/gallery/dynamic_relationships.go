package gallery

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// The spring only presents a relationship; changes to the underlying values
// and keyboard focus are immediate, including while a transition is running.
type dynamicRelationshipMotion struct {
	value  *animations.SpringValue
	target float64
}

func newDynamicRelationshipMotion() *dynamicRelationshipMotion {
	return &dynamicRelationshipMotion{value: animations.NewSpringValue(0, animations.SpringSnappy())}
}

func (m *dynamicRelationshipMotion) set(target, now float64, reduced bool) {
	m.target = target
	if reduced {
		m.value = animations.NewSpringValue(target, animations.SpringSnappy())
	} else {
		m.value.Set(target, now)
	}
}

func (m *dynamicRelationshipMotion) step(now float64, reduced bool) bool {
	if reduced && !m.value.Settled() {
		m.value = animations.NewSpringValue(m.target, animations.SpringSnappy())
		return true
	}
	return m.value.Step(now)
}

func (m *dynamicRelationshipMotion) amount() float64 { return max(0, min(1, m.value.Value().Get())) }

func dynamicLinkedExample(d *Demo) dynamicExample {
	const limit = 8192.0
	width, height, ratio := 1280.0, 720.0, 1280.0/720.0
	locked := false
	motion := newDynamicRelationshipMotion()
	w := fluidui.NewInput(fluidui.InputProps{Value: "1280"}).ID("dynamic-linked-width")
	h := fluidui.NewInput(fluidui.InputProps{Value: "720"}).ID("dynamic-linked-height")
	help := studioText("dynamic-linked-status", "Dimensions are independent", 11, 400, true)
	format := func(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }
	refresh := func() {
		help.Widget.Text = "Dimensions are independent"
		if locked {
			help.Widget.Text = fmt.Sprintf("Ratio %.3g : 1 · linked", ratio)
		}
	}
	update := func(field, other *fluidui.Widget, horizontal, commit bool) {
		value, err := strconv.ParseFloat(strings.TrimSpace(field.Text), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
			field.Invalid = true
			help.Widget.Text = "Enter a positive number"
			return
		}
		low, high := 1.0, limit
		if locked {
			if horizontal {
				low, high = max(low, ratio), min(high, limit*ratio)
			} else {
				low, high = max(low, 1/ratio), min(high, limit/ratio)
			}
		}
		bounded := max(low, min(high, value))
		if !commit && bounded != value {
			field.Invalid = true
			help.Widget.Text = fmt.Sprintf("Allowed range %.3g–%.3g px", low, high)
			return
		}
		field.Invalid = false
		if horizontal {
			width = bounded
			if locked {
				height = width / ratio
			}
		} else {
			height = bounded
			if locked {
				width = height * ratio
			}
		}
		if locked {
			other.Invalid = false
			if horizontal {
				other.Text = format(height)
			} else {
				other.Text = format(width)
			}
		}
		// Leave valid text and its caret untouched while typing. Enter or blur
		// commits the normalised value and applies bounds to a finite number.
		if commit {
			field.Text = format(bounded)
		}
		refresh()
	}
	bind := func(field, other *fluidui.Widget, horizontal bool) {
		field.OnEvent = func(event fluidui.Event) {
			switch event.Type {
			case fluidui.Change:
				update(field, other, horizontal, false)
			case fluidui.Commit, fluidui.Blur:
				update(field, other, horizontal, true)
			}
		}
	}
	bind(w.Widget, h.Widget, true)
	bind(h.Widget, w.Widget, false)
	var lock fluidui.Element
	lock = fluidui.NewSwitch(fluidui.SwitchProps{OnChange: func(next bool) {
		if next && (w.Widget.Invalid || h.Widget.Invalid) {
			lock.Widget.Checked = false
			help.Widget.Text = "Correct the dimensions before linking"
			invalid := w.Widget
			if h.Widget.Invalid {
				invalid = h.Widget
			}
			_ = d.UI.Focus(invalid.ID)
			return
		}
		if next {
			// Capture the actual valid pair, not a fixed preset or a rounded label.
			ratio = width / height
			w.Widget.Text, h.Widget.Text = format(width), format(height)
			w.Widget.Invalid, h.Widget.Invalid = false, false
		}
		locked = next
		target := 0.0
		if next {
			target = 1
		}
		motion.set(target, d.UI.AnimationTime, d.UI.ReducedMotion)
		refresh()
	}}).ID("dynamic-linked-lock")
	fields := fluidui.NewFlex(fluidui.FlexStyle{Gap: 16},
		studyField("dynamic-linked-width-field", "Width · px", w).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)}),
		studyField("dynamic-linked-height-field", "Height · px", h).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)})).ID("dynamic-linked-fields")
	fields.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		amount := motion.amount()
		joined := fluidui.Rect{X: b.X - 4, Y: b.Y + b.H - 36, W: b.W + 8, H: 40}
		if d.dynamicLights {
			dynamicGlow(r, joined, r.Theme.Primary, 8, amount*.75)
		}
		r.WithOpacity(amount*.55, func() {
			r.Border(joined, 8, 1, r.Theme.Primary)
			r.Fill(fluidui.Rect{X: b.X + b.W/2 - 8, Y: joined.Y + 19, W: 16, H: 2}, 1, r.Theme.Primary)
		})
	}
	preview := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(54), NoShrink: true}).ID("dynamic-linked-preview")
	preview.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 6, r.Theme.Background)
		fit := min((b.W*.38)/width, (b.H-16)/height)
		box := fluidui.Rect{X: b.X + 12, Y: b.Y + (b.H-height*fit)/2, W: max(1, width*fit), H: max(1, height*fit)}
		r.Fill(box, 2, r.Theme.Accent)
		r.Border(box, 2, 1, r.Theme.Primary)
		r.Text(fluidui.Rect{X: b.X + b.W*.46, Y: b.Y, W: b.W*.54 - 8, H: b.H}, fmt.Sprintf("%g × %g px", math.Round(width*100)/100, math.Round(height*100)/100), 11, 400, r.Theme.MutedForeground, false)
	}
	section := dynamicSection("dynamic-linked", "Linked dimensions", "Keep proportions while resizing", fields,
		dynamicOption("dynamic-linked-option", "Lock aspect ratio", lock).WithFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(30), NoShrink: true, Margin: fluidui.Edges{Top: 4}}), preview, help)
	return dynamicExample{element: section, tick: func(now float64) bool { return motion.step(now, d.UI.ReducedMotion) }, pending: func() bool { return !motion.value.Settled() }}
}

func dynamicEditorExample(d *Demo) dynamicExample {
	motion := newDynamicRelationshipMotion()
	name := fluidui.NewInput(fluidui.InputProps{Value: "Brand guidelines"}).ID("dynamic-editor-name")
	collection := fluidui.NewInput(fluidui.InputProps{Value: "Design system"}).ID("dynamic-editor-collection")
	notes := fluidui.NewInput(fluidui.InputProps{Value: "Revision 03 · Ready for review"}).ID("dynamic-editor-notes")
	fields := []*fluidui.Widget{name.Widget, collection.Widget, notes.Widget}
	saved := []string{name.Widget.Text, collection.Widget.Text, notes.Widget.Text}
	var row fluidui.Element
	savedDescription := func() string { return "Record title: " + saved[0] + ". Collection: " + saved[1] + "." }
	editing := false
	hint := studioText("dynamic-editor-status", "Saved record · select Edit to update", 11, 400, true)
	for _, field := range fields {
		field.Inert = true
		// The frame fades in for editing. It is the skin's own, drawn faded.
		field.PaintFrame = func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
			amount := motion.amount()
			if state.Focused || state.Invalid {
				amount = 1
			}
			// A frame faded out entirely is not drawn, and counts as painted.
			painted := true
			r.WithOpacity(amount, func() {
				skin := d.UI.Skin()
				painted = skin != nil && skin.PaintFrame(r, w, state)
			})
			return painted
		}
		field.OnEvent = func(event fluidui.Event) {
			if event.Type == fluidui.Change && editing {
				field.Invalid = field != notes.Widget && strings.TrimSpace(field.Text) == ""
				hint.Widget.Text = "Unsaved changes"
			}
		}
	}
	edit := fluidui.Button("Edit").ID("dynamic-editor-edit").Variant(fluidui.Outline)
	cancel := fluidui.Button("Cancel").ID("dynamic-editor-cancel").Variant(fluidui.Outline)
	save := fluidui.Button("Save").ID("dynamic-editor-save")
	cancel.Widget.Hidden, save.Widget.Hidden = true, true
	details := fluidui.NewCollapsible(fluidui.CollapsibleProps{},
		fluidui.NewCollapsibleContent(studyField("dynamic-editor-notes-field", "Notes", notes)).ID("dynamic-editor-detail-content")).ID("dynamic-editor-details")
	unfold := &fluidui.Transition{Duration: .2, Easing: fluidui.EaseInOut}
	details.Children[0].Widget.LayoutTransition = unfold
	finish := func(commit bool) {
		if !editing {
			return
		}
		if commit {
			for _, field := range fields[:2] {
				if strings.TrimSpace(field.Text) == "" {
					field.Invalid = true
					hint.Widget.Text = "Title and collection are required"
					_ = d.UI.Focus(field.ID)
					return
				}
			}
		}
		// Restore focus before hiding or deactivating any current editor/action.
		edit.Widget.Hidden = false
		_ = d.UI.Focus(edit.Widget.ID)
		for i, field := range fields {
			if commit {
				saved[i] = strings.TrimSpace(field.Text)
			}
			field.Text, field.Invalid, field.Inert = saved[i], false, true
		}
		editing = false
		row.Widget.Accessibility.Description = savedDescription()
		cancel.Widget.Hidden, save.Widget.Hidden = true, true
		_ = d.UI.SetCollapsibleOpen(details.Widget.ID, false)
		motion.set(0, d.UI.AnimationTime, d.UI.ReducedMotion)
		hint.Widget.Text = "Changes cancelled · saved values restored"
		if commit {
			hint.Widget.Text = "Changes saved"
		}
	}
	edit.Widget.OnEvent = func(event fluidui.Event) {
		if event.Type != fluidui.Click || editing {
			return
		}
		editing = true
		row.Widget.Accessibility.Description = ""
		for _, field := range fields {
			field.Inert = false
		}
		cancel.Widget.Hidden, save.Widget.Hidden = false, false
		_ = d.UI.SetCollapsibleOpen(details.Widget.ID, true)
		_ = d.UI.Focus(name.Widget.ID)
		edit.Widget.Hidden = true
		motion.set(1, d.UI.AnimationTime, d.UI.ReducedMotion)
		hint.Widget.Text = "Editing record · values stay in place"
	}
	cancel = cancel.OnClick(func() { finish(false) })
	save = save.OnClick(func() { finish(true) })
	row = fluidui.NewFlex(fluidui.FlexStyle{Gap: 12},
		studyField("dynamic-editor-name-field", "Record title", name).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)}),
		studyField("dynamic-editor-collection-field", "Collection", collection).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)})).ID("dynamic-editor-fields")
	// Inert inputs deliberately leave the accessibility tree while viewing.
	// Their visible saved values remain readable through this static group.
	recordLabel := "Saved record"
	row.Widget.Accessibility = &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Label: &recordLabel, Description: savedDescription()}
	row.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		if d.dynamicLights {
			dynamicGlow(r, fluidui.Rect{X: b.X, Y: b.Y + b.H - 32, W: b.W, H: 32}, r.Theme.Primary, 8, motion.amount()*.5)
		}
	}
	actions := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Justify: fluidui.JustifyEnd, Height: fluidui.Px(32), NoShrink: true}, edit, cancel, save).ID("dynamic-editor-actions")
	actions.Widget.LayoutTransition = unfold
	section := dynamicSection("dynamic-editor", "Inline record", "Edit without losing your place", row, details, actions, hint)
	section.Widget.LayoutTransition = unfold
	return dynamicExample{element: section, tick: func(now float64) bool { return motion.step(now, d.UI.ReducedMotion) }, pending: func() bool { return !motion.value.Settled() }}
}
