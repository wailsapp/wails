package transitioneditor

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type attachment struct {
	app      *fluidui.UI
	root     string
	original map[string]layoutOriginal
}

type layoutOriginal struct {
	widget            *fluidui.Widget
	properties        ElementProperties
	group, individual *fluidui.Transition
	component         *fluidui.ComponentTransitionSpec
}

// Attach binds the inspector to a retained subtree. An empty rootID discovers
// the whole UI. The inspector's own subtree is excluded. Attachment only reads
// application state; changes begin when the user edits a setting or replays it.
// Call on the UI goroutine, as with ordinary widget mutation.
func (e *Editor) Attach(app *fluidui.UI, rootID string) error {
	if app == nil {
		return fmt.Errorf("transition editor requires a UI")
	}
	if _, err := app.TransitionTargets(rootID); err != nil {
		return err
	}
	e.CancelPicking()
	previous := e.attached
	e.attached = &attachment{app: app, root: rootID, original: make(map[string]layoutOriginal)}
	e.springs = make(map[string]animations.Spring)
	e.morphs = make(map[string]*morphPair)
	e.shaderDrafts = make(map[string]string)
	if err := e.Refresh(); err != nil {
		e.attached = previous
		return err
	}
	return nil
}

// Refresh discovers added, removed or replaced widgets and reads settings that
// the application changed outside this inspector. It keeps the selection when
// its widget still exists. Call after changing the attached tree, not on every
// animation frame, so native numeric-field drafts remain undisturbed.
func (e *Editor) Refresh() error {
	if e.attached == nil {
		return nil
	}
	a := e.attached
	discovered, err := a.app.TransitionTargets(a.root)
	if err != nil {
		clear(a.original)
		clear(e.morphs)
		clear(e.shaderDrafts)
		clear(e.springs)
		e.replaceTargets(nil)
		return err
	}
	targets := make([]Target, 0, len(discovered))
	live := make(map[string]bool, len(discovered))
	for _, item := range discovered {
		if e.inspectorWidget(a.app, item.ID) {
			continue
		}
		w, ok := a.app.Lookup(item.ID)
		if !ok {
			continue
		}
		live[item.ID] = true
		if original, known := a.original[item.ID]; !known || original.widget != w {
			original := layoutOriginal{properties: readProperties(w), widget: w, group: clonePointer(w.LayoutGroup), individual: clonePointer(w.LayoutTransition)}
			if spec, configured := a.app.ComponentTransitionFor(item.ID); configured {
				copied := cloneComponent(spec)
				original.component = &copied
			}
			a.original[item.ID] = original
			delete(e.springs, string(LayoutChannel)+"/"+item.ID)
			delete(e.springs, string(AppearanceChannel)+"/"+item.ID)
			delete(e.morphs, item.ID)
			delete(e.shaderDrafts, item.ID)
		}
		target := Target{ID: item.ID, Label: item.Label, Transition: item.Timing}
		if spec, configured := a.app.ComponentTransitionFor(item.ID); configured {
			copied := cloneComponent(spec)
			target.ComponentTransition = &copied
		}
		targets = append(targets, target)
	}
	for id := range a.original {
		if !live[id] {
			delete(a.original, id)
			delete(e.springs, string(LayoutChannel)+"/"+id)
			delete(e.springs, string(AppearanceChannel)+"/"+id)
			delete(e.morphs, id)
			delete(e.shaderDrafts, id)
		}
	}
	e.replaceTargets(targets)
	e.SetAnimations(!a.app.ReducedMotion)
	return nil
}

// Detach releases the inspected UI. Applied settings remain in the application.
// The inspector may then be attached to another UI or retained subtree.
func (e *Editor) Detach() {
	e.CancelPicking()
	e.attached = nil
	if e.hierarchy != nil {
		_ = e.hierarchy.SetNodes(nil)
	}
	e.replaceTargets(nil)
	e.springs = make(map[string]animations.Spring)
	e.morphs = make(map[string]*morphPair)
	e.shaderDrafts = make(map[string]string)
}

