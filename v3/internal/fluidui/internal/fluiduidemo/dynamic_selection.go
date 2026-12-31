package fluiduidemo

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// The selection stays a set of ordinary checkboxes. Only their surrounding
// surfaces join; neither keyboard order nor the positions of the rows change.
type dynamicSelection struct {
	demo                         *Demo
	now, replacement, adjustment float64
	values                       []float64
	checks, labels               []*fluidui.Widget
	motions                      []*animations.SpringValue
	targets                      []float64
	count, summary, result       *fluidui.Widget
	setInput, adjustInput        *fluidui.Widget
	setField, adjustField        *fluidui.Widget
	setNumber, adjustNumber      *fluidui.NumberInput
	setButton, adjustButton      *fluidui.Widget
}

func dynamicSelectionExample(d *Demo) dynamicExample {
	s := &dynamicSelection{demo: d, replacement: 60, adjustment: 10, values: []float64{25, 40, 70, 90, 50}}
	element := s.build()
	return dynamicExample{element: element, tick: s.tick, pending: s.pending}
}

func (s *dynamicSelection) build() fluidui.Element {
	count := studioText("dynamic-selection-count", "", 13, 600, false)
	s.count = count.Widget
	presets := []fluidui.Element{}
	for _, preset := range []struct {
		id, label string
		indices   []int
	}{{"single", "Single", []int{2}}, {"adjacent", "Adjacent", []int{1, 2, 3}}, {"separate", "Separate", []int{0, 2, 4}}} {
		presets = append(presets, fluidui.NewButton(preset.label, fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			for i, check := range s.checks {
				check.Checked = false
				for _, selected := range preset.indices {
					check.Checked = check.Checked || i == selected
				}
			}
			s.refresh()
		}}).ID("dynamic-selection-"+preset.id))
	}
	rows := []fluidui.Element{}
	for i, name := range []string{"Canvas", "Landscape", "Highlights", "Type", "Guides"} {
		id := fmt.Sprintf("dynamic-selection-%d", i)
		check := fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: i >= 1 && i <= 3, OnChange: func(bool) { s.refresh() }}).ID(id + "-check")
		label := "Select " + name
		check.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
		value := studioText(id+"-value", "", 12, 500, true).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(42), Height: fluidui.Px(20), NoShrink: true})
		row := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(40), NoShrink: true, Padding: fluidui.Edges{Left: 12, Right: 12}, Gap: 10, AlignItems: fluidui.AlignCenter},
			check, studioText(id+"-name", name, 13, 400, false).For(check.Widget.ID).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(20)}), value).ID(id + "-row")
		row.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { s.paintRow(r, b, i) }
		s.checks, s.labels = append(s.checks, check.Widget), append(s.labels, value.Widget)
		rows = append(rows, row)
	}
	for i := range 2*len(s.checks) - 1 {
		target := s.motionTarget(i)
		s.targets = append(s.targets, target)
		s.motions = append(s.motions, animations.NewSpringValue(target, animations.SpringSnappy()))
	}
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Height: fluidui.Px(200), NoShrink: true}, rows...).ID("dynamic-selection-list")
	left := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(320), MinWidth: fluidui.Px(260), Grow: 1, Gap: 8},
		count, fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, Wrap: fluidui.Wrap}, presets...).ID("dynamic-selection-presets"), list,
		studioText("dynamic-selection-persistence", "Joined selection · individual layers stay in place", 11, 400, true)).ID("dynamic-selection-layers")
	inspector := s.inspector()
	s.refresh()
	return dynamicSection("dynamic-selection", "Selection → shared values", "Select layers to connect their surfaces and edit them together.",
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 28, AlignItems: fluidui.AlignStart}, left, inspector).ID("dynamic-selection-columns"))
}

