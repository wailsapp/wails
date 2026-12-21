package transitioneditor

import (
	"fmt"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const defaultShaderSource = `func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
    return color * progress
}`

func (e *Editor) shaderFields() fluidui.Element {
	source := fluidui.NewTextarea(fluidui.TextareaProps{Value: defaultShaderSource, OnChange: func(value string) { e.shaderDrafts[e.selected] = value }}).ID(e.id + "-shader-source").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(160), NoShrink: true, MinWidth: fluidui.Px(0)})
	source.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: stringPtr("Transition shader source")}
	source.Widget.Size = 11
	source.Widget.FontFamily = fluidui.MonospaceFont
	source.Widget.LineNumbers = true
	source.Widget.Tooltip = "Define Transition(uv vec2, progress float, params vec4, color vec4) vec4. The GPU compiler checks source before applying it."
	e.fields["shader-source"] = source.Widget
	apply := fluidui.NewButton("Apply shader", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
		draft := e.fields["shader-source"].Text
		e.changeComponent(func(spec *fluidui.ComponentTransitionSpec) {
			spec.Effect = fluidui.TransitionCustom
			if spec.Shader == nil {
				spec.Shader = &fluidui.TransitionShader{Name: "Custom", Source: defaultShaderSource}
			}
			spec.Shader.Source = draft
		})
		if applied, ok := e.ComponentSettings(e.selected); ok && applied.Shader != nil && applied.Shader.Source == draft {
			delete(e.shaderDrafts, e.selected)
		}
	}}).ID(e.id + "-shader-apply").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	e.controls["shader-apply"] = apply.Widget
	children := []fluidui.Element{fluidui.Text("Custom GPU shader").ID(e.id + "-shader-label").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}), source, apply}
	for i := 0; i < 4; i++ {
		index := i
		children = append(children, e.valueNumber("shader-param-"+strconv.Itoa(i), fmt.Sprintf("Parameter %d", i+1), -1000, 1000, .1,
			func() float64 {
				spec, _ := e.ComponentSettings(e.selected)
				if spec.Shader == nil {
					return 0
				}
				return float64(spec.Shader.Parameters[index])
			},
			func(value float64) {
				e.changeComponent(func(spec *fluidui.ComponentTransitionSpec) {
					if spec.Shader != nil {
						spec.Shader.Parameters[index] = float32(value)
					}
				})
			}))
	}
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, NoShrink: true}, children...).ID(e.id + "-shader")
	e.sections["shader"] = root.Widget
	return root
}

func (e *Editor) refreshShader(valid bool) {
	spec, _ := e.ComponentSettings(e.selected)
	visible := e.channel == AppearanceChannel && spec.Effect == fluidui.TransitionCustom
	e.sections["shader"].Hidden = !visible
	e.controls["shader-apply"].Disabled = !valid
	source := defaultShaderSource
	var parameters [4]float32
	if spec.Shader != nil {
		source = spec.Shader.Source
		parameters = spec.Shader.Parameters
	}
	if draft, ok := e.shaderDrafts[e.selected]; ok {
		source = draft
	}
	e.fields["shader-source"].Text = source
	for i, value := range parameters {
		e.fields["shader-param-"+strconv.Itoa(i)].Text = strconv.FormatFloat(float64(value), 'f', -1, 32)
	}
}
