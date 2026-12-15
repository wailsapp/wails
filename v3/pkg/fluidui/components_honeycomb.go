package fluidui

import "slices"

// newHoneycomb owns a copy of the dataset and renders native hexagonal tiles.
// Label and Description name the accessible group; Label defaults to the
// options Title. OnChange receives a tile, OnClear receives no selection, and
// OnActivate runs for Enter/Space.
func newHoneycomb(id string, props honeycombProps) Element {
	options := props.Options
	options.Tiles = slices.Clone(options.Tiles)
	options.Colors = slices.Clone(options.Colors)
	options.Min, options.Max = copyElementValue(options.Min), copyElementValue(options.Max)
	options.Selection = copyElementValue(options.Selection)
	w := cloneElementWidget(&Widget{ID: id, Kind: honeycombKind, honeycomb: &options})
	label := props.Label
	if label == "" {
		label = options.Title
	}
	if label != "" || props.Description != "" {
		w.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label, Description: props.Description}
	}
	w.OnEvent = func(event Event) {
		switch event.Type {
		case Change:
			if selection, ok := event.Value.(honeycombSelection); ok {
				if props.OnChange != nil {
					props.OnChange(selection)
				}
			} else if props.OnClear != nil {
				props.OnClear()
			}
		case Commit:
			if selection, ok := event.Value.(honeycombSelection); ok && props.OnActivate != nil {
				props.OnActivate(selection)
			}
		}
	}
	return Element{Widget: w}
}
