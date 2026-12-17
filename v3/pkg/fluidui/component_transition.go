package fluidui

import (
	"errors"
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// TransitionEffect selects how a retained component enters or leaves. These
// effects compose with ordinary widget motion; they never recreate its children.
type TransitionEffect string

const (
	TransitionNone     TransitionEffect = "none"
	TransitionFade     TransitionEffect = "fade"
	TransitionSlide    TransitionEffect = "slide"
	TransitionScale    TransitionEffect = "scale"
	TransitionBlur     TransitionEffect = "blur"
	TransitionWipe     TransitionEffect = "wipe"
	TransitionIris     TransitionEffect = "iris"
	TransitionDissolve TransitionEffect = "dissolve"
	TransitionPixelate TransitionEffect = "pixelate"
	TransitionRipple   TransitionEffect = "ripple"
	TransitionCustom   TransitionEffect = "custom"
)

type ComponentTransitionSpec struct {
	Effect TransitionEffect
	Timing Transition
	// Distance is in logical pixels; Angle is in degrees. Zero amounts choose
	// restrained defaults: 20px slide, .94 scale, 8px blur, .025 mask softness.
	Distance, Scale, Blur, Angle, Softness float64
	Shader                                 *TransitionShader
}

// TransitionShader is a GPU transition function, written in Kage:
// func Transition(uv vec2, progress float, params vec4, colour vec4) vec4.
// UV spans the capture rectangle; colour and the return value are premultiplied.
// Configuration copies this value. Compile it through the host before applying.
type TransitionShader struct {
	Name, Source string
	Parameters   [4]float32
}

type TransitionShaderEffect struct {
	Effect                     TransitionEffect
	Progress, Amount, Softness float64
	Shader                     *TransitionShader
}

type componentVisualState struct {
	progress          tween
	visible, wasInert bool
}

// TransitionTarget describes a retained node, including hidden nodes. Timing
// is the configured layout timing, before reduced motion or resize snapping.
type TransitionTarget struct {
	ID, Parent, Label string
	Kind              Kind
	Timing            Transition
}

func (ui *UI) TransitionTargets(root string) ([]TransitionTarget, error) {
	if root != "" && ui.byID[root] == nil {
		return nil, fmt.Errorf("unknown transition root %q", root)
	}
	var result []TransitionTarget
	for _, w := range ui.widgets {
		if root != "" && !ui.descendant(w, root) {
			continue
		}
		timing := Transition{}
		if ui.Motion != nil {
			timing = ui.Motion.Layout
		}
		if group := ui.layoutGroup(w); group != nil {
			timing = *group
		}
		if w.LayoutTransition != nil {
			timing = *w.LayoutTransition
		}
		label := w.Text
		if w.Password {
			label = ""
		}
		if w.Accessibility != nil && w.Accessibility.Label != nil {
			label = *w.Accessibility.Label
		}
		if label == "" {
			label = w.ID
		}
		result = append(result, TransitionTarget{ID: w.ID, Parent: w.Parent, Label: label, Kind: w.Kind, Timing: copyTiming(timing)})
	}
	return result, nil
}

func copyTiming(t Transition) Transition {
	if t.Spring != nil {
		s := *t.Spring
		t.Spring = &s
	}
	return t
}

func copyComponentTransition(s ComponentTransitionSpec) ComponentTransitionSpec {
	s.Timing = copyTiming(s.Timing)
	if s.Shader != nil {
		shader := *s.Shader
		s.Shader = &shader
	}
	return s
}

func validateComponentTransition(s ComponentTransitionSpec) error {
	switch s.Effect {
	case "", TransitionNone, TransitionFade, TransitionSlide, TransitionScale, TransitionBlur, TransitionWipe, TransitionIris, TransitionDissolve, TransitionPixelate, TransitionRipple, TransitionCustom:
	default:
		return fmt.Errorf("unknown component transition %q", s.Effect)
	}
	if err := validateTransition(&s.Timing); err != nil {
		return err
	}
	for _, v := range []float64{s.Distance, s.Scale, s.Blur, s.Angle, s.Softness} {
		if !finite(v) || math.Abs(v) > 1e6 {
			return fmt.Errorf("transition amounts must be finite and bounded")
		}
	}
	if s.Scale < 0 || s.Scale > 4 || s.Blur < 0 || s.Blur > 64 || s.Softness < 0 || s.Softness > 1 {
		return fmt.Errorf("transition scale, blur or softness out of range")
	}
	if s.Effect == TransitionCustom {
		if s.Shader == nil || len(s.Shader.Source) == 0 || len(s.Shader.Source) > 65536 {
			return fmt.Errorf("custom transition needs shader source (maximum 64 KiB)")
		}
		for _, v := range s.Shader.Parameters {
			if !finite(float64(v)) {
				return fmt.Errorf("shader parameters must be finite")
			}
		}
	}
	return nil
}

// SetTransitionShaderValidator installs the GPU's compiler for custom transition shaders,
// and compiles those given to widgets before there was one. One that does not compile
// falls back to a fade, and the error names its widget.
func (ui *UI) SetTransitionShaderValidator(validate func(*TransitionShader) error) error {
	ui.TransitionShaderValidator = validate
	unchecked := ui.uncheckedShaders
	ui.uncheckedShaders = nil
	var errs []error
	for _, id := range unchecked {
		w := ui.byID[id]
		if w == nil || w.ComponentTransition == nil || w.ComponentTransition.Effect != TransitionCustom {
			continue
		}
		if err := validate(w.ComponentTransition.Shader); err != nil {
			w.ComponentTransition.Effect, w.ComponentTransition.Shader = TransitionFade, nil
			errs = append(errs, fmt.Errorf("widget %q: %w", id, err))
		}
	}
	return errors.Join(errs...)
}

func (ui *UI) ConfigureComponentTransition(id string, spec ComponentTransitionSpec) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if err := validateComponentTransition(spec); err != nil {
		return err
	}
	if spec.Effect == TransitionCustom {
		if ui.TransitionShaderValidator == nil {
			// A window's first content is built before its GPU is ready to compile. The
			// shader is checked when it is: see SetTransitionShaderValidator.
			ui.uncheckedShaders = append(ui.uncheckedShaders, id)
		} else if err := ui.TransitionShaderValidator(spec.Shader); err != nil {
			return err
		}
	}
	spec = copyComponentTransition(spec)
	w.ComponentTransition = &spec
	if w.componentVisual == nil {
		w.componentVisual = &componentVisualState{visible: true, wasInert: w.Inert}
		w.componentVisual.progress.step(1, ui.AnimationTime, spec.Timing)
	}
	return nil
}

