package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"sort"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// MotionSpec opts a widget into declarative motion. It animates presentation
// only: layout, hit testing and accessibility remain at the widget's normal
// bounds, exactly like the existing Transform support.
//
// Initial and Animate are renderer-neutral property sets. Unspecified
// properties sample at their visual identity, so the common entrance is:
//
//	w.Motion = &fluidui.MotionSpec{
//	    Initial:    animations.NewProps().WithOpacity(0).WithY(24),
//	    Animate:    animations.NewProps().WithOpacity(1),
//	    Transition: animations.TweenTransition(.35, animations.EaseOut),
//	}
//
// MotionSpec overrides Widget.Transform and Widget.TransformTransition while it
// is active. Opacity multiplies Widget.Opacity. A Wipe in the active property
// set is passed to the shared compositor, so it also works for HTML surfaces
// that paint through the same renderer.
type MotionSpec struct {
	Initial animations.Props
	Animate animations.Props
	// Exit animates a subtree on its way out: UI.RemoveAnimated removes it at the
	// end, and BindVisible hides it. Remove is immediate, and so is everything
	// when no exit is set. ExitKeyframes takes the place of Exit for more than two
	// stops, and ExitPreset fills it in from a named preset.
	Exit          animations.Props
	ExitKeyframes []animations.Keyframe
	// ExitTransition times the exit. Zero uses Transition, without its delay or
	// repeat: an exit that repeated would never end.
	ExitTransition animations.Transition
	// WhileHover, WhileTap and WhileFocus overlay Animate when the matching
	// pointer or focus state is active. Hover and tap work on anything, and count
	// the pointer being over what is inside the widget.
	WhileHover  animations.Props
	WhileTap    animations.Props
	WhileFocus  animations.Props
	WhileInView animations.Props
	WhileDrag   animations.Props
	// InViewThreshold is the minimum visible fraction in [0,1] that activates
	// WhileInView. Zero uses 1%; a widget with no scroll ancestor uses the UI
	// viewport.
	InViewThreshold float64
	Transition      animations.Transition
	// Delay is added to Transition.Delay for the initial entrance.
	Delay float64
	// Variants provide named property sets. InitialVariant, AnimateVariant and
	// ExitVariant select them; UI.SetMotionVariant switches the persistent
	// state at runtime.
	Variants       animations.Variants
	InitialVariant string
	AnimateVariant string
	ExitVariant    string
	// Keyframes optionally replaces the two-stop entrance with a multi-stop
	// animation. Gesture changes still retarget with a normal tween.
	Keyframes []animations.Keyframe
	// Drag follows a captured pointer and settles back to the declarative
	// target on release. Nil leaves pointer capture to the application.
	Drag *DragMotion
	// Text animates the widget's own text per grapheme, word or line.
	Text *TextMotion
}

// DragAxis selects which pointer axes move a dragged widget.
type DragAxis uint8

const (
	DragBoth DragAxis = iota
	DragHorizontal
	DragVertical
)

// DragConstraints bounds the offset from the drag's base position. Nil leaves
// the widget unbounded within the window.
type DragConstraints struct {
	Left, Right, Top, Bottom float64
}

// DragMotion opts a widget into pointer dragging. Elastic is the fraction of
// an out-of-bounds drag that remains visible (0 hard-clamps). SnapBack animates
// back to the declarative target on release; Momentum seeds the release spring
// with the pointer's recent velocity.
type DragMotion struct {
	Axis        DragAxis
	Constraints *DragConstraints
	Elastic     float64
	SnapBack    bool
	Momentum    bool
	Transition  animations.Transition
}

// TextMotion animates text units independently with a stagger. Split defaults
// to graphemes; set SplitWords or SplitLines for larger units. From and To are
// per-unit property sets; translations, scale, rotation and opacity are used.
type TextMotion struct {
	Split      animations.SplitMode
	From, To   animations.Props
	Keyframes  []animations.Keyframe
	Transition animations.Transition
	Stagger    float64
	Delay      float64
	Reverse    bool
}

func (t TextMotion) splitMode() animations.SplitMode {
	if t.Split == animations.SplitNone {
		return animations.SplitGraphemes
	}
	return t.Split
}

