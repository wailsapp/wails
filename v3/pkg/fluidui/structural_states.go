package fluidui

import (
	"fmt"
	"maps"
)

// StructuralStates registers named, application-owned trees for the A/B editor.
// Initial describes the currently mounted tree. Each builder receives the
// current state's name and returns a fresh destination tree and correspondence.
// Builders and conversions must be pure: validation may call them without
// applying anything. OnChange runs only after a successful state change.
// Closures and application values stay in the application; JSON saves names and
// presentation properties. Register the same names before loading saved states.
type StructuralStates struct {
	Initial  string
	Build    map[string]func(current string) (StructuralMorph, error)
	OnChange func(name string)
}

type structuralStateRegistry struct {
	owner   *Widget
	current string
	states  StructuralStates
}

// RegisterStructuralStates attaches named states to a mounted flex container.
// This container keeps its identity and callbacks while its child controls may
// change kind, combine or split. Destination roots supply presentation only.
// Wrap any component in a flex container to give it this stable editing scope.
func (ui *UI) RegisterStructuralStates(root string, states StructuralStates) error {
	w := ui.byID[root]
	if w == nil || w.Kind != FlexKind || ui.generatedEditChild(w) {
		return fmt.Errorf("structural states require a mounted flex container")
	}
	if ui.registeredStructure(root) != nil {
		return fmt.Errorf("structural states already registered for %q", root)
	}
	if states.Initial == "" || states.Build[states.Initial] == nil {
		return fmt.Errorf("structural initial state must have a builder")
	}
	for name, build := range states.Build {
		if name == "" || build == nil {
			return fmt.Errorf("structural states need nonempty names and builders")
		}
	}
	states.Build = maps.Clone(states.Build)
	registry := &structuralStateRegistry{owner: w, current: states.Initial, states: states}
	if ui.structuralStates == nil {
		ui.structuralStates = make(map[string]*structuralStateRegistry)
	}
	ui.structuralStates[root] = registry
	_, _ = ui.OnRemove(root, func() {
		if ui.structuralStates[root] == registry {
			delete(ui.structuralStates, root)
		}
	})
	return nil
}

func (ui *UI) registeredStructure(root string) *structuralStateRegistry {
	state := ui.structuralStates[root]
	if state == nil || state.owner != ui.byID[root] {
		return nil
	}
	return state
}

// MorphStructuralState changes to a registered tree using its authored layout.
// To restore captured presentation edits as well, use MorphComponent instead.
func (ui *UI) MorphStructuralState(root, name string, timing Transition) error {
	state := ui.registeredStructure(root)
	if state == nil || state.states.Build[name] == nil {
		return fmt.Errorf("unknown structural state %q for %q", name, root)
	}
	if err := validateTransition(&timing); err != nil {
		return err
	}
	if state.current == name {
		return nil
	}
	plan, err := ui.prepareRegisteredStructure(root, name, state, timing)
	if err != nil {
		return err
	}
	ui.applyRegisteredStructure(plan, state, name, timing)
	return nil
}

func (ui *UI) prepareRegisteredStructure(root, name string, state *structuralStateRegistry, timing Transition) (*structurePlan, error) {
	target, err := state.states.Build[name](state.current)
	if err != nil {
		return nil, err
	}
	if target.Tree.Widget == nil || target.Tree.Widget.Kind != FlexKind {
		return nil, fmt.Errorf("registered structural root must remain a flex container")
	}
	plan, err := ui.prepareStructure(root, target, timing)
	if err != nil {
		return nil, err
	}
	// Only the root's presentation comes from the builder. The registered
	// component, inspector attachment and removal observers keep their identity.
	plan.retained[root] = state.owner
	plan.starts[root] = ui.structureStart([]*Widget{state.owner})
	return plan, nil
}

func (ui *UI) prepareStructuralSnapshot(root string, target ComponentMorph, timing Transition) (*structurePlan, *structuralStateRegistry, error) {
	state := ui.registeredStructure(root)
	name := target.StructuralState
	if state == nil || state.states.Build[name] == nil || target.Root != root {
		return nil, nil, fmt.Errorf("unknown structural state %q for %q", name, root)
	}
	target.StructuralState = ""
	if state.current == name {
		return nil, state, ui.ValidateComponentMorph(root, target, timing)
	}
	plan, err := ui.prepareRegisteredStructure(root, name, state, timing)
	if err != nil {
		return nil, nil, err
	}
	// Apply properties only to isolated widgets. Layout validation and builder
	// errors cannot change the live tree or the editor's previously saved pair.
	if err := plan.staged.MorphComponent(root, target, Transition{}); err != nil {
		return nil, nil, err
	}
	for _, w := range plan.staged.widgets {
		w.componentMorph = nil
	}
	return plan, state, nil
}

func (ui *UI) morphStructuralSnapshot(root string, target ComponentMorph, timing Transition) error {
	plan, state, err := ui.prepareStructuralSnapshot(root, target, timing)
	if err != nil {
		return err
	}
	if plan == nil {
		target.StructuralState = ""
		return ui.MorphComponent(root, target, timing)
	}
	ui.applyRegisteredStructure(plan, state, target.StructuralState, timing)
	return nil
}

func (ui *UI) applyRegisteredStructure(plan *structurePlan, state *structuralStateRegistry, name string, timing Transition) {
	// Publish the name before removal/layout observers can capture this state.
	state.current = name
	ui.commitStructure(plan, timing)
	if state.states.OnChange != nil && ui.registeredStructure(state.owner.ID) == state {
		state.states.OnChange(name)
	}
}