func (s *dynamicSelection) inspector() fluidui.Element {
	summary := studioText("dynamic-selection-summary", "", 20, 500, false)
	s.summary = summary.Widget
	distribution := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true}).ID("dynamic-selection-distribution")
	distribution.Widget.Paint = s.paintDistribution
	set := numberField("dynamic-selection-set-value", s.replacement, 0, 100, 5, func(value float64) { s.replacement = value }).Into(&s.setNumber)
	adjust := numberField("dynamic-selection-adjust-value", s.adjustment, -100, 100, 5, func(value float64) { s.adjustment = value }).Into(&s.adjustNumber)
	s.setField, s.adjustField = set.Children[0].Widget, adjust.Children[0].Widget
	for _, entry := range []struct {
		field *fluidui.Widget
		label string
	}{{s.setField, "Replacement opacity percentage"}, {s.adjustField, "Opacity adjustment in percentage points"}} {
		entry.field.Accessibility = &fluidui.AccessibilityOptions{Label: &entry.label}
	}
	set.Widget.Accessibility = &fluidui.AccessibilityOptions{Description: "Replacement opacity percentage for all selected layers"}
	adjust.Widget.Accessibility = &fluidui.AccessibilityOptions{Description: "Change in percentage points; every selected layer moves by the same amount"}
	setButton := fluidui.NewButton("Set all", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: s.setAll}).ID("dynamic-selection-set-all")
	adjustButton := fluidui.NewButton("Adjust together", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: s.adjustTogether}).ID("dynamic-selection-adjust-together")
	s.setInput, s.adjustInput, s.setButton, s.adjustButton = set.Widget, adjust.Widget, setButton.Widget, adjustButton.Widget
	result := studioText("dynamic-selection-result", "Values remain independent until you apply an action.", 11, 400, true)
	s.result = result.Widget
	actionRow := func(id string, field, button fluidui.Element) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			field.WithFlex(fluidui.FlexStyle{Width: fluidui.Px(112), Height: fluidui.Px(32), NoShrink: true}), button.WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(140), Height: fluidui.Px(32)})).ID(id)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Basis: fluidui.Px(300), MinWidth: fluidui.Px(260), Grow: 1, Gap: 8},
		studioText("dynamic-selection-property", "OPACITY · 0–100%", 11, 600, true), summary, distribution,
		studioText("dynamic-selection-replace-label", "Replace values", 12, 500, false).For("dynamic-selection-set-value::input"),
		actionRow("dynamic-selection-set-row", set, setButton),
		studioText("dynamic-selection-set-hint", "Give every selected layer the same opacity.", 11, 400, true),
		studioText("dynamic-selection-adjust-label", "Adjust by percentage points", 12, 500, false).For("dynamic-selection-adjust-value::input"),
		actionRow("dynamic-selection-adjust-row", adjust, adjustButton),
		studioText("dynamic-selection-adjust-hint", "Keep offsets; stop together at either limit.", 11, 400, true), result).ID("dynamic-selection-inspector")
}

func (s *dynamicSelection) selectedRange() (count int, low, high float64) {
	low, high = 100, 0
	for i, check := range s.checks {
		if check.Checked {
			count++
			low, high = min(low, s.values[i]), max(high, s.values[i])
		}
	}
	return
}

func (s *dynamicSelection) refresh() {
	// A sleeping host may not have ticked since the last interaction.
	s.now = max(s.now, s.demo.UI.AnimationTime)
	count, low, high := s.selectedRange()
	s.count.Text = fmt.Sprintf("%d of %d layers selected", count, len(s.checks))
	s.summary.Text = "No layers selected"
	if count > 0 {
		s.summary.Text = fmt.Sprintf("Shared · %g%%", low)
		if low != high {
			s.summary.Text = fmt.Sprintf("Mixed · %g–%g%%", low, high)
		}
	}
	for i, label := range s.labels {
		label.Text = fmt.Sprintf("%g%%", s.values[i])
	}
	for _, widget := range []*fluidui.Widget{s.setInput, s.adjustInput, s.setButton, s.adjustButton} {
		widget.Disabled = count == 0
	}
	for i := range s.motions {
		target := s.motionTarget(i)
		if target != s.targets[i] {
			s.targets[i] = target
			if s.demo.UI.ReducedMotion {
				s.motions[i] = animations.NewSpringValue(target, animations.SpringSnappy())
			} else {
				s.motions[i].Set(target, s.now)
			}
		}
	}
}

