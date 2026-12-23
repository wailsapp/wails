package fluidui

import "sync/atomic"

var parentLookupOwners atomic.Uint64

// A numeric owner separates registries without retaining the owning UI. The
// exact public Parent value and registry generation guard mutable relationships.
type widgetParentLookup struct {
	owner, generation uint64
	key               string
	value             *Widget
}

func (ui *UI) parentOf(w *Widget) *Widget {
	if w == nil {
		return nil
	}
	if w.Parent == "" {
		w.parentLookup = widgetParentLookup{}
		return nil
	}
	if c := &w.parentLookup; c.owner != 0 && c.owner == ui.parentLookupOwner && c.generation == ui.widgetsGen && c.key == w.Parent {
		return c.value
	}
	return ui.resolveParent(w)
}

func (ui *UI) resolveParent(w *Widget) *Widget {
	if ui.parentLookupOwner == 0 {
		ui.parentLookupOwner = parentLookupOwners.Add(1)
	}
	value := ui.byID[w.Parent]
	w.parentLookup = widgetParentLookup{owner: ui.parentLookupOwner, generation: ui.widgetsGen, key: w.Parent, value: value}
	return value
}