// textMotionState samples one widget's text animation during paint. One runner
// is retained per animation unit: paint can reuse a retained GPU frame without
// rebuilding spring or keyframe state for every glyph.
type textMotionState struct {
	spec        *TextMotion
	label       string
	units       []animations.Unit
	runners     []*animations.Runner
	started     float64
	now         float64
	duration    float64
	initialized bool
	settled     bool
}

func textAnimation(spec *TextMotion) animations.Animation {
	if len(spec.Keyframes) > 0 {
		return animations.KeyframeAnimation(spec.Transition, spec.Keyframes...)
	}
	return animations.Tween(spec.From, spec.To, spec.Transition)
}

// TextUnitStyle implements TextEffect for the widget's current text. The label
// is supplied by the renderer; byteOffset identifies the shaped cluster.
func (t *textMotionState) TextUnitStyle(label string, byteOffset int) (Transform, float64, bool) {
	if t.spec == nil || byteOffset < 0 {
		return Transform{}, 1, false
	}
	if label != t.label {
		t.label = label
		t.units = animations.Split(label, t.spec.splitMode())
		t.runners = nil
	}
	index := sort.Search(len(t.units), func(i int) bool { return t.units[i].End > byteOffset })
	if index >= len(t.units) || t.units[index].Start > byteOffset || index >= len(t.runners) {
		return Transform{}, 1, false
	}
	props, _ := t.runners[index].Step(t.now)
	resolved := props.Resolved()
	return Transform{
		X: resolved.X, Y: resolved.Y,
		ScaleX: resolved.ScaleX, ScaleY: resolved.ScaleY,
		Rotation: resolved.Rotate * math.Pi / 180,
		OriginX:  resolved.OriginX, OriginY: resolved.OriginY,
	}, resolved.Opacity, true
}

func textDuration(spec *TextMotion, count int) float64 {
	if spec == nil || count <= 0 {
		return 0
	}
	animation := textAnimation(spec)
	d := animation.Duration()
	if d < 0 {
		return -1
	}
	each := math.Max(0, spec.Stagger)
	return math.Max(0, spec.Delay) + each*float64(max(0, count-1)) + d
}

// motionState is the per-widget runtime for MotionSpec.
type motionState struct {
	runner       *animations.Runner
	value        animations.Props
	target       animations.Props
	started      float64
	initialized  bool
	applied      bool
	hasTransform bool
	exiting      bool
	exitDone     bool
	exitHide     bool
	exitWasInert bool
	variant      string
	targetDelay  float64
	dragging     bool
	dragPointerX float64
	dragPointerY float64
	dragBaseX    float64
	dragBaseY    float64
	dragLastX    float64
	dragLastY    float64
	dragLastTime float64
	dragVX       float64
	dragVY       float64
	text         textMotionState
}

func (ui *UI) motionEffects(w *Widget) *motionState {
	if w.effects == nil {
		w.effects = &widgetEffects{}
	}
	return &w.effects.motion
}

func motionEnabled(w *Widget) bool { return w != nil && w.Motion != nil }

func dragClamp(v, low, high, elastic float64) float64 {
	if v < low {
		return low - (low-v)*elastic
	}
	if v > high {
		return high + (v-high)*elastic
	}
	return v
}

func keyframesHaveTransform(frames []animations.Keyframe) bool {
	for _, frame := range frames {
		if frame.Props.HasTransform() {
			return true
		}
	}
	return false
}

func (ui *UI) motionTarget(w *Widget, state *motionState) animations.Props {
	spec := w.Motion
	target := spec.Animate
	if frames := spec.Keyframes; len(frames) > 0 && !target.HasAny() {
		target = frames[len(frames)-1].Props // (where a preset ends is where it rests)
	}
	if state.variant != "" {
		target = target.Merge(spec.Variants.Resolve(state.variant))
	} else if spec.AnimateVariant != "" {
		target = target.Merge(spec.Variants.Resolve(spec.AnimateVariant))
	}
	enabled := ui.enabled(w) && ui.visible(w)
	// A card is hovered while the pointer is over what is in it.
	within := func(id string) bool { return id != "" && ui.descendant(ui.byID[id], w.ID) }
	if enabled && spec.WhileHover.HasAny() && within(ui.hover) {
		target = target.Merge(spec.WhileHover)
	}
	if enabled && spec.WhileTap.HasAny() && ui.pointerPressed && within(ui.captured) && within(ui.hover) {
		target = target.Merge(spec.WhileTap)
	}
	focused := ui.focused == w.ID && (ui.focusVisible || w.Kind == InputKind || w.Kind == TextareaKind || w.Kind == TimePickerKind)
	if enabled && spec.WhileFocus.HasAny() && focused {
		target = target.Merge(spec.WhileFocus)
	}
	if enabled && spec.WhileInView.HasAny() && ui.motionInView(w, spec.InViewThreshold) {
		target = target.Merge(spec.WhileInView)
	}
	return target
}

