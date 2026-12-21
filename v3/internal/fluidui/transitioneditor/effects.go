package transitioneditor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"strconv"
	"strings"
)

// Channel separates layout interpolation from a component's appearance effect.
type Channel string

const (
	LayoutChannel     Channel = "layout"
	AppearanceChannel Channel = "appearance"
)

func (e *Editor) SetChannel(channel Channel) bool {
	if channel != LayoutChannel && channel != AppearanceChannel {
		return false
	}
	e.channel = channel
	e.refresh()
	return true
}

func (e *Editor) Channel() Channel  { return e.channel }
func (e *Editor) springKey() string { return string(e.channel) + "/" + e.selected }
func (e *Editor) timing(id string) (fluidui.Transition, bool) {
	if e.channel == AppearanceChannel {
		spec, ok := e.components[id]
		return clone(spec.Timing), ok
	}
	return e.Settings(id)
}

func defaultComponent() fluidui.ComponentTransitionSpec {
	return fluidui.ComponentTransitionSpec{Effect: fluidui.TransitionNone, Timing: fluidui.Transition{Duration: .22, Easing: fluidui.EaseOut}, Distance: 24, Scale: .94, Blur: 8, Softness: .08}
}

func cloneComponent(spec fluidui.ComponentTransitionSpec) fluidui.ComponentTransitionSpec {
	spec.Timing = clone(spec.Timing)
	if spec.Shader != nil {
		shader := *spec.Shader
		spec.Shader = &shader
	}
	return spec
}

// ComponentSettings returns a copy of a target's appearance settings.
func (e *Editor) ComponentSettings(id string) (fluidui.ComponentTransitionSpec, bool) {
	spec, ok := e.components[id]
	return cloneComponent(spec), ok
}

func (e *Editor) changeComponent(edit func(*fluidui.ComponentTransitionSpec)) {
	current, ok := e.ComponentSettings(e.selected)
	if !ok {
		return
	}
	next := cloneComponent(current)
	edit(&next)
	if reflect.DeepEqual(current, next) {
		e.refresh()
		return
	}
	if e.attached != nil {
		if _, err := e.attachedWidget(e.selected); err != nil {
			e.fail(err)
			return
		}
		if err := e.attached.app.ConfigureComponentTransition(e.selected, next); err != nil {
			e.fail(err)
			return
		}
	}
	e.components[e.selected] = next
	e.refresh()
	if e.options.OnEffectChange != nil {
		e.options.OnEffectChange(e.selected, cloneComponent(next))
	}
}

func (e *Editor) resetComponent() {
	delete(e.shaderDrafts, e.selected)
	if e.attached != nil {
		original, ok := e.attached.original[e.selected]
		current, live := e.attached.app.Lookup(e.selected)
		if !ok || !live || original.widget != current {
			e.controls["status"].Text = "Target changed; refresh the inspector."
			return
		}
		spec := defaultComponent()
		if original.component == nil {
			if err := e.attached.app.ClearComponentTransition(e.selected); err != nil {
				e.fail(err)
				return
			}
			e.components[e.selected] = spec
			delete(e.springs, e.springKey())
			e.refresh()
			if e.options.OnEffectChange != nil {
				e.options.OnEffectChange(e.selected, spec)
			}
			return
		}
		if original.component != nil {
			spec = cloneComponent(*original.component)
		}
		e.changeComponent(func(target *fluidui.ComponentTransitionSpec) { *target = spec })
		delete(e.springs, e.springKey())
		return
	}
	for _, target := range e.targets {
		if target.ID == e.selected {
			spec := defaultComponent()
			if target.ComponentTransition != nil {
				spec = cloneComponent(*target.ComponentTransition)
			}
			e.changeComponent(func(current *fluidui.ComponentTransitionSpec) { *current = spec })
			delete(e.springs, e.springKey())
			return
		}
	}
}

