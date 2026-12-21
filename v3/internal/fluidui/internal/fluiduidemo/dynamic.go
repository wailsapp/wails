package fluiduidemo

import (
	"image/color"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Each example retains ordinary controls; the host advances only its visual
// transitions and local demonstration work on the UI goroutine.
type dynamicExample struct {
	element fluidui.Element
	tick    func(now float64) bool
	pending func() bool
}

func dynamicControls(d *Demo) fluidui.Element {
	if d.UI.Motion == nil {
		d.UI.Motion = borealis.Skin().Motion()
	}
	d.dynamicLights = true
	examples := []dynamicExample{dynamicSelectionExample(d), dynamicLinkedExample(d), dynamicEditorExample(d), dynamicOperationExample(d)}
	motion := fluidui.NewSwitch(fluidui.SwitchProps{Checked: !d.UI.ReducedMotion, OnChange: func(value bool) {
		d.UI.ReducedMotion = !value
	}}).ID("dynamic-motion")
	light := fluidui.NewSwitch(fluidui.SwitchProps{Checked: true, OnChange: func(value bool) { d.dynamicLights = value }}).ID("dynamic-light")
	for _, example := range examples {
		if example.tick != nil {
			example.element.Widget.OnStep = func(app *fluidui.UI, _ *fluidui.Widget) bool {
				motion.Widget.Checked = !app.ReducedMotion
				return example.tick(app.AnimationTime)
			}
			example.element.Widget.OnStepPending = example.pending
		}
	}
	options := fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 24, AlignItems: fluidui.AlignCenter},
		dynamicOption("dynamic-motion-option", "Animations", motion),
		dynamicOption("dynamic-light-option", "Relationship light", light)).ID("dynamic-options")
	columns := fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 16, AlignItems: fluidui.AlignStart}).ID("dynamic-detail-examples")
	for _, example := range examples[1:] {
		e := example.element
		style := *e.Widget.Flex
		style.Basis, style.MinWidth, style.Grow = fluidui.Px(300), fluidui.Px(300), 1
		e.Widget.Flex = &style
		columns.Children = append(columns.Children, e)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), MinWidth: fluidui.Px(0), Gap: 16},
		options, controlMorphExample(d, "dynamic-control-morph"), dynamicMicroControls(d), examples[0].element, columns).ID("dynamic-controls")
}

func dynamicOption(id, title string, control fluidui.Element) fluidui.Element {
	label := title
	control.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter}, control,
		studioText(id+"-label", title, 12, 400, false).For(control.Widget.ID)).ID(id)
}

func dynamicSection(id, title, description string, children ...fluidui.Element) fluidui.Element {
	return studySection(id, title, description, children...)
}

func dynamicGlow(r *fluidui.Renderer, bounds fluidui.Rect, tint color.NRGBA, radius, strength float64) {
	strength = max(0, min(1, strength))
	if strength == 0 {
		return
	}
	alpha := 22.0
	if r.Theme.Dark {
		alpha = 44
	}
	tint.A = uint8(alpha * strength)
	_ = r.DrawSurface(bounds, fluidui.SurfaceStyle{Radius: radius, Shadows: []fluidui.BoxShadow{{Blur: 18, Spread: 1, Color: tint}}})
}
