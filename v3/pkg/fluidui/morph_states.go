package fluidui

import (
	"fmt"
	"maps"
)

// MorphStates names the looks of a component, so that an application says which it
// wants and the toolkit works out the morph:
//
//	fluidui.Card(title, body).ID("card").WithMorphStates(fluidui.MorphStates{
//		Initial: "small",
//		States: map[string]func(*fluidui.ComponentMorph){
//			"small": nil,
//			"large": func(m *fluidui.ComponentMorph) {
//				card := m.Part("card")
//				card.Flex.Width = fluidui.Px(420)
//				card.Surface.Radius = 24
//			},
//		},
//	}).BindMorphState(look)
//
// A state edits a copy of the component as it was built, so nil is that look, and a
// state only says what differs from it. The change runs through MorphComponent, so
// controls keep their values, focus and callbacks, an interruption starts from what is
// on screen, and reduced motion applies the state at once.
//
// To change which controls exist, use RegisterStructuralStates.
type MorphStates struct {
	// Initial is the state the component starts in, and needs to be in States.
	Initial string
	// States holds each look by name.
	States map[string]func(*ComponentMorph)
	// Timing is how a change moves. Zero uses the skin's layout timing, or a quarter of
	// a second in a skin with none.
	Timing Transition
	// OnChange runs on the UI thread after a change of state has been applied.
	OnChange func(name string)
}

type morphStateRegistry struct {
	owner   *Widget
	current string
	base    ComponentMorph
	states  MorphStates
}

// RegisterMorphStates gives a mounted component named looks. WithMorphStates does this
// for an element, which is usually what is wanted.
func (ui *UI) RegisterMorphStates(root string, states MorphStates) error {
	w := ui.byID[root]
	if w == nil {
		return fmt.Errorf("unknown widget %q", root)
	}
	if _, ok := states.States[states.Initial]; !ok || states.Initial == "" {
		return fmt.Errorf("morph states of %q need an initial state that is one of them", root)
	}
	for name := range states.States {
		if name == "" {
			return fmt.Errorf("morph states of %q need names", root)
		}
	}
	if err := validateTransition(&states.Timing); err != nil {
		return err
	}
	base, err := ui.CaptureComponentMorph(root)
	if err != nil {
		return err
	}
	states.States = maps.Clone(states.States)
	registry := &morphStateRegistry{owner: w, current: states.Initial, base: base, states: states}
	if edit := states.States[states.Initial]; edit != nil {
		// Validate on a copy, and apply it directly: nothing is on screen yet.
		first := base.Clone()
		edit(&first)
		if err := ui.ValidateComponentMorph(root, first, Transition{}); err != nil {
			return err
		}
		if err := ui.MorphComponent(root, first, Transition{}); err != nil {
			return err
		}
	}
	if ui.morphStates == nil {
		ui.morphStates = make(map[string]*morphStateRegistry)
	}
	ui.morphStates[root] = registry
	_, _ = ui.OnRemove(root, func() {
		if ui.morphStates[root] == registry {
			delete(ui.morphStates, root)
		}
	})
	return nil
}

// MorphToState changes a component to one of its named looks. Call it on the UI thread.
func (ui *UI) MorphToState(root, name string) error {
	registry := ui.morphStates[root]
	if registry == nil || registry.owner != ui.byID[root] {
		return fmt.Errorf("widget %q has no morph states", root)
	}
	if name == "" {
		name = registry.states.Initial
	}
	edit, ok := registry.states.States[name]
	if !ok {
		return fmt.Errorf("widget %q has no morph state %q", root, name)
	}
	if name == registry.current {
		return nil
	}
	target := registry.base.Clone()
	if edit != nil {
		edit(&target)
	}
	timing := registry.states.Timing
	if timing == (Transition{}) && ui.Motion != nil {
		timing = ui.Motion.Layout
	}
	if timing == (Transition{}) {
		timing = Transition{Duration: .25, Easing: EaseInOut}
	}
	if err := ui.MorphComponent(root, target, timing); err != nil {
		return err
	}
	registry.current = name
	if registry.states.OnChange != nil {
		registry.states.OnChange(name)
	}
	return nil
}

// MorphState returns the state a component is in, and whether it has any.
func (ui *UI) MorphState(root string) (string, bool) {
	registry := ui.morphStates[root]
	if registry == nil || registry.owner != ui.byID[root] {
		return "", false
	}
	return registry.current, true
}

func applyMorphState(view *UI, w *Widget, value string) error {
	return view.MorphToState(w.ID, value)
}

func applyMotionVariant(view *UI, w *Widget, value string) error {
	return view.SetMotionVariant(w.ID, value)
}