var effectChoices = []struct {
	effect      fluidui.TransitionEffect
	label, name string
}{
	{fluidui.TransitionNone, "None", "TransitionNone"},
	{fluidui.TransitionFade, "Fade", "TransitionFade"},
	{fluidui.TransitionSlide, "Slide + fade", "TransitionSlide"},
	{fluidui.TransitionScale, "Scale + fade", "TransitionScale"},
	{fluidui.TransitionBlur, "Blur + fade", "TransitionBlur"},
	{fluidui.TransitionWipe, "Directional wipe", "TransitionWipe"},
	{fluidui.TransitionIris, "Iris reveal", "TransitionIris"},
	{fluidui.TransitionDissolve, "Dissolve shader", "TransitionDissolve"},
	{fluidui.TransitionPixelate, "Pixelate shader", "TransitionPixelate"},
	{fluidui.TransitionRipple, "Ripple shader", "TransitionRipple"},
	{fluidui.TransitionCustom, "Custom shader", "TransitionCustom"},
}

func (e *Editor) effectFields() []fluidui.Element {
	choices := make([]fluidui.SelectOption, 0, len(effectChoices))
	for _, choice := range effectChoices {
		choices = append(choices, fluidui.SelectOption{Value: string(choice.effect), Label: choice.label})
	}
	picker := fluidui.NewSelect(fluidui.SelectProps{Options: choices, OnChange: func(value string) {
		e.changeComponent(func(s *fluidui.ComponentTransitionSpec) {
			s.Effect = fluidui.TransitionEffect(value)
			if s.Effect == fluidui.TransitionCustom && s.Shader == nil {
				s.Shader = &fluidui.TransitionShader{Name: "Custom", Source: defaultShaderSource}
			}
		})
	}}).ID(e.id + "-effect")
	e.controls["effect"] = picker.Widget
	items := []fluidui.Element{e.field("effect", "Effect", picker)}
	for _, field := range effectNumbers {
		f := field
		items = append(items, e.valueNumber(f.key, f.label, f.low, f.high, f.step, func() float64 { s, _ := e.ComponentSettings(e.selected); return f.get(s) }, func(value float64) { e.changeComponent(func(s *fluidui.ComponentTransitionSpec) { f.set(s, value) }) }))
	}
	return append(items, e.shaderFields())
}

var effectNumbers = []struct {
	key, label      string
	low, high, step float64
	get             func(fluidui.ComponentTransitionSpec) float64
	set             func(*fluidui.ComponentTransitionSpec, float64)
}{
	{"distance", "Distance · px", 0, 600, 4, func(s fluidui.ComponentTransitionSpec) float64 { return s.Distance }, func(s *fluidui.ComponentTransitionSpec, v float64) { s.Distance = v }},
	{"scale", "Start scale", .05, 2, .05, func(s fluidui.ComponentTransitionSpec) float64 { return s.Scale }, func(s *fluidui.ComponentTransitionSpec, v float64) { s.Scale = v }},
	{"blur", "Blur · px", 0, 32, 1, func(s fluidui.ComponentTransitionSpec) float64 { return s.Blur }, func(s *fluidui.ComponentTransitionSpec, v float64) { s.Blur = v }},
	{"angle", "Angle · °", -360, 360, 15, func(s fluidui.ComponentTransitionSpec) float64 { return s.Angle }, func(s *fluidui.ComponentTransitionSpec, v float64) { s.Angle = v }},
	{"softness", "Softness", 0, 1, .02, func(s fluidui.ComponentTransitionSpec) float64 { return s.Softness }, func(s *fluidui.ComponentTransitionSpec, v float64) { s.Softness = v }},
}

