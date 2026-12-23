package fluidui

import "fmt"

// Direction supplies inherited visual flow to components that support it.
// The empty value inherits; a root without an override uses LeftToRight.
// It also sets text direction and mirrors logical flex insets, padding, margins,
// row flow and alignment. Nested direction containers override their ancestors.
type Direction string

const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)

func validateDirection(direction Direction) error {
	if direction != "" && direction != LeftToRight && direction != RightToLeft {
		return fmt.Errorf("unknown widget direction %q", direction)
	}
	return nil
}

// Follow current Parent IDs, including direct retained-tree edits. Portals retain
// inherited direction even though they paint outside their parent's clipping.
func (ui *UI) widgetDirection(w *Widget) Direction {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.component != nil {
			if c, ok := w.component.state.(directionContext); ok {
				return c.direction
			}
		}
		if w.Direction != "" {
			return w.Direction
		}
		w = ui.byID[w.Parent]
	}
	return LeftToRight
}
