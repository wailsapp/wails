package borealis

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
)

// SelectionGold returns the solid navigation-selection accent. The historical
// name is retained for callers; selection now uses the same iris as actions in
// both modes. Pair it with PrimaryForeground.
func SelectionGold(t fluidui.Theme) color.NRGBA { return t.Primary }

// SelectionRange returns the selected calendar-range accent. A selected range
// shares the action hue, keeping it separate from destructive status. Pair it
// with PrimaryForeground; use Accent for a quieter selection wash.
func SelectionRange(t fluidui.Theme) color.NRGBA { return t.Primary }