// Targets returns an independent snapshot of selectable widgets and timings.
func (e *Editor) Targets() []Target {
	result := make([]Target, len(e.targets))
	for i, target := range e.targets {
		target.Transition = clone(e.values[target.ID])
		if component, ok := e.ComponentSettings(target.ID); ok {
			target.ComponentTransition = &component
		}
		result[i] = target
	}
	return result
}

// Selected returns the retained widget ID currently inspected.
func (e *Editor) Selected() string { return e.selected }

func clonePointer(value *fluidui.Transition) *fluidui.Transition {
	if value == nil {
		return nil
	}
	copied := clone(*value)
	return &copied
}

func (e *Editor) replaceTargets(targets []Target) {
	e.targets = targets
	e.values = make(map[string]fluidui.Transition, len(targets))
	e.components = make(map[string]fluidui.ComponentTransitionSpec, len(targets))
	options := make([]fluidui.SelectOption, 0, len(targets))
	for i, target := range targets {
		target.Label = pickerLabel(target.Label, target.ID)
		e.targets[i] = target
		label := target.Label
		options = append(options, fluidui.SelectOption{Value: target.ID, Label: label})
		e.values[target.ID] = clone(target.Transition)
		e.components[target.ID] = defaultComponent()
		if target.ComponentTransition != nil {
			e.components[target.ID] = cloneComponent(*target.ComponentTransition)
		}
	}
	if _, exists := e.values[e.selected]; !exists {
		e.selected = ""
		if len(targets) > 0 {
			e.selected = targets[0].ID
		}
	}
	e.controls["target"].Options = options
	e.controls["target"].Disabled = len(options) == 0
	e.refresh()
}

func (e *Editor) applyTiming(id string, timing fluidui.Transition) error {
	if e.attached == nil {
		return nil
	}
	w, err := e.attachedWidget(id)
	if err != nil {
		return err
	}
	if w.LayoutTransition != nil {
		w.LayoutTransition = clonePointer(&timing)
	} else {
		w.LayoutGroup = clonePointer(&timing)
	}
	e.attached.app.StepEffects()
	return nil
}

func (e *Editor) applyAnimations(enabled bool) {
	e.SetAnimations(enabled)
	if e.attached != nil {
		e.attached.app.ReducedMotion = !enabled
		e.attached.app.StepEffects()
	}
	if e.options.OnAnimations != nil {
		e.options.OnAnimations(enabled)
	}
}

func (e *Editor) inspectorWidget(app *fluidui.UI, id string) bool {
	for own, ok := app.Lookup(e.id); ok && own != nil; own, _ = app.Lookup(own.Parent) {
		if own.ID == id {
			return true
		}
	}
	w, _ := app.Lookup(id)
	for w != nil {
		if w.ID == e.id {
			return true
		}
		w, _ = app.Lookup(w.Parent)
	}
	return false
}

func (e *Editor) attachedWidget(id string) (*fluidui.Widget, error) {
	if e.attached == nil {
		return nil, fmt.Errorf("no layout attached")
	}
	w, ok := e.attached.app.Lookup(id)
	original, known := e.attached.original[id]
	if !ok || !known || w != original.widget {
		return nil, fmt.Errorf("target %q changed; refresh the inspector", id)
	}
	if e.attached.root != "" {
		ancestor := w
		for ancestor != nil && ancestor.ID != e.attached.root {
			ancestor, _ = e.attached.app.Lookup(ancestor.Parent)
		}
		if ancestor == nil {
			return nil, fmt.Errorf("target %q left this layout; refresh the inspector", id)
		}
	}
	return w, nil
}

func (e *Editor) canCopy() bool {
	return e.options.OnCopy != nil || (e.attached != nil && e.attached.app.Clipboard != nil)
}
func (e *Editor) copyCode() error {
	return e.copyText(e.Code())
}
func (e *Editor) copyText(text string) error {
	if e.options.OnCopy != nil {
		return e.options.OnCopy(text)
	}
	if e.attached != nil && e.attached.app.Clipboard != nil {
		return e.attached.app.Clipboard.WriteText(text)
	}
	return fmt.Errorf("clipboard unavailable")
}
