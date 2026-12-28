package fluidui

import (
	"errors"
	"fmt"
)

// BindValue connects the picker to r as a hex colour, both ways, as Element.BindValue
// does for a control. A picker is not an Element: it reaches the tree through
// Widgets, so call this once those are registered, on the UI thread. An empty value
// leaves the colour as it is.
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error) {
	if p.app == nil {
		return nil, errors.New("a colour picker binds once its Widgets are registered")
	}
	unbind, err = Bind(p.app, p.id, r, Target[string]{Name: "value",
		Apply: func(_ *UI, _ *Widget, value string) error {
			if value == "" {
				return nil
			}
			parsed, ok := ParseHexColor(value)
			if !ok {
				return fmt.Errorf("%q is not a color; use #rrggbb", value)
			}
			p.SetColor(parsed)
			return nil
		},
		Read: func(_ *UI, _ *Widget, event Event) (string, bool) {
			value, ok := event.Value.(string)
			return value, ok && event.Type == Change
		},
	})
	p.bound = err == nil
	return unbind, err
}
