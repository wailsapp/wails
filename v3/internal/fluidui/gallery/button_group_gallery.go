package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// ButtonGroupGallery exercises joined edges, independent button states, nested
// groups, and noninteractive text and separators.
func ButtonGroupGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	group := func(id, parent string, x, y float64, vertical bool, width float64) {
		w := &Widget{ID: id, Parent: parent, Kind: ButtonGroupKind, Bounds: Rect{X: x, Y: y}, ButtonGroup: &ButtonGroupOptions{Vertical: vertical}}
		if width > 0 {
			w.Flex = &FlexStyle{Width: Px(width)}
		}
		galleryAdd(app, w)
	}
	button := func(id, parent, text string, variant Variant) *Widget {
		w := &Widget{ID: id, Parent: parent, Kind: ButtonKind, Text: text, Variant: variant}
		galleryAdd(app, w)
		return w
	}
	group("horizontal", "", 32, 92, false, 0)
	for _, label := range []string{"Archive", "Report", "Delete"} {
		button("horizontal-"+label, "horizontal", label, Outline)
	}
	group("vertical", "", 400, 92, true, 140)
	for _, label := range []string{"Profile", "Billing", "Settings"} {
		button("vertical-"+label, "vertical", label, Outline)
	}
	group("price", "", 32, 186, false, 0)
	galleryAdd(app, &Widget{ID: "currency", Parent: "price", Kind: ButtonGroupTextKind, Text: "$"})
	button("amount", "price", "Amount", Outline)
	galleryAdd(app, &Widget{ID: "unit", Parent: "price", Kind: ButtonGroupTextKind, Text: "USD"})
	group("save", "", 32, 244, false, 0)
	button("save-action", "save", "Save", Default)
	galleryAdd(app, &Widget{ID: "save-separator", Parent: "save", Kind: ButtonGroupSeparatorKind})
	button("save-more", "save", "More", Default)
	group("nested", "", 32, 338, false, 0)
	group("history", "nested", 0, 0, false, 0)
	button("previous", "history", "Previous", Outline)
	button("next", "history", "Next", Outline)
	group("edits", "nested", 0, 0, false, 0)
	button("undo", "edits", "Undo", Outline)
	button("redo", "edits", "Redo", Outline)
	group("states", "", 400, 286, false, 0)
	button("enabled", "states", "Enabled", Outline)
	button("disabled", "states", "Disabled", Outline).Disabled = true
	button("invalid", "states", "Invalid", Outline).Invalid = true
	status := "Tab visits each button. Enter and Space activate it."
	app.OnEvent = func(e Event) {
		if e.Type == Click {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Button groups", 22, 600, r.Theme.Foreground, false)
		for _, label := range []struct {
			x, y float64
			text string
		}{{32, 62, "Horizontal"}, {400, 62, "Vertical"}, {32, 156, "Text and separators"}, {32, 308, "Nested groups"}, {400, 256, "States"}} {
			r.Label(Rect{label.x, label.y, 340, 22}, label.text)
		}
		galleryFooter(r, status)
	}
}