// motionPending keeps delayed and repeating tracks alive, but lets a completed
// declarative state sleep until input or an application update retargets it.
func (ui *UI) motionPending(w *Widget) bool {
	if !motionEnabled(w) || ui.ReducedMotion {
		return false
	}
	if w.effects == nil || !w.effects.motion.initialized {
		return true
	}
	state := &w.effects.motion
	if state.exiting {
		return !state.exitDone
	}
	if state.dragging || state.runner != nil && !state.runner.Done() ||
		!ui.motionTarget(w, state).ResolvedEqual(state.target) {
		return true
	}
	text := &state.text
	return w.Motion.Text != nil && (!text.initialized || !text.settled || text.duration < 0 ||
		text.spec != w.Motion.Text || text.label != w.Text)
}

// stepMotion advances one widget's declarative motion. It reports whether
// presentation changed, including the final settling frame.
func (ui *UI) stepMotion(w *Widget) bool {
	if !motionEnabled(w) {
		if w.effects != nil && w.effects.motion.initialized {
			w.effects.motion = motionState{}
			return true
		}
		return false
	}
	spec := w.Motion
	state := ui.motionEffects(w)
	now := ui.AnimationTime
	changed := false
	if state.exiting {
		if ui.ReducedMotion {
			state.value = state.target.Resolved()
			state.runner = nil
		}
		if state.runner == nil {
			state.exitDone = true
			return true
		}
		value, done := state.runner.Step(now)
		if !value.ResolvedEqual(state.value) {
			state.value = value
			changed = true
		}
		if done && !state.exitDone {
			state.exitDone = true
			changed = true
		}
		return changed
	}
	if state.variant == "" {
		state.variant = spec.AnimateVariant
	}
	target := ui.motionTarget(w, state)
	if !state.initialized {
		state.initialized = true
		state.started = now
		initial := spec.Initial
		if !initial.HasAny() && spec.InitialVariant != "" {
			initial = spec.Variants.Resolve(spec.InitialVariant)
		}
		if !initial.HasAny() {
			initial = target
		}
		state.value = initial
		state.target = target
		state.hasTransform = initial.HasTransform() || target.HasTransform() ||
			keyframesHaveTransform(spec.Keyframes) || spec.Drag != nil
		tr := spec.Transition
		tr.Delay += math.Max(0, spec.Delay)
		animation := animations.Tween(initial, target, tr)
		if len(spec.Keyframes) > 0 {
			animation = animations.KeyframeAnimation(tr, spec.Keyframes...)
		}
		if ui.ReducedMotion {
			state.value = target.Resolved()
			state.runner = nil
			if tr.Repeat < 0 {
				state.runner = animations.NewRunner(now, initial, animation)
			}
			state.applied = true
			changed = true
		} else {
			state.runner = animations.NewRunner(now, initial, animation)
			// Sample the first frame in the same update so a first paint does
			// not show the pre-animation identity for keyframe presets.
			value, done := state.runner.Step(now)
			state.value = value
			state.applied = done
			changed = true
		}
	} else if spec.Drag != nil && ui.pointerPressed && ui.captured == w.ID {
		if !state.dragging {
			state.dragging = true
			state.dragPointerX, state.dragPointerY = ui.pointerDownX, ui.pointerDownY
			state.dragBaseX, state.dragBaseY = state.value.Resolved().X, state.value.Resolved().Y
			state.dragLastX, state.dragLastY = ui.pointerX, ui.pointerY
			state.dragLastTime = now
			state.dragVX, state.dragVY = 0, 0
		}
		x, y := state.dragBaseX+ui.pointerX-state.dragPointerX, state.dragBaseY+ui.pointerY-state.dragPointerY
		switch spec.Drag.Axis {
		case DragHorizontal:
			y = state.dragBaseY
		case DragVertical:
			x = state.dragBaseX
		}
		if constraints := spec.Drag.Constraints; constraints != nil {
			elastic := math.Max(0, math.Min(1, spec.Drag.Elastic))
			x = dragClamp(x, state.dragBaseX+constraints.Left, state.dragBaseX+constraints.Right, elastic)
			y = dragClamp(y, state.dragBaseY+constraints.Top, state.dragBaseY+constraints.Bottom, elastic)
		}
		state.value = state.value.Merge(spec.WhileDrag)
		state.value.X, state.value.Y = x, y
		if dt := now - state.dragLastTime; dt > 0 {
			state.dragVX = (x - state.dragLastX) / dt
			state.dragVY = (y - state.dragLastY) / dt
		}
		state.dragLastX, state.dragLastY, state.dragLastTime = x, y, now
		changed = true
		if spec.Text != nil && ui.stepTextMotion(w, spec.Text, now) {
			changed = true
		}
		return changed
	} else if state.dragging && !ui.pointerPressed {
		state.dragging = false
		releaseTarget := ui.motionTarget(w, state)
		if !spec.Drag.SnapBack {
			// Keep the dropped position but restore the non-position
			// WhileDrag properties to the declarative target.
			base := releaseTarget.Resolved()
			dropped := state.value
			dropped.ScaleX, dropped.ScaleY = base.ScaleX, base.ScaleY
			dropped.Rotate, dropped.Opacity = base.Rotate, base.Opacity
			dropped.Blur, dropped.Brightness = base.Blur, base.Brightness
			dropped.Saturation, dropped.Contrast = base.Saturation, base.Contrast
			dropped.Grayscale, dropped.Sepia = base.Grayscale, base.Sepia
			state.value = dropped
			state.runner = nil
			state.target = releaseTarget
			changed = true
		} else {
			tr := spec.Drag.Transition
			if tr.IsZero() {
				tr = spec.Transition
			}
			tr.Delay = 0
			state.runner = animations.NewRunner(now, state.value, animations.Tween(state.value, releaseTarget, tr))
			if spec.Drag.Momentum {
				state.runner.SetInitialVelocity(animations.Props{X: state.dragVX, Y: state.dragVY})
			}
			state.target = releaseTarget
			changed = true
		}
	} else if state.runner == nil {
		if !target.ResolvedEqual(state.target) {
			tr := spec.Transition
			tr.Delay = state.targetDelay
			state.targetDelay = 0
			state.runner = animations.NewRunner(now, state.value, animations.Tween(state.value, target, tr))
			state.target = target
			changed = true
		}
	} else if state.runner != nil {
		if !target.ResolvedEqual(state.target) {
			state.target = target
			state.runner.RetargetWithDelay(now, target, state.targetDelay)
			state.targetDelay = 0
			state.hasTransform = state.hasTransform || target.HasTransform()
			changed = true
		}
		if !ui.ReducedMotion {
			value, done := state.runner.Step(now)
			if !value.Equal(state.value) {
				state.value = value
				changed = true
			}
			if done && !state.applied {
				state.applied = true
				changed = true
			}
		}
	}
	if ui.ReducedMotion {
		if !state.value.ResolvedEqual(target) {
			state.value = target.Resolved()
			changed = true
		}
		// Finite transitions finish immediately. Keep a looping timeline so it
		// can resume at the current time when motion is enabled, like text loops.
		if spec.Transition.Repeat >= 0 {
			state.runner = nil
		}
	}
	if spec.Text != nil {
		if ui.stepTextMotion(w, spec.Text, now) {
			changed = true
		}
	}
	return changed
}

