package fluiduidemo

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// A row becomes a membership chip in the group. Its checkbox and label keep
// their identity; the individual value editors yield to real shared controls.
type controlMorph struct {
	demo                                                       *Demo
	id                                                         string
	stage, group, groupControls, groupHeading, summary, result *fluidui.Widget
	shared, lock                                               *fluidui.Widget
	rows, checks, editors, sliders, locks, values              []*fluidui.Widget
	width                                                      float64
	dark                                                       bool
	grouped                                                    bool
}

func controlMorphExample(d *Demo, id string) fluidui.Element {
	s := &controlMorph{demo: d, id: id, dark: d.Dark}
	group := s.buildGroup()
	children := []fluidui.Element{group}
	for i, name := range []string{"Sky", "Portrait", "Type"} {
		children = append(children, s.buildRow(i, name, []float64{42, 68, 84}[i]))
	}
	stage := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true, MinWidth: fluidui.Px(0)}, children...).ID(id + "-stage")
	s.stage = stage.Widget
	stage.Widget.OnStep = func(app *fluidui.UI, _ *fluidui.Widget) bool {
		width := s.stage.Bounds.W
		if width <= 0 || app.Viewport.W <= 0 {
			return false
		}
		if width == s.width && s.dark == d.Dark {
			return false
		}
		// Separate rows already resize through their percentage widths. No
		// morph target changes, so retain the current transition and edited
		// properties instead of recapturing and relaying out the whole gallery.
		if s.width > 0 && s.dark == d.Dark && !s.grouped && s.selectedCount() < 2 {
			s.width = width
			return false
		}
		s.width, s.dark = width, d.Dark
		s.retarget(false)
		return true
	}
	stage.Widget.OnStepPending = func() bool { return false }
	action := func(key, label string, fn func()) fluidui.Element {
		return fluidui.NewButton(label, fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: fn}).ID(id + "-" + key).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	}
	actions := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, NoShrink: true},
		action("pair", "Select Sky + Portrait", func() { s.selectMembers(true, true, false) }),
		action("all", "Select all", func() { s.selectMembers(true, true, true) }),
		action("clear", "Clear selection", func() { s.selectMembers(false, false, false) })).ID(id + "-presets")
	result := studioText(id+"-result", "Select two layers. Their controls combine into one group.", 12, 400, true)
	s.result = result.Widget
	s.syncValues()
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), MinWidth: fluidui.Px(0), NoShrink: true, Gap: 14},
		studioText(id+"-eyebrow", "CONTROL MORPHING", 10, 600, true),
		studioText(id+"-title", "Layers → Selection group", 20, 600, false),
		studioText(id+"-hint", "Select two or more layers. Uncheck a member chip to release it.", 12, 400, true), actions, stage, result).ID(id)
}

func (s *controlMorph) buildRow(i int, name string, value float64) fluidui.Element {
	id := fmt.Sprintf("%s-layer-%d", s.id, i)
	check := fluidui.NewCheckbox(fluidui.CheckboxProps{OnChange: func(bool) { s.retarget(true) }}).ID(id + "-select")
	label := "Select " + name
	check.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	title := studioText(id+"-name", name, 13, 500, false).For(check.Widget.ID).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(24)})
	header := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true, Gap: 8, AlignItems: fluidui.AlignCenter}, check, title).ID(id + "-header")
	slider := fluidui.NewSlider(fluidui.SliderProps{Value: value, OnChange: func(float64) { s.syncValues() }}).ID(id + "-opacity")
	opacityLabel := name + " opacity"
	slider.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &opacityLabel}
	lock := fluidui.NewSwitch(fluidui.SwitchProps{OnChange: func(bool) { s.syncValues() }}).ID(id + "-lock")
	lockLabel := "Lock " + name
	lock.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &lockLabel}
	lock.Widget.Tooltip = lockLabel
	number := studioText(id+"-value", fmt.Sprintf("%.0f%%", value), 12, 500, true).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(42), NoShrink: true})
	editors := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true, Gap: 12, AlignItems: fluidui.AlignCenter}, slider, number, lock).ID(id + "-editors")
	editors.Widget.Motion = morphContentMotion(true)
	row := fluidui.NewFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(float64(i) * 100), Width: fluidui.Percent(100), Height: fluidui.Px(88), Direction: fluidui.Column, Padding: fluidui.AllEdges(14), Gap: 8}, header, editors).ID(id)
	theme := ApplicationTheme(s.demo.Dark)
	row.Widget.Surface = &fluidui.SurfaceStyle{Radius: 10, Fill: fluidui.Paint{Color: theme.Card}, Border: fluidui.Paint{Color: theme.Border}, BorderWidth: 1}
	s.rows = append(s.rows, row.Widget)
	s.checks = append(s.checks, check.Widget)
	s.editors = append(s.editors, editors.Widget)
	s.sliders = append(s.sliders, slider.Widget)
	s.locks = append(s.locks, lock.Widget)
	s.values = append(s.values, number.Widget)
	return row
}