func (s *dynamicSelection) setAll() {
	count, _, _ := s.selectedRange()
	if count == 0 {
		return
	}
	// Accessibility activation can invoke the action without blurring the
	// field, so commit what was typed, as Enter does.
	if !s.setNumber.Commit() {
		s.result.Text = "Enter a valid replacement opacity."
		return
	}
	for i, check := range s.checks {
		if check.Checked {
			s.values[i] = max(0, min(100, s.replacement))
		}
	}
	s.refresh()
	s.result.Text = fmt.Sprintf("Set %d layers to %g%%.", count, s.replacement)
}

func (s *dynamicSelection) adjustTogether() {
	count, low, high := s.selectedRange()
	if count == 0 {
		return
	}
	if !s.adjustNumber.Commit() {
		s.result.Text = "Enter a valid adjustment in percentage points."
		return
	}
	// Clamp the common delta, rather than each result: differences survive even
	// when one member reaches a boundary before the others.
	delta := max(-low, min(100-high, s.adjustment))
	for i, check := range s.checks {
		if check.Checked {
			s.values[i] += delta
		}
	}
	s.refresh()
	s.result.Text = fmt.Sprintf("Adjusted %d layers by %+g points.", count, delta)
	if delta != s.adjustment {
		s.result.Text = fmt.Sprintf("Applied %+g points · stopped together at the limit.", delta)
	}
}

func (s *dynamicSelection) motionTarget(index int) float64 {
	selected := false
	if index < len(s.checks) {
		selected = s.checks[index].Checked
	} else {
		i := index - len(s.checks)
		selected = s.checks[i].Checked && s.checks[i+1].Checked
	}
	if selected {
		return 1
	}
	return 0
}

func (s *dynamicSelection) tick(now float64) bool {
	if math.IsNaN(now) || math.IsInf(now, 0) || now < s.now {
		return false
	}
	s.now = now
	changed := false
	for i, motion := range s.motions {
		if s.demo.UI.ReducedMotion && !motion.Settled() {
			s.motions[i] = animations.NewSpringValue(s.targets[i], animations.SpringSnappy())
			changed = true
		} else if motion.Step(now) {
			changed = true
		}
	}
	return changed
}

func (s *dynamicSelection) pending() bool {
	for _, motion := range s.motions {
		if !motion.Settled() {
			return true
		}
	}
	return false
}

func (s *dynamicSelection) paintRow(r *fluidui.Renderer, b fluidui.Rect, index int) {
	amount := max(0, min(1, s.motions[index].Value().Get()))
	if amount == 0 {
		return
	}
	top, bottom := 0., 0.
	if index > 0 {
		top = max(0, min(1, s.motions[len(s.checks)+index-1].Value().Get())) * 10
	}
	if index+1 < len(s.checks) {
		bottom = max(0, min(1, s.motions[len(s.checks)+index].Value().Get())) * 10
	}
	shape := fluidui.Rect{X: b.X + 1, Y: b.Y + 2 - top, W: b.W - 2, H: b.H - 4 + top + bottom}
	r.Clip(b, 0, func() {
		r.WithOpacity(amount, func() {
			if s.demo.dynamicLights {
				dynamicGlow(r, shape, r.Theme.Primary, 8, .25)
			}
			r.Fill(shape, 8, mixTone(r.Theme.Card, r.Theme.Primary, .09))
			r.Border(shape, 8, 1, mixTone(r.Theme.Border, r.Theme.Primary, .38))
		})
	})
}

func (s *dynamicSelection) paintDistribution(r *fluidui.Renderer, b fluidui.Rect) {
	track := fluidui.Rect{X: b.X + 5, Y: b.Y + b.H/2 - 1, W: max(0, b.W-10), H: 2}
	r.Fill(track, 1, r.Theme.Border)
	count, low, high := s.selectedRange()
	if count == 0 {
		return
	}
	r.Fill(fluidui.Rect{X: track.X + track.W*low/100, Y: track.Y, W: track.W * (high - low) / 100, H: 2}, 1, r.Theme.Primary)
	for i, check := range s.checks {
		if check.Checked {
			mark := fluidui.Rect{X: track.X + track.W*s.values[i]/100 - 4, Y: track.Y - 3, W: 8, H: 8}
			r.Fill(mark, 4, r.Theme.Primary)
			r.Border(mark, 4, 1, r.Theme.Card)
		}
	}
}
