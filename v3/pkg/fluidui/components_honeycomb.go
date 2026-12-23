package fluidui

import "slices"

// newHoneycomb owns a copy of the dataset and renders native hexagonal tiles.
// Label and Description name the accessible group; Label defaults to the
// options Title. OnChange receives a tile, OnClear receives no selection, and
// OnActivate runs for Enter/Space.
func newHoneycomb(id string, props HoneycombProps) Element {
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
			if selection, ok := event.Value.(HoneycombSelection); ok {
				if props.OnChange != nil {
					props.OnChange(selection)
				}
			} else if props.OnClear != nil {
				props.OnClear()
			}
		case Commit:
			if selection, ok := event.Value.(HoneycombSelection); ok && props.OnActivate != nil {
				props.OnActivate(selection)
			}
		}
	}
	return Element{Widget: w}
}

// NewHoneycomb draws values as a hexagonal tile chart, coloured from low to high,
// with a legend, a tooltip on hover, and a selection the keyboard can move. It
// owns a copy of the tiles.
func NewHoneycomb(props HoneycombProps) Element {
	return newHoneycomb(placeholderID(), props)
}