func (e *Editor) refreshEffects(valid bool) {
	appearance := e.channel == AppearanceChannel
	spec, _ := e.ComponentSettings(e.selected)
	e.sections["effect"].Hidden = !appearance
	e.controls["effect"].Choice = string(spec.Effect)
	e.controls["effect"].Disabled = !valid
	for _, field := range effectNumbers {
		show := false
		switch field.key {
		case "distance":
			show = spec.Effect == fluidui.TransitionSlide || spec.Effect == fluidui.TransitionRipple || spec.Effect == fluidui.TransitionPixelate
		case "scale":
			show = spec.Effect == fluidui.TransitionScale
		case "blur":
			show = spec.Effect == fluidui.TransitionBlur
		case "angle":
			show = spec.Effect == fluidui.TransitionSlide || spec.Effect == fluidui.TransitionWipe
		case "softness":
			show = spec.Effect == fluidui.TransitionWipe || spec.Effect == fluidui.TransitionIris || spec.Effect == fluidui.TransitionDissolve
		}
		label := field.label
		if field.key == "distance" {
			if spec.Effect == fluidui.TransitionPixelate {
				label = "Block size · px"
			}
			if spec.Effect == fluidui.TransitionRipple {
				label = "Amplitude · px"
			}
		}
		e.controls[field.key+"-label"].Text = label
		e.fields[field.key].Accessibility.Label = stringPtr(label)
		e.sections[field.key].Hidden = !appearance || !show
		e.controls[field.key].Disabled = !valid
		e.fields[field.key].Text = strconv.FormatFloat(field.get(spec), 'f', -1, 64)
		e.fields[field.key].Invalid = false
	}
}

func (e *Editor) componentCode() string {
	spec, ok := e.ComponentSettings(e.selected)
	if !ok {
		return "// Attach an application layout."
	}
	name := "TransitionNone"
	for _, choice := range effectChoices {
		if choice.effect == spec.Effect {
			name = choice.name
			break
		}
	}
	lines := []string{"app.ConfigureComponentTransition(", fmt.Sprintf("  %q,", e.selected), "  fluidui.ComponentTransitionSpec{", "    Effect: ui." + name + ",", "    Timing: fluidui.Transition{"}
	if spring := spec.Timing.Spring; spring != nil {
		lines = append(lines, "      Spring: &animations.Spring{", fmt.Sprintf("        Stiffness: %g,", spring.Stiffness), fmt.Sprintf("        Damping: %g,", spring.Damping), fmt.Sprintf("        Mass: %g,", spring.Mass), fmt.Sprintf("        Velocity: %g,", spring.Velocity), fmt.Sprintf("        RestDelta: %g,", spring.RestDelta), fmt.Sprintf("        RestSpeed: %g,", spring.RestSpeed), "      },")
	} else {
		easing := "EaseOut"
		if int(spec.Timing.Easing) < len(easeNames) {
			easing = easeNames[spec.Timing.Easing]
		}
		lines = append(lines, fmt.Sprintf("      Duration: %g,", spec.Timing.Duration), "      Easing: ui."+easing+",")
	}
	lines = append(lines, "    },")
	for _, field := range effectNumbers {
		value := field.get(spec)
		if value != 0 {
			name := strings.ToUpper(field.key[:1]) + field.key[1:]
			lines = append(lines, fmt.Sprintf("    %s: %g,", name, value))
		}
	}
	if spec.Shader != nil {
		lines = append(lines, "    Shader: &fluidui.TransitionShader{", fmt.Sprintf("      Name: %q,", spec.Shader.Name), fmt.Sprintf("      Source: %q,", spec.Shader.Source), fmt.Sprintf("      Parameters: [4]float32{%g, %g, %g, %g},", spec.Shader.Parameters[0], spec.Shader.Parameters[1], spec.Shader.Parameters[2], spec.Shader.Parameters[3]), "    },")
	}
	return strings.Join(append(lines, "  },", ")"), "\n")
}

func (e *Editor) visibilityControls() fluidui.Element {
	button := func(key, label string, visible bool) fluidui.Element {
		value := fluidui.NewButton(label, fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			if _, err := e.attachedWidget(e.selected); err != nil {
				e.fail(err)
				return
			}
			if err := e.attached.app.SetComponentVisible(e.selected, visible); err != nil {
				e.fail(err)
			}
		}}).ID(e.id + "-" + key).WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(32)})
		e.controls[key] = value.Widget
		return value
	}
	row := fluidui.NewFlex(fluidui.FlexStyle{Gap: 6, NoShrink: true}, button("show", "Show", true), button("hide", "Hide", false)).ID(e.id + "-visibility")
	e.sections["visibility"] = row.Widget
	return row
}