// SetMotionVariant switches a widget's persistent named variant. The next
// StepEffects retargets from the displayed value. An empty name returns to
// MotionSpec.Animate / AnimateVariant.
// SetMotionDelay sets a one-shot delay used the next time the widget's target
// changes. It is the primitive behind staggered variants and choreography.
func (ui *UI) SetMotionDelay(id string, delay float64) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if w.Motion == nil {
		return fmt.Errorf("widget %q has no motion spec", id)
	}
	if math.IsNaN(delay) || math.IsInf(delay, 0) || delay < 0 {
		return fmt.Errorf("motion delay must be finite and nonnegative")
	}
	ui.motionEffects(w).targetDelay = delay
	return nil
}

// StaggerMotionVariants applies a named variant to a list of widgets with
// orchestrated child delays. It returns the first validation error and does not
// partially schedule after that error.
func (ui *UI) StaggerMotionVariants(ids []string, variant string, orchestration animations.Orchestration) error {
	for _, id := range ids {
		w := ui.byID[id]
		if w == nil {
			return fmt.Errorf("unknown widget %q", id)
		}
		if w.Motion == nil {
			return fmt.Errorf("widget %q has no motion spec", id)
		}
		if variant != "" && !w.Motion.Variants.Has(variant) {
			return fmt.Errorf("widget %q has no motion variant %q", id, variant)
		}
	}
	for i, id := range ids {
		ui.motionEffects(ui.byID[id]).targetDelay = orchestration.ChildDelay(i, len(ids))
	}
	for _, id := range ids {
		ui.motionEffects(ui.byID[id]).variant = variant
	}
	return nil
}