func (ui *UI) ComponentTransitionFor(id string) (ComponentTransitionSpec, bool) {
	w := ui.byID[id]
	if w == nil || w.ComponentTransition == nil {
		return ComponentTransitionSpec{}, false
	}
	return copyComponentTransition(*w.ComponentTransition), true
}

func (ui *UI) ClearComponentTransition(id string) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if w.componentVisual != nil && !w.componentVisual.visible {
		w.Inert = w.componentVisual.wasInert
	}
	w.ComponentTransition, w.componentVisual = nil, nil
	return nil
}

// SetComponentVisible animates presence while retaining layout space, editing
// state and child identities. A disappearing subtree becomes inert immediately.
// Reflow is explicit: change Flex styles or use MorphComponent alongside it.
func (ui *UI) SetComponentVisible(id string, visible bool) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if w.ComponentTransition == nil {
		return fmt.Errorf("widget %q has no component transition", id)
	}
	if w.componentVisual == nil {
		if err := ui.ConfigureComponentTransition(id, *w.ComponentTransition); err != nil {
			return err
		}
	}
	state := w.componentVisual
	if state.visible == visible {
		return nil
	}
	state.visible = visible
	if !visible {
		state.wasInert = w.Inert
		w.Inert = true
		if focused := ui.byID[ui.focused]; focused != nil && ui.descendant(focused, id) {
			ui.setFocus(nil, false)
		}
	} else {
		w.Inert = state.wasInert
	}
	ui.stepComponentTransition(w)
	return nil
}

// ReplayComponentTransition plays a component's transition in from the start. Call it
// on the UI thread.
func (ui *UI) ReplayComponentTransition(id string) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if w.ComponentTransition == nil {
		return fmt.Errorf("widget %q has no component transition", id)
	}
	if w.componentVisual == nil {
		if err := ui.ConfigureComponentTransition(id, *w.ComponentTransition); err != nil {
			return err
		}
	}
	state := w.componentVisual
	if !state.visible {
		w.Inert = state.wasInert
	}
	state.visible = true
	state.progress = tween{}
	state.progress.step(0, ui.AnimationTime, w.ComponentTransition.Timing)
	ui.stepComponentTransition(w)
	return nil
}

