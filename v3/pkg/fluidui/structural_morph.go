package fluidui

import (
	"fmt"
	"maps"
	"unicode/utf8"
)

// MorphValue is a detached source value supplied to an explicit conversion.
// Retain preserves the actual component, including richer controller state and
// undo history; a value conversion deliberately creates a different control.
type MorphValue struct {
	ID                     string
	Kind                   Kind
	Text                   string
	Choice                 string
	Value                  float64
	Checked, Indeterminate bool
	Selection              [2]int
}

// MorphLink describes one-to-one, split or combined visual correspondence.
// Transfer may configure detached destination values from source
// values. It must not mutate the UI or perform external side effects. Its error
// aborts the entire operation. There is no implicit averaging/type conversion.
type MorphLink struct {
	From, To []string
	Transfer func([]MorphValue, []MorphValue) error
	// PreserveState reuses the common component-state protocol for an
	// equivalent one-to-one replacement, including controller undo history.
	// It cannot be combined with Transfer or a split/combine correspondence.
	PreserveState bool
}

// StructuralMorph replaces a subtree with a new authored tree. Retain names
// complete existing components represented by leaf placeholders in Tree; their
// descendants, callbacks, focus, editing and undo history stay alive. Only the
// placeholder's parent, layout, surface, palette and opacity are applied.
// Links explicitly connect removed controls to their replacements. Focus is an
// optional destination when keyboard focus belonged to a removed component.
type StructuralMorph struct {
	Tree   Element
	Retain []string
	Links  []MorphLink
	Focus  string
}

type structurePlan struct {
	staged                *UI
	removed               map[string]bool
	retained              map[string]*Widget
	definitions, prepared []*Widget
	starts                map[string]structureStart
	states                map[string]ComponentState
	selections            map[string][2]int
	focus                 string
}

type structureStart struct {
	visible bool
	screen  affine
	surface *SurfaceStyle
	parts   SurfaceParts // of a panel: what surface holds in place of the skin
	opacity float64
	theme   Theme
}

// MorphStructure validates layout, correspondence and conversions before any
// live node is changed. Retained controls keep their original pointers. New
// controls are interactive and accessible immediately, through the same
// interpolated geometry used for drawing. Removed controls cease receiving
// events at commit; their ordinary removal hooks run exactly once.
func (ui *UI) MorphStructure(root string, target StructuralMorph, timing Transition) error {
	plan, err := ui.prepareStructure(root, target, timing)
	if err != nil {
		return err
	}
	ui.commitStructure(plan, timing)
	return nil
}

func (ui *UI) commitStructure(plan *structurePlan, timing Transition) {
	focusVisible := ui.focusVisible
	retired := maps.Clone(plan.removed)
	for id, old := range plan.retained {
		delete(retired, id)
		applyStructurePresentation(old, plan.staged.byID[id])
		old.componentMorph = nil
	}
	snap := ui.snapEffects
	ui.snapEffects = true
	ui.commitTreeEdit(plan.staged, retired, plan.definitions, plan.prepared)
	ui.snapEffects = snap
	// Layout owns the destination bounds. Install the source pose afterwards so
	// retained layout caches cannot accidentally capture a half-morphed endpoint.
	if !ui.ReducedMotion && !ui.snapEffects && (timing.Duration > 0 || timing.Spring != nil) {
		for id, from := range plan.starts {
			if !from.visible {
				continue
			}
			w := ui.byID[id]
			if w == nil {
				continue
			}
			surface := from.surface
			if surface == nil {
				surface = &SurfaceStyle{}
			}
			state := &componentMorphState{timing: copyTiming(timing), from: *cloneSurface(surface), current: *cloneSurface(surface), parts: from.parts | w.surfaceParts(), fromOpacity: from.opacity, fromTheme: from.theme, fromScreen: &from.screen, themeActive: true}
			state.progress.step(0, ui.AnimationTime, timing)
			w.componentMorph = state
		}
	}
	if plan.focus != "" {
		ui.setFocus(ui.byID[plan.focus], focusVisible)
	}
	if focused := ui.byID[ui.focused]; focused != nil && !ui.focusAvailable(focused) {
		ui.setFocus(nil, false)
	}
}

