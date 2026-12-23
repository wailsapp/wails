package transitioneditor

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (e *Editor) build() fluidui.Element {
	heading := fluidui.NewText("Element", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID(e.id + "-heading")
	gate := fluidui.NewSwitch(fluidui.SwitchProps{Checked: e.options.Animations, OnChange: func(on bool) {
		e.applyAnimations(on)
	}}).ID(e.id + "-animations")
	e.controls["animations"] = gate.Widget
	name := "Animations"
	gate.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &name}
	gateRow := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true, AlignItems: fluidui.AlignCenter, Gap: 8}, gate, fluidui.NewText(name, fluidui.TextProps{Truncate: true}).ID(e.id+"-gate-label").For(gate.Widget.ID)).ID(e.id + "-gate")
	e.sections["gate"] = gateRow.Widget
	options := make([]fluidui.SelectOption, 0, len(e.targets))
	for _, target := range e.targets {
		options = append(options, fluidui.SelectOption{Value: target.ID, Label: target.Label})
	}
	target := fluidui.NewSelect(fluidui.SelectProps{Options: options, Value: e.selected, Disabled: len(options) == 0, Placeholder: "No targets", OnChange: func(id string) { e.SetTarget(id) }}).ID(e.id + "-target")
	e.controls["target"] = target.Widget
	mode := fluidui.NewSelect(fluidui.SelectProps{Options: []fluidui.SelectOption{{Value: "timed", Label: "Timed curve"}, {Value: "spring", Label: "Spring"}}, OnChange: func(value string) {
		e.setSpring(value == "spring")
	}}).ID(e.id + "-mode")
	e.controls["mode"] = mode.Widget
	curve := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(96), NoShrink: true}).ID(e.id + "-curve")
	curve.Widget.Paint = e.paintCurve
	curve.Widget.PaintKey = func() uint64 { return e.revision }
	curve.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: stringPtr("Transition response curve")}
	channel := fluidui.NewSelect(fluidui.SelectProps{Options: []fluidui.SelectOption{{Value: string(LayoutChannel), Label: "Layout movement"}, {Value: string(AppearanceChannel), Label: "Appearance"}}, Value: string(e.channel), OnChange: func(value string) { e.SetChannel(Channel(value)) }}).ID(e.id + "-channel")
	e.controls["channel"] = channel.Widget
	body := []fluidui.Element{e.field("channel", "Transition", channel)}
	body = append(body, e.effectFields()...)
	body = append(body, e.field("mode", "Motion", mode))
	body = append(body, e.timingFields()...)
	body = append(body, curve, e.visibilityControls(), e.actions(), e.codePanel())
	motionPanel := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, NoShrink: true}, body...).ID(e.id + "-motion-panel")
	e.sections["motion-panel"] = motionPanel.Widget
	view := fluidui.NewSelect(fluidui.SelectProps{Options: []fluidui.SelectOption{{Value: "hierarchy", Label: "Hierarchy"}, {Value: "computed", Label: "Computed layout"}, {Value: "source", Label: "Source"}, {Value: "issues", Label: "Issues"}, {Value: "performance", Label: "Performance"}, {Value: "properties", Label: "Properties"}, {Value: "transitions", Label: "Transitions"}}, Value: "transitions", OnChange: func(value string) { e.SetView(value) }}).ID(e.id + "-view")
	e.controls["view"] = view.Widget
	viewRow := e.field("view", "Edit", view)
	body = []fluidui.Element{heading, viewRow, e.pickControls(), e.field("target", "Component", target), gateRow, e.morphControls(), e.propertyPanel(), motionPanel}
	body = append(body, e.inspectionPanels()...)
	status := fluidui.Text("Applied live · Replay to compare").ID(e.id + "-status").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	e.controls["status"] = status.Widget
	body = append(body, status)
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), MinWidth: fluidui.Px(0), Padding: fluidui.AllEdges(16), Gap: 8}, body...).ID(e.id)
	root.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, r.Theme.Card) }
	root.Widget.OnStep = func(*fluidui.UI, *fluidui.Widget) bool {
		changed := false
		if e.attached != nil && e.options.Animations == e.attached.app.ReducedMotion {
			e.SetAnimations(!e.attached.app.ReducedMotion)
			changed = true
		}
		_, valid := e.values[e.selected]
		disabled := !valid || !e.canCopy()
		if e.controls["copy"].Disabled != disabled {
			e.controls["copy"].Disabled = disabled
			changed = true
		}
		propertiesCopyDisabled := !valid || e.attached == nil || !e.canCopy()
		if e.controls["properties-copy"].Disabled != propertiesCopyDisabled {
			e.controls["properties-copy"].Disabled = propertiesCopyDisabled
			changed = true
		}
		copyStatesDisabled := e.controls["copy-states"].Disabled
		e.refreshMorph(valid)
		changed = changed || copyStatesDisabled != e.controls["copy-states"].Disabled
		return changed
	}
	root.Widget.OnStepPending = func() bool { return false }
	return root
}