func (s *controlMorph) buildGroup() fluidui.Element {
	title := studioText(s.id+"-group-title", "Selection group", 15, 600, false)
	summary := studioText(s.id+"-summary", "", 12, 400, true)
	s.summary = summary.Widget
	header := fluidui.NewFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(16), Right: fluidui.Px(16), Top: fluidui.Px(16), Height: fluidui.Px(36), Direction: fluidui.Column, Gap: 3}, title, summary).ID(s.id + "-group-heading")
	slider := fluidui.NewSlider(fluidui.SliderProps{OnChange: s.setSharedOpacity}).ID(s.id + "-shared-opacity")
	label := "Group opacity"
	slider.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	s.shared = slider.Widget
	lock := fluidui.NewSwitch(fluidui.SwitchProps{OnChange: func(on bool) {
		for i, check := range s.checks {
			if check.Checked {
				s.locks[i].Checked = on
			}
		}
		s.syncValues()
	}}).ID(s.id + "-shared-lock")
	s.lock = lock.Widget
	lockLabel := "Lock selected layers"
	lock.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &lockLabel}
	release := fluidui.NewButton("Split into controls", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() { s.selectMembers(false, false, false) }}).ID(s.id + "-release").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	lockRow := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter, Wrap: fluidui.Wrap}, lock, studioText(s.id+"-lock-label", "Lock group", 12, 400, false).For(lock.Widget.ID), fluidui.NewFlex(fluidui.FlexStyle{Grow: 1}).ID(s.id+"-action-spacer"), release).ID(s.id + "-group-actions")
	controls := fluidui.NewFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(16), Right: fluidui.Px(16), Top: fluidui.Px(112), Height: fluidui.Px(96), Direction: fluidui.Column, Gap: 10},
		studioText(s.id+"-shared-label", "SHARED OPACITY", 10, 600, true).For(slider.Widget.ID), slider.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(24), MinWidth: fluidui.Px(0)}), lockRow).ID(s.id + "-group-controls")
	s.groupControls = controls.Widget
	s.groupHeading = header.Widget
	controls.Widget.Motion = morphContentMotion(false)
	header.Widget.Motion = morphContentMotion(false)
	group := fluidui.NewFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Width: fluidui.Percent(100), Height: fluidui.Px(224)}, header, controls).ID(s.id + "-group")
	zero := 0.
	group.Widget.Opacity = &zero
	group.Widget.Inert = true
	theme := ApplicationTheme(s.demo.Dark)
	group.Widget.Surface = &fluidui.SurfaceStyle{Radius: 14, Fill: fluidui.Paint{Color: theme.Card}, Border: fluidui.Paint{Color: theme.Border}, BorderWidth: 1}
	s.group = group.Widget
	return group
}

func (s *controlMorph) selectMembers(values ...bool) {
	for i, on := range values {
		s.checks[i].Checked = on
	}
	s.retarget(true)
}

func (s *controlMorph) syncValues() {
	count, locked := 0, 0
	low, high, sum := 100., 0., 0.
	for i, slider := range s.sliders {
		s.values[i].Text = fmt.Sprintf("%.0f%%", slider.Value)
		slider.Disabled = s.locks[i].Checked
		if !s.checks[i].Checked {
			continue
		}
		count++
		sum += slider.Value
		low = math.Min(low, slider.Value)
		high = math.Max(high, slider.Value)
		if s.locks[i].Checked {
			locked++
		}
	}
	if count > 0 {
		s.shared.Value = sum / float64(count)
	}
	s.shared.Disabled = locked > 0
	s.lock.Checked = count > 0 && locked == count
	s.lock.Indeterminate = locked > 0 && locked < count
	s.summary.Text = fmt.Sprintf("%d layers · shared %.0f%%", count, low)
	if low != high {
		s.summary.Text = fmt.Sprintf("%d layers · mixed %.0f–%.0f%%", count, low, high)
	}
	if locked > 0 {
		s.summary.Text += " · locked"
	}
}

func (s *controlMorph) setSharedOpacity(value float64) {
	for i, check := range s.checks {
		if check.Checked && !s.locks[i].Checked {
			s.sliders[i].Value = value
		}
	}
	s.syncValues()
	s.result.Text = fmt.Sprintf("Selected layers now share %.0f%% opacity. Split them to inspect each value.", value)
}

func (s *controlMorph) selectedCount() int {
	count := 0
	for _, check := range s.checks {
		if check.Checked {
			count++
		}
	}
	return count
}