func (ui *UI) SetMotionVariant(id, variant string) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if w.Motion == nil {
		return fmt.Errorf("widget %q has no motion spec", id)
	}
	if variant != "" && !w.Motion.Variants.Has(variant) {
		return fmt.Errorf("widget %q has no motion variant %q", id, variant)
	}
	ui.motionEffects(w).variant = variant
	return nil
}

// ReplayMotion plays a widget's entrance again from MotionSpec.Initial, or from
// the first keyframe. Call it on the UI thread, as from OnClick or UI.Post. With
// reduced motion the widget stays at its target.
func (ui *UI) ReplayMotion(id string) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if w.Motion == nil {
		return fmt.Errorf("widget %q has no motion spec", id)
	}
	state := ui.motionEffects(w)
	if state.exiting {
		ui.motionExits = slices.DeleteFunc(ui.motionExits, func(id string) bool { return id == w.ID })
		w.Inert = state.exitWasInert
	}
	*state = motionState{}
	return nil
}

// Animate gives a live widget spec and plays it, which is how to run a preset on
// something already on screen:
//
//	spec, _ := fluidui.AnimationPreset("rubberBand")
//	err := view.Animate("card", spec)
//
// The spec replaces the widget's motion. Call it on the UI thread.
func (ui *UI) Animate(id string, spec *MotionSpec) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if spec == nil {
		return fmt.Errorf("widget %q was given no motion spec", id)
	}
	w.Motion = spec
	return ui.ReplayMotion(id)
}

// hasExit reports whether the spec says how a widget leaves.
func (s *MotionSpec) hasExit() bool {
	return s != nil && (s.Exit.HasAny() || s.ExitVariant != "" || len(s.ExitKeyframes) > 0)
}

// ExitPreset uses a named preset, such as fadeOutDown, as the way out, with the
// timing of a preset from AnimationPresetWith. It returns the spec, or nil if there
// is no preset of that name.
func (s *MotionSpec) ExitPreset(name string, options AnimationPresetOptions) *MotionSpec {
	preset, ok := AnimationPresetWith(name, options)
	if !ok {
		return nil
	}
	s.ExitKeyframes, s.ExitTransition = preset.Keyframes, preset.Transition
	return s
}

// RemoveAnimated starts the widget's exit and removes the subtree when it settles.
// The subtree stops accepting input at once and keeps painting, so nothing has to be
// kept in a separate overlay. Remove remains unconditional and immediate, and with
// reduced motion or no exit this is Remove.
func (ui *UI) RemoveAnimated(id string) error {
	w := ui.byID[id]
	if w == nil {
		return fmt.Errorf("unknown widget %q", id)
	}
	if ui.ReducedMotion || !w.Motion.hasExit() {
		return ui.Remove(id)
	}
	ui.startExit(w)
	return nil
}

