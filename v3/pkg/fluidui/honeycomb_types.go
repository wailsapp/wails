package fluidui

import "image/color"

// HoneycombTile is one value in a hexagonal tile layout. Key must be unique and
// nonempty; Label defaults to Key. Color and DarkColor optionally override the
// value colour mapping for this tile. A zero alpha means "use the mapping".
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}

// HoneycombOptions describes a data-driven hexagonal tile chart. Values are
// mapped to colours using ColorMap when set, otherwise Colors, otherwise the
// theme chart palette. Colors are treated as a low-to-high gradient with linear
// interpolation. Min/Max optionally override that value domain. The default theme palette reverses in dark mode so larger values stay bright.
//
// Hovering a tile shows its details; click or keyboard navigation updates Selection
// with a Change event. Enter/Space emits Commit. Empty Tiles render an explicit
// empty state. Options and data must not be mutated during Draw.
type HoneycombOptions struct {
	Tiles                               []HoneycombTile
	Title, Description                  string
	HideLegend, HideTooltip, HideValues bool
	Min, Max                            *float64
	Colors                              []color.NRGBA
	ColorMap                            func(value, min, max float64) color.NRGBA
	ValueFormat                         func(float64) string
	Selection                           *HoneycombSelection

	// hover is the tile under the pointer, which the chart keeps for itself.
	hover *HoneycombSelection
}

// HoneycombSelection identifies one tile by dataset index. Key, Label and Value
// are refreshed from the dataset, so they never carry stale application values.
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}

// HoneycombProps configures NewHoneycomb. Label and Description name the chart for
// assistive technology; Label defaults to the title. OnChange hears a new selection,
// OnClear a cleared one, and OnActivate Enter or Space on the selected tile.
type HoneycombProps struct {
	Options     HoneycombOptions
	Label       string
	Description string
	OnChange    func(HoneycombSelection)
	OnClear     func()
	OnActivate  func(HoneycombSelection)
}
