package fluidui

import (
	"fmt"
	"maps"
	"slices"
)

// Keep behavior/configuration and callbacks on the destination. Only values
// produced by interaction cross the window boundary.
func captureControlState(w *Widget) func(*Widget) error {
	mismatch := fmt.Errorf("component configuration differs from snapshot")
	switch {
	case w.Tabs != nil:
		value := w.Tabs.Value
		return func(dst *Widget) error {
			if dst.Tabs == nil {
				return mismatch
			}
			dst.Tabs.Value = value
			dst.Tabs.revision++
			return nil
		}
	case w.Calendar != nil:
		month, focused, last := w.Calendar.Month, w.Calendar.focusedDate, w.Calendar.lastFocusedDate
		selected := slices.Clone(w.Calendar.Selected)
		return func(dst *Widget) error {
			if dst.Calendar == nil {
				return mismatch
			}
			dst.Calendar.Month, dst.Calendar.focusedDate, dst.Calendar.lastFocusedDate = month, focused, last
			dst.Calendar.Selected = slices.Clone(selected)
			return nil
		}
	case w.TimePicker != nil:
		value := w.TimePicker.Value
		return func(dst *Widget) error {
			if dst.TimePicker == nil {
				return mismatch
			}
			dst.TimePicker.Value = value
			return nil
		}
	case w.Carousel != nil:
		index := w.Carousel.Index
		return func(dst *Widget) error {
			if dst.Carousel == nil {
				return mismatch
			}
			dst.Carousel.Index = index
			dst.carouselMotion = nil
			return nil
		}
	case w.Resizable != nil:
		panels, sizes, expanded := maps.Clone(w.Resizable.Panels), maps.Clone(w.Resizable.sizes), maps.Clone(w.Resizable.expanded)
		id, initialized := w.ID, w.Resizable.initialized
		return func(dst *Widget) error {
			if dst.Resizable == nil {
				return mismatch
			}
			if dst.Resizable.Panels == nil {
				dst.Resizable.Panels = make(map[string]ResizablePanelOptions)
			}
			for child, old := range panels {
				key := componentStateID(child, id, dst.ID)
				panel := dst.Resizable.Panels[key]
				panel.Size, panel.Collapsed = old.Size, old.Collapsed
				dst.Resizable.Panels[key] = panel
			}
			dst.Resizable.sizes, dst.Resizable.expanded = make(map[string]float64), make(map[string]float64)
			for child, size := range sizes {
				dst.Resizable.sizes[componentStateID(child, id, dst.ID)] = size
			}
			for child, size := range expanded {
				dst.Resizable.expanded[componentStateID(child, id, dst.ID)] = size
			}
			dst.Resizable.initialized = initialized
			return nil
		}
	case w.Command != nil:
		query, selected, scroll := w.Command.Query, w.Command.Selected, w.Command.scrollY
		return func(dst *Widget) error {
			if dst.Command == nil {
				return mismatch
			}
			dst.Command.Query, dst.Command.lastQuery, dst.Command.Selected, dst.Command.scrollY = query, query, selected, scroll
			return nil
		}
	case w.Combobox != nil:
		selected, query, edited := w.Combobox.Selected, w.Combobox.Query, w.Combobox.queryEdited
		return func(dst *Widget) error {
			if dst.Combobox == nil {
				return mismatch
			}
			dst.Combobox.Selected, dst.Combobox.Query, dst.Combobox.queryEdited = selected, query, edited
			return nil
		}
	case w.Map != nil:
		camera := w.Map.Camera
		return func(dst *Widget) error {
			if dst.Map == nil {
				return mismatch
			}
			dst.Map.Camera = camera
			return nil
		}
	case w.Flow != nil:
		nodes, edges, viewport := cloneFlowNodes(w.Flow.Nodes), cloneFlowEdges(w.Flow.Edges), w.Flow.Viewport
		for i := range nodes {
			nodes[i].Dragging = false
		}
		return func(dst *Widget) error {
			if dst.Flow == nil {
				return mismatch
			}
			dst.Flow.Nodes, dst.Flow.Edges, dst.Flow.Viewport = cloneFlowNodes(nodes), cloneFlowEdges(edges), viewport
			dst.Flow.fitPending = false
			if dst.Flow.sync != nil {
				dst.Flow.sync()
			}
			return nil
		}
	}
	return func(*Widget) error { return nil }
}
