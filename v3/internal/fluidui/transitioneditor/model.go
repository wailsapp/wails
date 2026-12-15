// Package transitioneditor builds a native inspector for shared FluidUI timings.
package transitioneditor

import (
	"fmt"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

type Target struct {
	ID, Label           string
	Transition          fluidui.Transition
	ComponentTransition *fluidui.ComponentTransitionSpec
}

type Options struct {
	// Performance supplies real host counters when the inspector is refreshed.
	Performance    func() PerformanceSnapshot
	OnOpenSource   func(fluidui.SourceLocation) error
	Targets        []Target
	Animations     bool
	OnChange       func(string, fluidui.Transition)
	OnEffectChange func(string, fluidui.ComponentTransitionSpec)
	OnReplay       func(string)
	OnAnimations   func(bool)
	// OnCopy receives Go settings or morph-state JSON and returns clipboard
	// errors to the inspector. Nil uses the attached UI's clipboard, if present.
	OnCopy func(string) error
	// Theme supplies the current palette when creating an element-local colour override.
	Theme func() fluidui.Theme
}

type Editor struct {
	id                string
	attached          *attachment
	options           Options
	targets           []Target
	values            map[string]fluidui.Transition
	components        map[string]fluidui.ComponentTransitionSpec
	channel           Channel
	morphs            map[string]*morphPair
	shaderDrafts      map[string]string
	springs           map[string]animations.Spring
	selected          string
	picking           bool
	propertiesVisible bool
	inspectionView    string
	hierarchy         *fluidui.TreeView
	hierarchyQuery    string
	hierarchySaved    *fluidui.TreeViewState
	root              fluidui.Element
	controls          map[string]*fluidui.Widget
	fields            map[string]*fluidui.Widget
	sections          map[string]*fluidui.Widget
	revision          uint64
}

// New creates controls once. Their identities, focus and native editing state
// remain stable while switching targets or changing motion settings.
func New(id string, options Options) *Editor {
	e := &Editor{
		id: id, options: options, channel: LayoutChannel, inspectionView: "transitions",
		values:       make(map[string]fluidui.Transition),
		components:   make(map[string]fluidui.ComponentTransitionSpec),
		morphs:       make(map[string]*morphPair),
		shaderDrafts: make(map[string]string),
		springs:      make(map[string]animations.Spring),
		controls:     make(map[string]*fluidui.Widget),
		fields:       make(map[string]*fluidui.Widget),
		sections:     make(map[string]*fluidui.Widget),
	}
	for _, target := range options.Targets {
		if _, exists := e.values[target.ID]; exists || target.ID == "" {
			continue
		}
		target.Label = pickerLabel(target.Label, target.ID)
		target.Transition = clone(target.Transition)
		if target.ComponentTransition != nil {
			component := cloneComponent(*target.ComponentTransition)
			target.ComponentTransition = &component
		}
		e.targets = append(e.targets, target)
		e.values[target.ID] = clone(target.Transition)
		e.components[target.ID] = defaultComponent()
		if target.ComponentTransition != nil {
			e.components[target.ID] = cloneComponent(*target.ComponentTransition)
		}
	}
	if len(e.targets) > 0 {
		e.selected = e.targets[0].ID
	}
	e.root = e.build()
	e.refresh()
	return e
}

func (e *Editor) Element() fluidui.Element { return e.root }

func (e *Editor) SetAnimations(enabled bool) {
	e.options.Animations = enabled
	e.controls["animations"].Checked = enabled
}

// SetTarget selects a scope without modifying that scope or replaying it.
func (e *Editor) SetTarget(id string) bool {
	if _, ok := e.values[id]; !ok {
		return false
	}
	e.CancelPicking()
	e.selected = id
	e.refresh()
	return true
}

func (e *Editor) Settings(id string) (fluidui.Transition, bool) {
	t, ok := e.values[id]
	return clone(t), ok
}

func clone(t fluidui.Transition) fluidui.Transition {
	if t.Spring != nil {
		spring := *t.Spring
		t.Spring = &spring
	}
	return t
}

func (e *Editor) change(edit func(*fluidui.Transition)) {
	if e.channel == AppearanceChannel {
		e.changeComponent(func(s *fluidui.ComponentTransitionSpec) { edit(&s.Timing) })
		return
	}
	t, ok := e.Settings(e.selected)
	if !ok {
		return
	}
	edit(&t)
	changed := !sameTransition(t, e.values[e.selected])
	if changed {
		if err := e.applyTiming(e.selected, t); err != nil {
			e.fail(err)
			return
		}
	}
	e.values[e.selected] = t
	e.refresh()
	if changed && e.options.OnChange != nil {
		e.options.OnChange(e.selected, clone(t))
	}
}

func sameTransition(a, b fluidui.Transition) bool {
	if a.Duration != b.Duration || a.Easing != b.Easing {
		return false
	}
	if a.Spring == nil || b.Spring == nil {
		return a.Spring == b.Spring
	}
	return *a.Spring == *b.Spring
}

func (e *Editor) reset() {
	if e.channel == AppearanceChannel {
		e.resetComponent()
		return
	}
	if e.attached != nil {
		original, ok := e.attached.original[e.selected]
		current, live := e.attached.app.Lookup(e.selected)
		if !ok || !live || current != original.widget {
			e.controls["status"].Text = "Target changed; refresh the inspector."
			return
		}
		current.LayoutGroup, current.LayoutTransition = clonePointer(original.group), clonePointer(original.individual)
		delete(e.springs, e.springKey())
		e.attached.app.StepEffects()
		if err := e.Refresh(); err != nil {
			e.fail(err)
			return
		}
		if e.options.OnChange != nil {
			e.options.OnChange(e.selected, clone(e.values[e.selected]))
		}
		return
	}
	for _, target := range e.targets {
		if target.ID == e.selected {
			delete(e.springs, e.springKey())
			e.change(func(t *fluidui.Transition) { *t = clone(target.Transition) })
			return
		}
	}
}

func (e *Editor) setSpring(on bool) {
	e.change(func(t *fluidui.Transition) {
		if on && t.Spring == nil {
			s, ok := e.springs[e.springKey()]
			if !ok {
				s = *defaultSpring()
			}
			t.Spring = &s
		} else if !on && t.Spring != nil {
			e.springs[e.springKey()] = *t.Spring
			t.Spring = nil
		}
	})
}

func (e *Editor) replay() {
	if e.selected == "" {
		return
	}
	if e.channel == AppearanceChannel && e.attached != nil {
		if _, err := e.attachedWidget(e.selected); err != nil {
			e.fail(err)
			return
		}
		if err := e.attached.app.ReplayComponentTransition(e.selected); err != nil {
			e.fail(err)
		}
		return
	}
	if e.attached != nil {
		if pair := e.morphs[e.selected]; pair != nil && pair.haveA && pair.haveB {
			e.previewMorph(pair.nextB)
			return
		}
	}
	if e.options.OnReplay != nil {
		e.options.OnReplay(e.selected)
	}
}

var easeNames = []string{"EaseOut", "EaseInOut", "EaseLinear"}

// Code returns a Go expression, with ui and animations imported by the host.
// All spring parameters are preserved, including fields not edited here.
func (e *Editor) Code() string {
	if e.channel == AppearanceChannel {
		return e.componentCode()
	}
	t, ok := e.Settings(e.selected)
	if !ok {
		return "// Add a transition target."
	}
	lines := []string{"element.WithLayoutGroup(", "  fluidui.Transition{"}
	if s := t.Spring; s != nil {
		lines = append(lines, "    Spring: &animations.Spring{", fmt.Sprintf("      Stiffness: %g,", s.Stiffness), fmt.Sprintf("      Damping: %g,", s.Damping), fmt.Sprintf("      Mass: %g,", s.Mass))
		for _, value := range []struct {
			name string
			v    float64
		}{{"Velocity", s.Velocity}, {"RestDelta", s.RestDelta}, {"RestSpeed", s.RestSpeed}} {
			if value.v != 0 {
				lines = append(lines, fmt.Sprintf("      %s: %g,", value.name, value.v))
			}
		}
		lines = append(lines, "    },")
	} else {
		name := "EaseOut"
		if int(t.Easing) < len(easeNames) {
			name = easeNames[t.Easing]
		}
		lines = append(lines, fmt.Sprintf("    Duration: %g,", t.Duration), "    Easing: ui."+name+",")
	}
	expression := strings.Join(append(lines, "  },", ")"), "\n")
	if e.attached != nil {
		property := "LayoutGroup"
		if w, ok := e.attached.app.Lookup(e.selected); ok && w.LayoutTransition != nil {
			property = "LayoutTransition"
		}
		timing := strings.TrimPrefix(expression, "element.WithLayoutGroup(\n  ")
		timing = strings.TrimSuffix(timing, ",\n)")
		return fmt.Sprintf("if w, ok := app.Lookup(\n  %q,\n); ok {\n  w.%s = &%s\n}", e.selected, property, timing)
	}
	return expression
}

func defaultSpring() *animations.Spring {
	s := animations.Spring{Stiffness: 380, Damping: 34, Mass: .8}
	return &s
}

func pickerLabel(label, id string) string {
	label = strings.TrimSpace(label)
	if label == "" {
		label = id
	}
	label = strings.Join(strings.Fields(strings.SplitN(label, "\n", 2)[0]), " ")
	runes := []rune(label)
	if len(runes) > 60 {
		return string(runes[:59]) + "…"
	}
	return label
}

func (e *Editor) fail(err error) {
	e.controls["status"].Text = err.Error()
	e.controls["status"].Tooltip = err.Error()
}
