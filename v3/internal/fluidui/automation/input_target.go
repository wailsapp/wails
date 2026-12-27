package automation

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A pointer event can name its widget instead of a point: it goes to the
// widget's hit point, as Inspect reports it in hit_point. The point is found
// when the event runs, so a batch can click a control that an earlier event
// in it revealed, moved or scrolled into view, and an agent need not read
// the tree again between steps.

// targetTypes are the events that may name a target.
var targetTypes = map[string]bool{"move": true, "down": true, "up": true, "click": true, "scroll": true}

func (e InputEvent) validateTarget() error {
	if e.Target == "" {
		return nil
	}
	if !targetTypes[e.Type] {
		return fmt.Errorf("target is only supported for move, down, up, click and scroll events")
	}
	if e.X != 0 || e.Y != 0 {
		return fmt.Errorf("give target or x and y, not both")
	}
	if len(e.Target) > 1024 {
		return fmt.Errorf("target exceeds 1,024 bytes")
	}
	return nil
}

// resolveTarget gives e the hit point of the widget it targets, as the tree
// stands now. An event without a target is returned unchanged.
func resolveTarget(app *fluidui.UI, e InputEvent) (InputEvent, error) {
	if e.Target == "" {
		return e, nil
	}
	if _, ok := app.Lookup(e.Target); !ok {
		return e, fmt.Errorf("no widget %q; inspect lists the widget IDs", e.Target)
	}
	if !app.Visible(e.Target) {
		return e, fmt.Errorf("widget %q is hidden", e.Target)
	}
	x, y, _ := app.HitPoint(e.Target)
	e.X, e.Y, e.Target = x, y, ""
	return e, nil
}
