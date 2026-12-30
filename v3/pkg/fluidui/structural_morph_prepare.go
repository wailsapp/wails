package fluidui

import (
	"fmt"
	"reflect"
)

func (ui *UI) prepareStructureDefinitions(root string, target StructuralMorph, p *structurePlan) error {
	var entries []elementEntry
	if err := flattenElements([]Element{target.Tree}, "", &entries, make(map[*Widget]bool)); err != nil {
		return err
	}
	if len(entries) == 0 || entries[0].widget.ID != root {
		return fmt.Errorf("structural morph must keep root ID %q", root)
	}
	retain := make(map[string]bool)
	for _, id := range target.Retain {
		old := ui.byID[id]
		if old == nil || id == root || !p.removed[id] || retain[id] || ui.generatedEditChild(old) || isOverlay(old) {
			return fmt.Errorf("cannot retain component %q", id)
		}
		retain[id] = true
	}
	definitions := make(map[string]*Widget)
	for _, entry := range entries {
		w := *entry.widget
		w.Parent = entry.parent
		if w.ID == root {
			if w.Parent != "" && w.Parent != ui.byID[root].Parent {
				return fmt.Errorf("structural root must retain its parent")
			}
			w.Parent = ui.byID[root].Parent
		}
		if definitions[w.ID] != nil {
			return fmt.Errorf("duplicate structural widget %q", w.ID)
		}
		definitions[w.ID] = &w
	}
	if err := ui.validateRetainedPlaceholders(retain, definitions, entries); err != nil {
		return err
	}

	for _, entry := range entries {
		definition := definitions[entry.widget.ID]
		if retain[definition.ID] {
			old := ui.byID[definition.ID]
			if err := ui.validateMorphComponentParent(old); err != nil {
				return err
			}
			for _, parent := range []string{old.Parent, definition.Parent} {
				if owner := ui.byID[parent]; owner != nil && (owner.Kind == ResizableKind || owner.Kind == CarouselKind) {
					return fmt.Errorf("retain the complete splitter/carousel owner for %q", old.ID)
				}
			}
			if err := validateStructurePresentation(old, definition); err != nil {
				return err
			}
			var add func(*Widget)
			add = func(node *Widget) {
				copy := cloneEditWidget(node)
				if node == old {
					applyStructurePresentation(copy, definition)
				}
				p.retained[node.ID] = node
				p.definitions = append(p.definitions, node)
				p.prepared = append(p.prepared, copy)
				for _, child := range ui.children(node.ID) {
					add(child)
				}
			}
			add(old)
			p.starts[old.ID] = ui.structureStart([]*Widget{old})
		} else {
			p.definitions = append(p.definitions, definition)
			copy := cloneEditWidget(definition)
			restoreEditCallbacks(copy, definition)
			p.prepared = append(p.prepared, copy)
		}
	}
	return nil
}

func (ui *UI) validateRetainedPlaceholders(retain map[string]bool, definitions map[string]*Widget, entries []elementEntry) error {
	for id := range retain {
		placeholder := definitions[id]
		if placeholder == nil || placeholder.Kind != ui.byID[id].Kind {
			return fmt.Errorf("retained placeholder %q must have the same kind", id)
		}
		for _, entry := range entries {
			if entry.parent == id {
				return fmt.Errorf("retained component %q must be a leaf placeholder", id)
			}
		}
		for other := range definitions {
			if other != id && ui.byID[other] != nil && ui.descendant(ui.byID[other], id) {
				return fmt.Errorf("retained component %q must be a leaf placeholder", id)
			}
		}
	}
	return nil
}

func (ui *UI) restoreStructureValues(p *structurePlan) error {
	for id := range p.states {
		for other := range p.states {
			if id != other && p.staged.descendant(p.staged.byID[other], id) {
				return fmt.Errorf("state preservation destinations must not overlap")
			}
		}
	}
	for id, state := range p.states {
		// Custom state providers must belong to fresh destination controllers.
		// Sharing a live provider would make a failed restore mutate the source.
		for i, w := range p.prepared {
			if !p.staged.descendant(w, id) {
				continue
			}
			provider := componentStateProvider(p.definitions[i])
			if provider != nil {
				for _, old := range ui.widgets {
					oldProvider := componentStateProvider(old)
					if reflect.TypeOf(provider).Comparable() && provider == oldProvider {
						return fmt.Errorf("state destination %q shares a live controller; retain it instead", w.ID)
					}
				}
				w.StateProvider = provider
			}
		}
		if err := p.staged.RestoreComponentState(id, state); err != nil {
			return err
		}
	}
	for id, selection := range p.selections {
		if isTextEditor(p.staged.byID[id]) {
			_ = p.staged.SetSelection(id, selection[0], selection[1])
		}
	}
	return nil
}
