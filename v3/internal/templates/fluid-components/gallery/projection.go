package gallery

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (d *Demo) projectionSection() fluidui.Element {
	transform := &fluidui.Transform{RotationX: -.12, RotationY: .4, Perspective: 700, OriginX: .5, OriginY: .5, BackfaceHidden: true}
	count := 0
	status := fluidui.Text("projection-status", "Try typing, selecting and clicking on the tilted panel.").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true})
	input := fluidui.NewInput("projection-name", fluidui.InputProps{Value: "Release review"})
	checkbox := fluidui.NewCheckbox("projection-check", fluidui.CheckboxProps{Checked: true})
	content := fluidui.NewFlex("projection-card", fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(380), Height: fluidui.TextPx(258), Padding: fluidui.AllEdges(24), Gap: 12, NoShrink: true},
		fluidui.NewText("projection-heading", "Release review", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}), fluidui.Text("projection-detail", "Live controls in a projected plane").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}),
		fluidui.Text("projection-name-label", "Document name").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).For("projection-name"), input,
		row("projection-check-row", checkbox, fluidui.NewText("projection-check-label", "Ready to publish", fluidui.TextProps{Truncate: true}).For("projection-check")),
		fluidui.NewButton("projection-apply", "Apply changes", fluidui.ButtonProps{OnClick: func() {
			count++
			status.Widget.Text = fmt.Sprintf("Applied %d changes · editing state stays live", count)
		}}))
	content.Widget.Transform = transform
	content.Widget.TransformTransition = &fluidui.Transition{Duration: .24, Easing: fluidui.EaseInOut}
	content.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(b, 12, r.Theme.Card)
		r.Border(b, 12, 1, r.Theme.Border)
	}
	stage := fluidui.NewFlex("projection-stage", fluidui.FlexStyle{Height: fluidui.TextPx(330), Width: fluidui.Percent(100), AlignItems: fluidui.AlignCenter, Justify: fluidui.JustifyCenter}, content)
	stage.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 10, r.Theme.Background) }
	axis := func(id, label string, value float64, change func(float64)) fluidui.Element {
		slider := fluidui.NewSlider(id, fluidui.SliderProps{Value: value, Min: -65, Max: 65, OnChange: func(v float64) { change(v * math.Pi / 180) }}).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(100), Height: fluidui.TextPx(24)})
		return fluidui.NewFlex(id+"-row", fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter}, fluidui.Text(id+"-label", label).FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).For(id).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(70), NoShrink: true}), slider)
	}
	angles := fluidui.NewFlex("projection-angles", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8}, axis("projection-x", "Tilt X", -7, func(v float64) { transform.RotationX = v }), axis("projection-y", "Tilt Y", 23, func(v float64) { transform.RotationY = v }), axis("projection-skew", "Skew", 0, func(v float64) { transform.SkewX = v }))
	hidden := fluidui.NewCheckbox("projection-backface", fluidui.CheckboxProps{Checked: true, OnChange: func(on bool) { transform.BackfaceHidden = on }})
	perspective := fluidui.NewSwitch("projection-perspective", fluidui.SwitchProps{Checked: true, OnChange: func(on bool) {
		transform.Perspective = 0
		if on {
			transform.Perspective = 700
		}
	}})
	actions := row("projection-actions", perspective, fluidui.NewText("projection-perspective-label", "Perspective", fluidui.TextProps{Truncate: true}).For("projection-perspective"), hidden, fluidui.NewText("projection-backface-label", "Hide back face", fluidui.TextProps{Truncate: true}).For("projection-backface"), fluidui.NewButton("projection-flip", "Flip", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		if transform.RotationY > math.Pi/2 {
			transform.RotationY = .4
		} else {
			transform.RotationY = math.Pi
		}
	}}))
	return section("projection", "Spatial controls", "Perspective changes the view, not the editing model", 720, 650, stage, angles, actions, status)
}