// validateStructuralMorph runs the same transaction preparation as applying it,
// including the caller's pure conversion functions, without changing the UI.
func (ui *UI) validateStructuralMorph(root string, target StructuralMorph, timing Transition) error {
	_, err := ui.prepareStructure(root, target, timing)
	return err
}

func (ui *UI) prepareStructure(root string, target StructuralMorph, timing Transition) (*structurePlan, error) {
	if err := validateTransition(&timing); err != nil {
		return nil, err
	}
	if root == "" || !validRenderBounds(ui.Viewport) {
		return nil, fmt.Errorf("structural morph requires a root and laid-out viewport")
	}
	removed, index, err := ui.editRemoval(root)
	if err != nil {
		return nil, err
	}
	p := &structurePlan{removed: removed, retained: make(map[string]*Widget), starts: make(map[string]structureStart), states: make(map[string]ComponentState), selections: make(map[string][2]int)}
	if err := ui.prepareStructureDefinitions(root, target, p); err != nil {
		return nil, err
	}
	if err := ui.structureLinks(p, target.Links); err != nil {
		return nil, err
	}
	// New definitions are cloned once more after conversion: neither application
	// pointers nor conversion-held pointers become mutable live widget records.
	for i, w := range p.prepared {
		if p.retained[w.ID] == nil {
			p.definitions[i] = w
			p.prepared[i] = cloneEditWidget(w)
		}
	}
	p.staged, err = ui.stageTreeEditRetained(removed, index, p.prepared, root, p.retained)
	if err != nil {
		return nil, err
	}
	if err := ui.restoreStructureValues(p); err != nil {
		return nil, err
	}
	p.focus, err = ui.structureFocus(p, target)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func applyStructurePresentation(w, target *Widget) {
	w.Parent = target.Parent
	w.Bounds = target.Bounds
	w.Flex = editCopy(target.Flex)
	w.Grid, w.GridCell = cloneGrid(target.Grid), target.GridCell
	w.Surface, w.SurfaceParts = cloneSurface(target.Surface), target.SurfaceParts
	w.Theme = editCopy(target.Theme)
	w.Opacity = editCopy(target.Opacity)
	w.Transform = editCopy(target.Transform)
}

func validateStructurePresentation(old, target *Widget) error {
	b := target.Bounds
	return validateMorphPart(old, ComponentMorphPart{Flex: target.Flex, Grid: target.Grid, GridCell: target.GridCell, GridCaptured: true, Surface: target.Surface, Theme: target.Theme, Opacity: target.Opacity, Bounds: &b, Transform: target.Transform, TransformCaptured: true})
}

func (ui *UI) structureLinks(p *structurePlan, links []MorphLink) error {
	destination := make(map[string]*Widget)
	for _, w := range p.prepared {
		destination[w.ID] = w
	}
	used := make(map[string]bool)
	for _, link := range links {
		if len(link.From) == 0 || len(link.To) == 0 {
			return fmt.Errorf("structural correspondence needs sources and destinations")
		}
		if link.PreserveState && (len(link.From) != 1 || len(link.To) != 1 || link.Transfer != nil) {
			return fmt.Errorf("state preservation requires one source and one destination without conversion")
		}
		var sources []*Widget
		var values []MorphValue
		sourceIDs := make(map[string]bool)
		for _, id := range link.From {
			w := ui.byID[id]
			if w == nil || !p.removed[id] || sourceIDs[id] || ui.generatedEditChild(w) {
				return fmt.Errorf("invalid structural source %q", id)
			}
			sourceIDs[id] = true
			sources = append(sources, w)
			values = append(values, morphValue(w))
		}
		var targets []*Widget
		var converted []MorphValue
		for _, id := range link.To {
			w := destination[id]
			if w == nil || p.retained[id] != nil || used[id] {
				return fmt.Errorf("invalid or repeated structural destination %q", id)
			}
			used[id] = true
			targets = append(targets, w)
			converted = append(converted, morphValue(w))
		}
		if link.Transfer != nil {
			if err := link.Transfer(values, converted); err != nil {
				return fmt.Errorf("structural state transfer: %w", err)
			}
		}
		if link.PreserveState {
			state, err := ui.CaptureComponentState(link.From[0])
			if err != nil {
				return err
			}
			p.states[link.To[0]] = state
		}
		for i, w := range targets {
			value := converted[i]
			if value.ID != w.ID || value.Kind != w.Kind || !finite(value.Value) || !utf8.ValidString(value.Text) {
				return fmt.Errorf("invalid converted value for %q", w.ID)
			}
			w.Text, w.Choice, w.Value, w.Checked, w.Indeterminate = value.Text, value.Choice, value.Value, value.Checked, value.Indeterminate
			w.selectionAnchor, w.cursor = value.Selection[0], value.Selection[1]
			if link.Transfer != nil {
				p.selections[w.ID] = value.Selection
			}
			p.starts[w.ID] = ui.structureStart(sources)
		}
	}
	return nil
}

func (ui *UI) structureStart(sources []*Widget) structureStart {
	visible := make([]*Widget, 0, len(sources))
	for _, w := range sources {
		bounds := ui.worldBounds(w)
		if ui.visible(w) && bounds.W > 0 && bounds.H > 0 {
			visible = append(visible, w)
		}
	}
	if len(visible) == 0 {
		return structureStart{}
	}
	sources = visible
	first := sources[0]
	theme := ui.widgetTheme(first, ui.renderTheme)
	result := structureStart{visible: true, surface: ui.shownSurface(first, theme), parts: first.shownParts(), opacity: ui.componentOpacity(first), theme: theme}
	if len(sources) == 1 {
		result.screen = unitRectMatrix(ui.worldBounds(first)).then(ui.widgetMatrix(first, nil))
	} else {
		bounds := ui.screenBounds(first)
		for _, w := range sources[1:] {
			b := ui.screenBounds(w)
			x, y := min(bounds.X, b.X), min(bounds.Y, b.Y)
			bounds = Rect{X: x, Y: y, W: max(bounds.X+bounds.W, b.X+b.W) - x, H: max(bounds.Y+bounds.H, b.Y+b.H) - y}
		}
		result.screen = unitRectMatrix(bounds)
	}
	return result
}

func (ui *UI) structureFocus(p *structurePlan, target StructuralMorph) (string, error) {
	if !p.removed[ui.focused] {
		return "", nil
	}
	if p.retained[ui.focused] != nil {
		return ui.focused, nil
	}
	if target.Focus != "" {
		w := p.staged.byID[target.Focus]
		if w == nil || !p.staged.descendant(w, p.prepared[0].ID) || !p.staged.focusAvailable(w) || !w.explicitFocusAllowed() {
			return "", fmt.Errorf("structural focus target %q is unavailable", target.Focus)
		}
		return target.Focus, nil
	}
	for _, link := range target.Links {
		for _, id := range link.From {
			if !ui.descendant(ui.byID[ui.focused], id) {
				continue
			}
			for _, to := range link.To {
				for _, w := range p.staged.focusOrder() {
					if p.staged.descendant(w, to) && p.staged.focusAvailable(w) && w.explicitFocusAllowed() {
						return w.ID, nil
					}
				}
			}
		}
	}
	return "", nil
}

func morphValue(w *Widget) MorphValue {
	copy := *w
	selection := [2]int{}
	if isTextEditor(&copy) {
		normalizeSelection(&copy)
		selection = [2]int{copy.selectionAnchor, copy.cursor}
	}
	return MorphValue{ID: w.ID, Kind: w.Kind, Text: w.Text, Choice: w.Choice, Value: w.Value, Checked: w.Checked, Indeterminate: w.Indeterminate, Selection: selection}
}