func (e *Editor) field(key, label string, control fluidui.Element) fluidui.Element {
	control.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: stringPtr(label)}
	section := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 5, NoShrink: true}, fluidui.Text(label).ID(e.id+"-"+key+"-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).For(control.Widget.ID), control).ID(e.id + "-" + key + "-field")
	e.sections[key] = section.Widget
	return section
}

func (e *Editor) timingFields() []fluidui.Element {
	duration := e.number("duration", "Time · ms", 0, 1200, 10, func(t fluidui.Transition) float64 { return t.Duration * 1000 }, func(t *fluidui.Transition, v float64) { t.Duration = v / 1000 })
	ease := fluidui.NewSelect(fluidui.SelectProps{Options: []fluidui.SelectOption{{Value: "0", Label: "Ease out"}, {Value: "1", Label: "Ease in/out"}, {Value: "2", Label: "Linear"}}, OnChange: func(value string) {
		if n, err := strconv.Atoi(value); err == nil && n >= 0 && n < len(easeNames) {
			e.change(func(t *fluidui.Transition) { t.Easing = fluidui.Easing(n) })
		}
	}}).ID(e.id + "-ease")
	e.controls["ease"] = ease.Widget
	stiffness := e.number("stiffness", "Stiffness", 10, 1200, 10, func(t fluidui.Transition) float64 { return springOf(t).Stiffness }, func(t *fluidui.Transition, v float64) { t.Spring.Stiffness = v })
	damping := e.number("damping", "Damping", 1, 100, 1, func(t fluidui.Transition) float64 { return springOf(t).Damping }, func(t *fluidui.Transition, v float64) { t.Spring.Damping = v })
	mass := e.number("mass", "Mass", .1, 5, .1, func(t fluidui.Transition) float64 { return springOf(t).Mass }, func(t *fluidui.Transition, v float64) { t.Spring.Mass = v })
	return []fluidui.Element{duration, e.field("ease", "Curve", ease), stiffness, damping, mass}
}

func (e *Editor) number(key, label string, low, high, step float64, get func(fluidui.Transition) float64, set func(*fluidui.Transition, float64)) fluidui.Element {
	return e.valueNumber(key, label, low, high, step, func() float64 { t, _ := e.timing(e.selected); return get(t) }, func(value float64) {
		e.change(func(t *fluidui.Transition) {
			if key == "duration" || t.Spring != nil {
				set(t, value)
			}
		})
	})
}

func (e *Editor) valueNumber(key, label string, low, high, step float64, get func() float64, set func(float64)) fluidui.Element {
	input := fluidui.NewInput(fluidui.InputProps{}).ID(e.id + "-" + key).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(34), Height: fluidui.Px(32)})
	e.fields[key] = input.Widget
	input.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: stringPtr(label)}
	apply := func(value float64) {
		if math.IsNaN(value) || math.IsInf(value, 0) || value < low || value > high {
			input.Widget.Invalid = true
			return
		}
		set(value)
	}
	input.Widget.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Commit || event.Type == fluidui.Blur {
			v, err := strconv.ParseFloat(input.Widget.Text, 64)
			if err != nil {
				input.Widget.Invalid = true
				return
			}
			apply(v)
		}
	}
	button := func(suffix, text string, delta float64) fluidui.Element {
		b := fluidui.NewButton(text, fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() {
			apply(math.Round(max(low, min(high, get()+delta))*1000) / 1000)
		}}).ID(e.id + "-" + key + suffix).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(24), Height: fluidui.Px(28), NoShrink: true})
		b.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: stringPtr(text + " " + label)}
		return b
	}
	group := fluidui.NewFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Gap: 2, AlignItems: fluidui.AlignCenter}, input, button("-decrease", "−", -step), button("-increase", "+", step)).ID(e.id + "-" + key + "-controls")
	e.controls[key] = group.Widget
	caption := fluidui.NewText(label, fluidui.TextProps{Truncate: true}).ID(e.id + "-" + key + "-label").For(input.Widget.ID).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(90), NoShrink: true})
	e.controls[key+"-label"] = caption.Widget
	row := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true, Gap: 8, AlignItems: fluidui.AlignCenter}, caption, group).ID(e.id + "-" + key + "-row")
	e.sections[key] = row.Widget
	return row
}