func (s *controlMorph) retarget(animate bool) {
	if s.stage == nil || s.stage.Bounds.W <= 0 || s.demo.UI.Viewport.W <= 0 {
		return
	}
	count := s.selectedCount()
	grouped := count >= 2
	snapshot, err := s.demo.UI.CaptureComponentMorph(s.stage.ID)
	if err != nil {
		s.result.Text = err.Error()
		return
	}
	parts := make(map[string]*fluidui.ComponentMorphPart, len(snapshot.Parts))
	for i := range snapshot.Parts {
		parts[snapshot.Parts[i].ID] = &snapshot.Parts[i]
	}
	opacity := func(id string, value float64) { parts[id].Opacity = &value }
	width := s.stage.Bounds.W
	columns := min(max(1, int((width-24)/144)), max(1, count))
	chipWidth := (width - 32 - float64(columns-1)*8) / float64(columns)
	chipRows := (count + columns - 1) / columns
	controlY := 60 + float64(chipRows)*44
	groupHeight := controlY + 116
	opacity(s.group.ID, 0)
	if grouped {
		opacity(s.group.ID, 1)
	}
	parts[s.group.ID].Flex.Height = fluidui.Px(groupHeight)
	parts[s.groupControls.ID].Flex.Top = fluidui.Px(controlY)
	theme := ApplicationTheme(s.demo.Dark)
	parts[s.group.ID].Surface.Fill.Color = theme.Card
	parts[s.group.ID].Surface.Border.Color = mixTone(theme.Border, theme.Primary, .28)
	selected, remaining := 0, 0
	for i, row := range s.rows {
		part := parts[row.ID]
		f := part.Flex
		f.Left = fluidui.Px(0)
		f.Top = fluidui.Px(float64(i) * 100)
		f.Width = fluidui.Percent(100)
		f.Height = fluidui.Px(88)
		f.Padding = fluidui.AllEdges(14)
		part.Surface.Radius = 10
		part.Surface.Fill.Color = theme.Card
		part.Surface.Border.Color = theme.Border
		merged := grouped && s.checks[i].Checked
		if merged {
			f.Left = fluidui.Px(16 + float64(selected%columns)*(chipWidth+8))
			f.Top = fluidui.Px(60 + float64(selected/columns)*44)
			f.Width = fluidui.Px(chipWidth)
			f.Height = fluidui.Px(36)
			f.Padding = fluidui.Edges{Top: 6, Bottom: 6, Left: 10, Right: 10}
			part.Surface.Radius = 18
			part.Surface.Fill.Color = theme.Accent
			part.Surface.Border.Color = mixTone(theme.Border, theme.Primary, .3)
			selected++
		} else if grouped {
			f.Top = fluidui.Px(groupHeight + 12 + float64(remaining)*100)
			remaining++
		}

		if s.editors[i].Inert != merged {
			delay := 0.
			if !merged && animate {
				delay = .18
			}
			s.contentVisible(s.editors[i], !merged, delay)
		}
		s.editors[i].Inert = merged
	}
	height := 300.
	if grouped {
		height = groupHeight + 12 + float64(remaining)*100
	}
	parts[s.stage.ID].Flex.Height = fluidui.Px(height)

	if grouped != s.grouped {
		delay := 0.
		if grouped && animate {
			delay = .18
		}
		s.contentVisible(s.groupControls, grouped, delay)
		s.contentVisible(s.groupHeading, grouped, delay)
	}
	s.group.Inert = !grouped
	s.syncValues()
	// Move focus only if its current controls cease to be interactive.
	focused, _ := s.demo.UI.Lookup(s.demo.UI.Focused())
	for w := focused; w != nil; {
		if w.Inert {
			target := s.checks[0].ID
			if grouped && !s.shared.Disabled {
				target = s.shared.ID
			}
			_ = s.demo.UI.Focus(target)
			break
		}
		w, _ = s.demo.UI.Lookup(w.Parent)
	}
	timing := fluidui.Transition{}
	if animate {
		timing = fluidui.Transition{Duration: .32, Easing: fluidui.EaseInOut}
	}
	if err := s.demo.UI.MorphComponent(s.stage.ID, snapshot, timing); err != nil {
		s.result.Text = err.Error()
		return
	}
	s.demo.UI.StepEffects()
	s.grouped = grouped
	if grouped {
		s.result.Text = "One group now owns the shared actions. Uncheck a chip to release that layer."
	} else {
		s.result.Text = "Select two layers to combine their controls. Values and locks survive splitting."
	}
}

// Delay only incoming editors; departing editors clear the space immediately.
// Both tracks use the engine clock and reduced-motion gate.
func morphContentMotion(visible bool) *fluidui.MotionSpec {
	variant := "hidden"
	if visible {
		variant = "shown"
	}
	return &fluidui.MotionSpec{InitialVariant: variant, AnimateVariant: variant, Variants: animations.Variants{
		"hidden": animations.NewProps().WithOpacity(0), "shown": animations.NewProps().WithOpacity(1)}, Transition: animations.TweenTransition(.08, animations.EaseOut)}
}
func (s *controlMorph) contentVisible(w *fluidui.Widget, visible bool, delay float64) {
	variant := "hidden"
	if visible {
		variant = "shown"
	}
	_ = s.demo.UI.SetMotionDelay(w.ID, delay)
	_ = s.demo.UI.SetMotionVariant(w.ID, variant)
}
