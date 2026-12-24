package fluidui

import (
	"errors"
	"fmt"
)

// WithAnimationPreset plays a named preset, such as fadeInUp or bounce, as the
// element enters. AnimationPresetNames lists them, and options change their timing. A
// name that is not a preset is an error from AddTree.
func (e Element) WithAnimationPreset(name string, options ...AnimationPresetOptions) Element {
	var chosen AnimationPresetOptions
	if len(options) > 0 {
		chosen = options[0]
	}
	spec, ok := AnimationPresetWith(name, chosen)
	if !ok {
		e.err = errors.Join(e.err, fmt.Errorf("no animation preset %q: AnimationPresetNames lists them", name))
		return e
	}
	return e.WithMotion(spec)
}

// WithComponentTransition gives the element a way in and out that works on what it has
// painted: a fade, a wipe, an iris, a ripple or a shader of your own. BindVisible and
// UI.SetComponentVisible then play it, and the element keeps its place in the layout.
// A custom shader is compiled when it is first used.
func (e Element) WithComponentTransition(spec ComponentTransitionSpec) Element {
	if e.Widget != nil {
		spec = copyComponentTransition(spec)
		e.Widget.ComponentTransition = &spec
	}
	return e
}

// WithPresence times how an overlay opens and closes, in place of the skin's timing.
func (e Element) WithPresence(timing Transition) Element {
	if e.Widget != nil {
		e.Widget.Presence = &timing
	}
	return e
}

// WithSurface paints a fill, border, radius and shadows behind the element. A morph
// animates all of them.
func (e Element) WithSurface(style SurfaceStyle) Element {
	if e.Widget != nil {
		e.Widget.Surface, e.Widget.SurfaceParts = &style, 0
	}
	return e
}

// WithGlass makes the element a pane of liquid glass, which refracts what was painted
// behind it. A backend with no backdrop support, and reduced transparency, paint an
// opaque themed surface instead.
func (e Element) WithGlass(options GlassOptions) Element {
	if e.Widget != nil {
		e.Widget.Glass = &options
	}
	return e
}

// WithTransform moves, scales or rotates the element and its children without changing
// the layout. A change to Widget.Transform animates with timing, or the skin's layout
// timing if timing is zero.
func (e Element) WithTransform(transform Transform, timing ...Transition) Element {
	if e.Widget != nil {
		e.Widget.Transform = &transform
		if len(timing) > 0 {
			e.Widget.TransformTransition = &timing[0]
		}
	}
	return e
}

// OnFrame calls step once a frame for as long as the element is on screen, with the
// window's animation time in seconds, for what paints from a clock. Return true to
// have the frame painted. With reduced motion, or while the element is hidden, it does
// not run and the window sleeps, so a paint function has to be right without it:
//
//	var now float64
//	fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
//		r.MotionField(b, fluidui.MotionField{Shape: "helix", Time: now})
//	}).OnFrame(func(seconds float64) bool {
//		now = seconds
//		return true
//	})
func (e Element) OnFrame(step func(seconds float64) bool) Element {
	if e.Widget == nil || step == nil {
		return e
	}
	previous, previousPending := e.Widget.OnStep, e.Widget.OnStepPending
	widget := e.Widget
	var screen *UI // known from the first step, which follows the element being added
	e.Widget.OnStep = func(view *UI, w *Widget) bool {
		screen, widget = view, w
		changed := previous != nil && previous(view, w)
		if view.ReducedMotion || !view.Visible(w.ID) {
			return changed
		}
		return step(view.AnimationTime) || changed
	}
	// Without this the window would go on drawing for an element nobody can see.
	e.Widget.OnStepPending = func() bool {
		if screen == nil || previous != nil && (previousPending == nil || previousPending()) {
			return true
		}
		return !screen.ReducedMotion && screen.Visible(widget.ID)
	}
	return e
}

// WithMorphStates gives the element named looks. See MorphStates.
func (e Element) WithMorphStates(states MorphStates) Element {
	if e.Widget != nil {
		e.Widget.pendingBinds = append(e.Widget.pendingBinds, func(view *UI, id string) error {
			return view.RegisterMorphStates(id, states)
		})
	}
	return e
}

// BindMorphState says which of its MorphStates the element is in, one way. An empty
// value is the initial state. Setting r morphs the element there.
func (e Element) BindMorphState(r Ref[string]) Element {
	return bindElement(e, r, Target[string]{Name: "morph state", Later: true})
}

// BindMotionVariant says which of MotionSpec.Variants the element shows, one way. An
// empty value goes back to Animate. Call it after WithMotion.
func (e Element) BindMotionVariant(r Ref[string]) Element {
	return bindElement(e, r, Target[string]{Name: "motion variant", Later: true})
}