func (e *Editor) actions() fluidui.Element {
	replay := fluidui.NewButton("Replay", fluidui.ButtonProps{OnClick: e.replay}).ID(e.id + "-replay").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(32)})
	reset := fluidui.NewButton("Reset", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: e.reset}).ID(e.id + "-reset").WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(32)})
	e.controls["replay"], e.controls["reset"] = replay.Widget, reset.Widget
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Height: fluidui.Px(32), NoShrink: true}, replay, reset).ID(e.id + "-actions")
}

func (e *Editor) codePanel() fluidui.Element {
	copy := fluidui.NewButton("Copy Go", fluidui.ButtonProps{Variant: fluidui.Ghost, Disabled: !e.canCopy(), OnClick: func() {
		if err := e.copyCode(); err != nil {
			e.controls["status"].Text = "Copy failed; settings remain visible."
			e.controls["status"].Tooltip = err.Error()
		} else {
			e.controls["status"].Text = "Go settings copied."
		}
	}}).ID(e.id + "-copy")
	e.controls["copy"] = copy.Widget
	code := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(186), NoShrink: true}).ID(e.id + "-code")
	code.Widget.Paint = e.paintCode
	code.Widget.PaintKey = func() uint64 { return e.revision }
	e.controls["code"] = code.Widget
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, NoShrink: true}, fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter}, fluidui.Text("Use in your application").ID(e.id+"-code-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).WithFlex(fluidui.FlexStyle{Grow: 1}), copy).ID(e.id+"-code-title"), code).ID(e.id + "-code-section")
}

func (e *Editor) refresh() {
	e.revision++
	e.refreshPickControls()
	e.refreshProperties()
	morphTiming, _ := e.morphTiming(e.selected)
	e.fields["morph-duration"].Text = strconv.FormatFloat(morphTiming.Duration*1000, 'f', -1, 64)
	t, valid := e.timing(e.selected)
	e.controls["target"].Choice = e.selected
	e.controls["target"].Tooltip = e.selected
	e.controls["channel"].Choice = string(e.channel)
	e.controls["channel"].Disabled = !valid
	e.refreshEffects(valid)
	e.refreshMorph(valid)
	e.refreshShader(valid)
	e.sections["visibility"].Hidden = e.attached == nil || e.channel != AppearanceChannel
	e.controls["show"].Disabled = !valid
	e.controls["hide"].Disabled = !valid
	mode := "timed"
	if t.Spring != nil {
		mode = "spring"
	}
	e.controls["mode"].Choice = mode
	e.controls["mode"].Disabled = !valid
	e.controls["ease"].Choice = strconv.Itoa(int(t.Easing))
	e.controls["ease"].Disabled = !valid || t.Spring != nil
	e.controls["duration"].Disabled = !valid || t.Spring != nil
	e.sections["ease"].Hidden = t.Spring != nil
	e.sections["duration"].Hidden = t.Spring != nil
	spring := springOf(t)
	for _, field := range []struct {
		key   string
		value float64
	}{{"duration", t.Duration * 1000}, {"stiffness", spring.Stiffness}, {"damping", spring.Damping}, {"mass", spring.Mass}} {
		w := e.fields[field.key]
		w.Text, w.Invalid = strconv.FormatFloat(field.value, 'f', -1, 64), false
		if field.key != "duration" {
			e.controls[field.key].Disabled = !valid || t.Spring == nil
			e.sections[field.key].Hidden = t.Spring == nil
		}
	}
	e.controls["replay"].Disabled = !valid || !e.canReplay()
	e.controls["reset"].Disabled = !valid
	e.controls["copy"].Disabled = !valid || !e.canCopy()
	e.controls["status"].Text = "Applied live · Replay to compare"
	e.controls["status"].Tooltip = ""
	e.controls["code"].Accessibility = &fluidui.AccessibilityOptions{Label: stringPtr(e.Code())}
	e.controls["code"].Tooltip = fmt.Sprintf("Go settings for %s", e.selected)
	e.controls["code"].Flex.Height = fluidui.Px(float64(len(strings.Split(e.Code(), "\n")))*17 + 16)
	e.refreshInspection()
}

func stringPtr(value string) *string { return &value }