// startExit plays the exit. stepMotionExits decides what happens at the end of it.
func (ui *UI) startExit(w *Widget) {
	state := ui.motionEffects(w)
	if state.exiting {
		return
	}
	state.initialized = true
	if !state.value.HasAny() {
		state.value = w.Motion.Initial
		if !state.value.HasAny() {
			state.value = w.Motion.Animate
		}
	}
	target := w.Motion.Exit
	if w.Motion.ExitVariant != "" {
		target = w.Motion.Variants.Resolve(w.Motion.ExitVariant).Merge(target)
	}
	tr := w.Motion.ExitTransition
	if tr.IsZero() {
		tr = w.Motion.Transition
		tr.Delay, tr.Repeat = 0, 0
	}
	animation := animations.Tween(state.value, target, tr)
	if frames := w.Motion.ExitKeyframes; len(frames) > 0 {
		animation = animations.KeyframeAnimation(tr, frames...)
	}
	state.runner = animations.NewRunner(ui.AnimationTime, state.value, animation)
	state.target = target
	state.hasTransform = state.hasTransform || target.HasTransform() || keyframesHaveTransform(w.Motion.ExitKeyframes)
	state.exiting = true
	state.exitDone = false
	state.exitWasInert = w.Inert
	w.Inert = true
	ui.motionExits = append(ui.motionExits, w.ID)
}

// setVisibleAnimated is BindVisible on a widget with motion: it leaves by its exit and
// comes back by its entrance, and a change in the middle of the other turns round from
// what is on screen.
func (ui *UI) setVisibleAnimated(w *Widget, visible bool) {
	state := ui.motionEffects(w)
	if !visible {
		if !w.Hidden && !state.exiting && state.initialized && !ui.ReducedMotion && w.Motion.hasExit() {
			ui.startExit(w)
			state.exitHide = true
			return
		}
		if !state.exiting {
			w.Hidden = true
		}
		return
	}
	if state.exiting { // (it is still on screen: turn it round)
		ui.motionExits = slices.DeleteFunc(ui.motionExits, func(id string) bool { return id == w.ID })
		w.Inert = state.exitWasInert
		state.exiting, state.exitDone, state.exitHide = false, false, false
		state.runner = nil
		return
	}
	if w.Hidden {
		w.Hidden = false
		*state = motionState{}
	}
}

func (ui *UI) stepMotionExits() bool {
	if len(ui.motionExits) == 0 {
		return false
	}
	changed := false
	remove := make([]string, 0, len(ui.motionExits))
	var done []string
	for _, id := range ui.motionExits {
		w := ui.byID[id]
		if w == nil {
			remove = append(remove, id)
			changed = true
			continue
		}
		state := &w.effects.motion
		if state.exitDone && state.exitHide { // (BindVisible: it stays, out of sight)
			w.Hidden, w.Inert = true, state.exitWasInert
			*state = motionState{}
			done = append(done, id)
		} else if state.exitDone {
			remove = append(remove, id)
		}
		changed = true
	}
	if len(done) > 0 {
		ui.motionExits = slices.DeleteFunc(ui.motionExits, func(id string) bool { return slices.Contains(done, id) })
	}
	if len(remove) > 0 {
		ui.motionExits = slices.DeleteFunc(ui.motionExits, func(id string) bool {
			for _, gone := range remove {
				if id == gone {
					return true
				}
			}
			return false
		})
		for _, id := range remove {
			_ = ui.Remove(id)
		}
	}
	return changed
}

// InView reports whether a widget is visible inside its nearest scroll area,
// or inside the UI viewport when it has no scroll ancestor. It uses layout
// bounds and ignores presentation transforms, matching intersection observers.
func (ui *UI) InView(id string) bool {
	w := ui.byID[id]
	return w != nil && ui.motionInView(w, 0)
}

func (ui *UI) motionInView(w *Widget, threshold float64) bool {
	if w == nil || !ui.visible(w) || w.Hidden {
		return false
	}
	box := ui.worldBounds(w)
	if box.W <= 0 || box.H <= 0 {
		return false
	}
	view := ui.Viewport
	scrolled := false
	for p, depth := ui.byID[w.Parent], 0; p != nil && depth < len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if p.Kind == ScrollAreaKind {
			view = ui.scrollViewport(p)
			scrolled = true
			break
		}
		if isOverlay(p) {
			break
		}
	}
	if !scrolled && (view.W <= 0 || view.H <= 0) {
		return true // a headless UI without a viewport considers the tree visible
	}
	left, right := math.Max(box.X, view.X), math.Min(box.X+box.W, view.X+view.W)
	top, bottom := math.Max(box.Y, view.Y), math.Min(box.Y+box.H, view.Y+view.H)
	if right <= left || bottom <= top {
		return false
	}
	if threshold <= 0 {
		threshold = .01
	}
	visible := (right - left) * (bottom - top) / (box.W * box.H)
	return visible+1e-9 >= threshold
}

