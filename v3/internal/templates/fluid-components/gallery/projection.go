package gallery

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (d *Demo) projectionSection() fluidui.Element {
	transform := &fluidui.Transform{RotationX: -.12, RotationY: .4, Perspective: 700, OriginX: .5, OriginY: .5, BackfaceHidden: true}
	count := 0
	status := fluidui.Text("Try typing, selecting and clicking on the tilted panel.").ID("projection-status").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	input := fluidui.NewInput(fluidui.InputProps{Value: "Release review"}).ID("projection-name")
	checkbox := fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("projection-check")
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(380), Height: fluidui.TextPx(258), Padding: fluidui.AllEdges(24), Gap: 12, NoShrink: true},
		fluidui.NewText("Release review", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("projection-heading"), fluidui.Text("Live controls in a projected plane").ID("projection-detail").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.Text("Document name").ID("projection-name-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).For("projection-name"), input,
		row("projection-check-row", checkbox, fluidui.NewText("Ready to publish", fluidui.TextProps{Truncate: true}).ID("projection-check-label").For("projection-check")),
		fluidui.NewButton("Apply changes", fluidui.ButtonProps{OnClick: func() {
			count++
			status.Widget.Text = fmt.Sprintf("Applied %d changes · editing state stays live", count)
		}}).ID("projection-apply")).ID("projection-card")
	content.Widget.Transform = transform
	content.Widget.TransformTransition = &fluidui.Transition{Duration: .24, Easing: fluidui.EaseInOut}
	content.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 12, r.Theme.Card)
		r.Border(b, 12, 1, r.Theme.Border)
	}
	stage := fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.TextPx(330), Width: fluidui.Percent(100), AlignItems: fluidui.AlignCenter, Justify: fluidui.JustifyCenter}, content).ID("projection-stage")
	stage.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 10, r.Theme.Background) }
	axis := func(id, label string, value float64, change func(float64)) fluidui.Element {
		slider := fluidui.NewSlider(fluidui.SliderProps{Value: value, Min: -65, Max: 65, OnChange: func(v float64) { change(v * math.Pi / 180) }}).ID(id).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(100), Height: fluidui.TextPx(24)})
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter}, fluidui.Text(label).ID(id+"-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).For(id).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(70), NoShrink: true}), slider).ID(id + "-row")
	}
	angles := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8}, axis("projection-x", "Tilt X", -7, func(v float64) { transform.RotationX = v }), axis("projection-y", "Tilt Y", 23, func(v float64) { transform.RotationY = v }), axis("projection-skew", "Skew", 0, func(v float64) { transform.SkewX = v })).ID("projection-angles")
	hidden := fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true, OnChange: func(on bool) { transform.BackfaceHidden = on }}).ID("projection-backface")
	perspective := fluidui.NewSwitch(fluidui.SwitchProps{Checked: true, OnChange: func(on bool) {
		transform.Perspective = 0
		if on {
			transform.Perspective = 700
		}
	}}).ID("projection-perspective")
	actions := row("projection-actions", perspective, fluidui.NewText("Perspective", fluidui.TextProps{Truncate: true}).ID("projection-perspective-label").For("projection-perspective"), hidden, fluidui.NewText("Hide back face", fluidui.TextProps{Truncate: true}).ID("projection-backface-label").For("projection-backface"), fluidui.NewButton("Flip", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		if transform.RotationY > math.Pi/2 {
			transform.RotationY = .4
		} else {
			transform.RotationY = math.Pi
		}
	}}).ID("projection-flip"))
	return section("projection", "Spatial controls", "Perspective changes the view, not the editing model", 720, 650, stage, angles, actions, status)
}
