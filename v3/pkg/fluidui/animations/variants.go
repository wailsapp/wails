package animations

import "math"

// Variants maps a named state to its visual properties. Declarative motion
// specs can name an initial, animate and exit state, and switch states at
// runtime without rebuilding the animation.
type Variants map[string]Props

// Resolve merges named variants in order. Empty names are ignored. The result
// keeps the union of explicitly set properties, so later names override earlier
// ones and unspecified properties can still inherit from a parent.
func (v Variants) Resolve(names ...string) Props {
	var out Props
	for _, name := range names {
		if name == "" {
			continue
		}
		out = out.Merge(v[name])
	}
	return out
}

// Has reports whether a variant name exists.
func (v Variants) Has(name string) bool {
	_, ok := v[name]
	return ok
}

// When selects the order in which a parent and its children animate.
type When uint8

const (
	// Concurrent runs parent and children together, offset only by
	// DelayChildren and StaggerChildren.
	Concurrent When = iota
	// BeforeChildren runs the parent first, then starts the children after the
	// parent's own animation interval.
	BeforeChildren
	// AfterChildren starts the parent only after all children are scheduled.
	AfterChildren
)

// Orchestration controls delayed and staggered child variants, mirroring the
// Framer Motion variant options.
type Orchestration struct {
	DelayChildren    float64
	StaggerChildren  float64
	StaggerDirection int // 1 or zero is forward, -1 reverses
	When             When
}

// ChildDelay returns the delay for the child at index among count children.
func (o Orchestration) ChildDelay(index, count int) float64 {
	delay := math.Max(0, o.DelayChildren)
	stagger := math.Max(0, o.StaggerChildren)
	if index < 0 {
		index = 0
	}
	if count > 0 && index >= count {
		index = count - 1
	}
	if o.StaggerDirection < 0 && count > 0 {
		index = count - 1 - index
	}
	return delay + float64(index)*stagger
}

// ChildSpan returns the additional time needed for the last child to start.
func (o Orchestration) ChildSpan(count int) float64 {
	if count <= 1 {
		return 0
	}
	return float64(count-1) * math.Max(0, o.StaggerChildren)
}

// VariantSpec is the renderer-neutral declarative state machine. A widget
// adapter supplies the current variant name, gesture booleans and hierarchy,
// then asks for the target properties and timing of each named state.
type VariantSpec struct {
	Variants    Variants
	Initial     string
	Animate     string
	Exit        string
	WhileHover  string
	WhileTap    string
	WhileFocus  string
	WhileInView string

	// Transition is used for state changes that do not override it.
	Transition Transition
	// Orchestration schedules child variants when this widget activates a
	// variant. ChildCount is supplied by the adapter.
	Orchestration Orchestration
	// Spring is a convenient shorthand for Transition.Type == SpringType.
	Spring Spring
}

// Resolve returns the merged properties of the named variants.
func (s VariantSpec) Resolve(names ...string) Props { return s.Variants.Resolve(names...) }

// Target selects the highest-priority active variant. Gesture states override
// the persistent animate state, matching the layering of JS motion libraries.
func (s VariantSpec) Target(hover, tap, focus, inView bool) string {
	switch {
	case tap && s.WhileTap != "":
		return s.WhileTap
	case hover && s.WhileHover != "":
		return s.WhileHover
	case focus && s.WhileFocus != "":
		return s.WhileFocus
	case inView && s.WhileInView != "":
		return s.WhileInView
	default:
		return s.Animate
	}
}

// TransitionFor returns the effective transition. A spring shorthand wins over
// an untyped zero transition.
func (s VariantSpec) TransitionFor() Transition {
	tr := s.Transition
	if tr.Type == TweenType && tr.Duration == 0 && tr.Easing == nil && s.Spring != (Spring{}) {
		tr.Type = SpringType
		tr.Spring = s.Spring
	}
	return tr.normalized()
}
