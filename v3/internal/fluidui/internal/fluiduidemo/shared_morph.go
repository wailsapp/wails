package fluiduidemo

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (d *Demo) sharedControls() fluidui.Element {
	return section("shared-controls", "Shared controls", "Move live controls between panels without losing edits", 720, 420, SharedMorphSample(d.UI, d.status))
}

// SharedMorphSample uses saved parent correspondence, with no demo-specific
// animation or recreation code. The text editor remains the same live widget.
func SharedMorphSample(app *fluidui.UI, status func(string)) fluidui.Element {
	field := fluidui.NewInput(fluidui.InputProps{Value: "FluidUI workspace"}).ID("shared-name").Height(fluidui.Px(32))
	level := fluidui.NewSlider(fluidui.SliderProps{Value: 65}).ID("shared-level").Height(fluidui.Px(28))
	label := "Workspace intensity"
	level.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	pin := fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("shared-pin")
	pinLabel := "Keep workspace pinned"
	pin.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &pinLabel}
	controls := fluidui.FlexColumn(field,
		fluidui.Text("Intensity").ID("shared-level-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).For("shared-level"), level,
		fluidui.FlexRow(pin, fluidui.NewText("Keep pinned", fluidui.TextProps{Truncate: true}).ID("shared-pin-label").For("shared-pin")).ID("shared-pin-row").Gap(8).Align(fluidui.AlignCenter),
	).ID("shared-controls-group").Gap(10).Width(fluidui.Percent(100)).Order(1)
	panel := func(id, title, hint string, children ...fluidui.Element) fluidui.Element {
		items := []fluidui.Element{fluidui.NewText(title, fluidui.TextProps{Truncate: true}).ID(id + "-title"), fluidui.Text(hint).ID(id + "-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})}
		items = append(items, children...)
		e := fluidui.FlexColumn(items...).ID(id).Gap(12).Padding(20).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(0)).Height(fluidui.Px(250))
		e.Widget.Variant = fluidui.Outline
		return e
	}
	left := panel("shared-source", "Workspace", "Edit before or during the move.", controls)
	right := panel("shared-destination", "Selection inspector", "The same controls join this panel.")
	scene := fluidui.FlexRow(left, right).ID("shared-scene").Gap(24).Height(fluidui.Px(250))
	move := func(combine bool) {
		target, err := app.CaptureComponentMorph("shared-scene")
		if err == nil {
			for i := range target.Parts {
				if target.Parts[i].ID == "shared-controls-group" {
					target.Parts[i].Parent = "shared-source"
					if combine {
						target.Parts[i].Parent = "shared-destination"
					}
				}
			}
			err = app.MorphComponent("shared-scene", target, fluidui.Transition{Duration: .55, Easing: fluidui.EaseInOut})
		}
		if err != nil && status != nil {
			status(err.Error())
		}
	}
	actions := fluidui.FlexRow(
		fluidui.Button("Join inspector").ID("shared-combine").OnClick(func() { move(true) }),
		fluidui.Button("Return to workspace").ID("shared-split").Variant(fluidui.Outline).OnClick(func() { move(false) }),
	).ID("shared-actions").Gap(8).Wrap(fluidui.Wrap)
	return fluidui.FlexColumn(scene, actions).ID("shared-sample").Gap(18).MinWidth(fluidui.Px(0))
}