func (ui *UI) stepComponentTransition(w *Widget) bool {
	if w.ComponentTransition == nil {
		return false
	}
	if w.componentVisual == nil {
		w.componentVisual = &componentVisualState{visible: true, wasInert: w.Inert}
		w.componentVisual.progress.step(1, ui.AnimationTime, w.ComponentTransition.Timing)
	}
	timing := w.ComponentTransition.Timing
	if ui.ReducedMotion || w.ComponentTransition.Effect == TransitionNone || w.ComponentTransition.Effect == "" {
		timing = Transition{}
	}
	return w.componentVisual.progress.step(boolFloat(w.componentVisual.visible), ui.AnimationTime, timing)
}

func (w *Widget) componentProgress() float64 {
	if w.componentVisual == nil {
		return 1
	}
	return clamp(w.componentVisual.progress.value, 0, 1)
}

func (w *Widget) componentTransform(t Transform, bounds Rect) Transform {
	if w.ComponentTransition == nil {
		return t
	}
	return transitionTransform(w.ComponentTransition, w.componentProgress(), t, bounds)
}

// transitionTransform is what effect s does to t at progress p, from 0 hidden to 1 shown.
func transitionTransform(s *ComponentTransitionSpec, p float64, t Transform, bounds Rect) Transform {
	if p >= 1 {
		return t
	}
	switch s.Effect {
	case TransitionSlide:
		distance := s.Distance
		if distance == 0 {
			distance = 20
		}
		angle := s.Angle * math.Pi / 180
		t.X += (1 - p) * distance * math.Cos(angle)
		t.Y += (1 - p) * distance * math.Sin(angle)
	case TransitionScale:
		scale := s.Scale
		if scale == 0 {
			scale = .94
		}
		sx, sy := t.scales()
		factor := scale + (1-scale)*p
		dx, dy := (.5-t.OriginX)*bounds.W*(1-factor), (.5-t.OriginY)*bounds.H*(1-factor)
		sn, cs := math.Sincos(t.Rotation)
		t.X += cs*sx*dx - sn*sy*dy
		t.Y += sn*sx*dx + cs*sy*dy
		t.ScaleX, t.ScaleY = sx*factor, sy*factor
	}
	return t
}

func (w *Widget) componentComposition(alpha float64, wipe *animations.Wipe, filter Filter) (float64, *animations.Wipe, Filter, *TransitionShaderEffect) {
	if w.ComponentTransition == nil {
		return alpha, wipe, filter, nil
	}
	return transitionComposition(w.ComponentTransition, w.componentProgress(), alpha, wipe, filter)
}

// transitionComposition is the opacity, wipe, filter or shader effect s gives at
// progress p, from 0 hidden to 1 shown.
func transitionComposition(s *ComponentTransitionSpec, p, alpha float64, wipe *animations.Wipe, filter Filter) (float64, *animations.Wipe, Filter, *TransitionShaderEffect) {
	if p >= 1 {
		return alpha, wipe, filter, nil
	}
	if p <= 0 {
		return 0, wipe, filter, nil
	}
	soft := s.Softness
	if soft == 0 {
		soft = .025
	}
	switch s.Effect {
	case TransitionFade, TransitionSlide, TransitionScale:
		alpha *= p
	case TransitionBlur:
		blur := s.Blur
		if blur == 0 {
			blur = 8
		}
		filter = filter.WithBlur(blur * (1 - p))
		alpha *= p
	case TransitionWipe, TransitionIris:
		shape := animations.WipeRect
		if s.Effect == TransitionIris {
			shape = animations.WipeCircle
		}
		wipe = &animations.Wipe{Shape: shape, Progress: p, Angle: s.Angle, Softness: soft, OriginX: .5, OriginY: .5}
	case TransitionDissolve, TransitionPixelate, TransitionRipple, TransitionCustom:
		amount := s.Distance
		if amount == 0 {
			amount = 20
		}
		return alpha, wipe, filter, &TransitionShaderEffect{Effect: s.Effect, Progress: p, Amount: amount, Softness: soft, Shader: s.Shader}
	}
	return alpha, wipe, filter, nil
}