func (ui *UI) stepTextMotion(w *Widget, spec *TextMotion, now float64) bool {
	state := &ui.motionEffects(w).text
	label := w.Text
	if !state.initialized || state.spec != spec || state.label != label {
		state.initialized = true
		state.settled = false
		state.started = now
		state.label = label
		state.units = animations.Split(label, spec.splitMode())
		state.runners = make([]*animations.Runner, len(state.units))
		animation := textAnimation(spec)
		each := math.Max(0, spec.Stagger)
		for i := range state.units {
			delay := math.Max(0, spec.Delay)
			if spec.Reverse {
				delay += each * float64(len(state.units)-1-i)
			} else {
				delay += each * float64(i)
			}
			state.runners[i] = animations.NewRunner(now+delay, spec.From, animation)
		}
		state.duration = textDuration(spec, len(state.units))
		state.spec = spec
	}
	state.now = now
	if ui.ReducedMotion {
		if !state.settled {
			state.settled = true
			return true
		}
		return false
	}
	d := state.duration
	if d < 0 {
		return true
	}
	if now-state.started < d {
		state.settled = false
		return true
	}
	if !state.settled {
		state.settled = true
		return true
	}
	return false
}

// presentationMotion returns the current transform contribution of MotionSpec.
func (ui *UI) presentationMotion(w *Widget) (Transform, bool) {
	if w.effects == nil || !w.effects.motion.initialized || !w.effects.motion.hasTransform {
		return Transform{}, false
	}
	p := w.effects.motion.value.Resolved()
	bounds := ui.worldBounds(w)
	return Transform{
		X: p.X + p.XPercent*bounds.W/100, Y: p.Y + p.YPercent*bounds.H/100,
		ScaleX: p.ScaleX, ScaleY: p.ScaleY,
		Rotation: p.Rotate * math.Pi / 180,
		OriginX:  p.OriginX, OriginY: p.OriginY,
	}, true
}

func (ui *UI) motionOpacity(w *Widget) (float64, bool) {
	if w.effects == nil || !w.effects.motion.initialized || !w.effects.motion.value.HasOpacity() {
		return 1, false
	}
	return clamp(w.effects.motion.value.Resolved().Opacity, 0, 1), true
}

func (ui *UI) motionTextColor(w *Widget) (color.Color, bool) {
	if w.effects == nil || !w.effects.motion.initialized || !w.effects.motion.value.HasForeground() {
		return nil, false
	}
	c := w.effects.motion.value.Resolved().Color
	if c.A <= 0 {
		return nil, false
	}
	return c.Color(), true
}

func (ui *UI) motionFilter(w *Widget) (Filter, bool) {
	if w.effects == nil || !w.effects.motion.initialized || !w.effects.motion.value.HasFilter() {
		return Filter{}, false
	}
	p := w.effects.motion.value.Resolved()
	f := Filter{}.
		WithBlur(p.Blur).
		WithBrightness(p.Brightness).
		WithSaturation(p.Saturation).
		WithContrast(p.Contrast).
		WithGrayscale(p.Grayscale).
		WithSepia(p.Sepia).
		Normalize()
	if f.Identity() {
		return Filter{}, false
	}
	return f, true
}

func (ui *UI) motionWipe(w *Widget) *animations.Wipe {
	if w.effects == nil || !w.effects.motion.initialized || !w.effects.motion.value.HasWipe() {
		return nil
	}
	p := w.effects.motion.value.Resolved().Wipe.Normalized()
	if p.Progress >= 1 {
		return nil
	}
	return &p
}

// textEffect installs the per-widget TextEffect while painting. The returned
// state is owned by the widget; it must not escape the draw callback.
func (ui *UI) textEffect(w *Widget) TextEffect {
	if effect := ui.shimmerEffect(w); effect != nil {
		return effect
	}
	if w == nil || w.Motion == nil || w.Motion.Text == nil || ui.ReducedMotion || w.effects == nil {
		return nil
	}
	state := &w.effects.motion.text
	if !state.initialized {
		return nil
	}
	state.now = ui.AnimationTime
	return state
}
