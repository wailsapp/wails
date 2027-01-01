package fluiduidemo

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const transitionShaderExample = `func Transition(uv vec2, progress float, params vec4, clr vec4) vec4 {
    edge := uv.x + sin(uv.y*12.0)*params.x;
    mask := 1.0-smoothstep(progress-0.08, progress+0.08, edge);
    return clr * mask;
}`

func (s *transitionStudy) buildEffectLab() fluidui.Element {
	theme := ApplicationTheme(s.demo.Dark)
	card := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(280), Height: fluidui.Px(176), NoShrink: true, Padding: fluidui.AllEdges(20), Gap: 12},
		studioText("transition-effect-title", "Project details", 16, 600, false),
		fluidui.NewInput(fluidui.InputProps{Value: "Field research", Placeholder: "Project name"}).ID("transition-effect-input"),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter}, fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("transition-effect-check"), studioText("transition-effect-check-label", "Keep a local draft", 12, 400, false).For("transition-effect-check")).ID("transition-effect-check-row")).ID("transition-effect-card")
	card.Widget.Surface = &fluidui.SurfaceStyle{Radius: 24, Fill: fluidui.Paint{Color: theme.Card}, Border: fluidui.Paint{Color: theme.Border}, BorderWidth: 1}
	s.effectCard = card.Widget
	label := "Project details card"
	card.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: &label}
	action := func(id, label string, fn func()) fluidui.Element {
		return fluidui.NewButton(label, fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: fn}).ID(id).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(32), NoShrink: true})
	}
	controls := fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap, NoShrink: true},
		action("transition-lab-replay", "Replay effect", func() { s.reportTransition(s.demo.UI.ReplayComponentTransition(card.Widget.ID)) }),
		action("transition-lab-morph", "Morph shape", s.morphCard),
		action("transition-lab-shader", "Shader demo", func() {
			spec := fluidui.ComponentTransitionSpec{Effect: fluidui.TransitionCustom, Timing: fluidui.Transition{Duration: .65, Easing: fluidui.EaseInOut}, Shader: &fluidui.TransitionShader{Name: "Soft wave", Source: transitionShaderExample, Parameters: [4]float32{.06}}}
			if err := s.demo.UI.ConfigureComponentTransition(card.Widget.ID, spec); err != nil {
				s.reportTransition(err)
				return
			}
			s.reportTransition(s.demo.UI.ReplayComponentTransition(card.Widget.ID))
			_ = s.editor.Refresh()
			s.editor.SetTarget(card.Widget.ID)
			s.editor.SetChannel(transitioneditor.AppearanceChannel)
		})).ID("transition-lab-actions")
	lab := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, NoShrink: true, MinHeight: fluidui.Px(0), Gap: 14},
		studioText("transition-lab-label", "COMPONENT LAB", 10, 600, true), controls,
		studioText("transition-lab-hint", "Edit this card while changing its shape or appearance.", 12, 400, true), card).ID("transition-lab")
	return lab
}

func (s *transitionStudy) reportTransition(err error) {
	if err != nil {
		s.status.Text = err.Error()
	} else {
		s.status.Text = "Transition applied · live controls and draft retained"
	}
}

func (s *transitionStudy) morphCard() {
	target, err := s.demo.UI.CaptureComponentMorph(s.effectCard.ID)
	if err != nil {
		s.reportTransition(err)
		return
	}
	s.cardExpanded = !s.cardExpanded
	for i := range target.Parts {
		part := &target.Parts[i]
		if part.ID != s.effectCard.ID {
			continue
		}
		theme := ApplicationTheme(s.demo.Dark)
		part.Surface.Fill.Color = theme.Card
		part.Surface.Border.Color = theme.Border
		if s.cardExpanded {
			part.Flex.Width = fluidui.Percent(100)
			part.Flex.Height = fluidui.Px(240)
			part.Flex.Padding = fluidui.AllEdges(28)
			part.Flex.Gap = 20
			part.Surface.Radius = 10
			part.Surface.Fill.Color = theme.Accent
		} else {
			part.Flex.Width = fluidui.Px(280)
			part.Flex.Height = fluidui.Px(176)
			part.Flex.Padding = fluidui.AllEdges(20)
			part.Flex.Gap = 12
			part.Surface.Radius = 24
		}
	}
	timing := fluidui.Transition{Duration: .38, Easing: fluidui.EaseInOut}
	if configured, ok := s.editor.Settings(s.effectCard.ID); ok && (configured.Duration > 0 || configured.Spring != nil) {
		timing = configured
	}
	s.reportTransition(s.demo.UI.MorphComponent(s.effectCard.ID, target, timing))
}
