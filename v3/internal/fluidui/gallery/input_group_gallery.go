package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

func InputGroupGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	add := func(w *Widget) { galleryAdd(app, w) }
	group := func(id string, x, y, h float64) {
		add(&Widget{ID: id, Kind: InputGroupKind, Bounds: Rect{x, y, 340, h}})
	}
	addon := func(id, parent string, align InputGroupAlign) {
		add(&Widget{ID: id, Parent: parent, Kind: InputGroupAddonKind, InputGroupAddon: &InputGroupAddonOptions{Align: align}})
	}
	text := func(id, parent, value string) {
		add(&Widget{ID: id, Parent: parent, Kind: InputGroupTextKind, Text: value})
	}
	group("inputgroup-search", 32, 92, 36)
	add(&Widget{ID: "search-input", Parent: "inputgroup-search", Kind: InputKind, Placeholder: "Search components..."})
	addon("search-prefix", "inputgroup-search", InputGroupInlineStart)
	text("find", "search-prefix", "Find")
	addon("search-suffix", "inputgroup-search", InputGroupInlineEnd)
	text("results", "search-suffix", "12 results")
	group("inputgroup-copy", 400, 92, 36)
	add(&Widget{ID: "copy-input", Parent: "inputgroup-copy", Kind: InputKind, Text: "Native UI"})
	addon("copy-addon", "inputgroup-copy", InputGroupInlineEnd)
	add(&Widget{ID: "copy-button", Parent: "copy-addon", Kind: InputGroupButtonKind, Text: "Copy", Variant: Secondary})
	group("inputgroup-compose", 32, 192, 152)
	add(&Widget{ID: "compose-input", Parent: "inputgroup-compose", Kind: TextareaKind, Text: "Describe your project.\nAdd a few details...", Flex: &FlexStyle{MinHeight: Px(64)}})
	addon("compose-addon", "inputgroup-compose", InputGroupBlockEnd)
	add(&Widget{ID: "compose-count", Parent: "compose-addon", Kind: InputGroupTextKind, Text: "0 / 280", Flex: &FlexStyle{Grow: 1}})
	add(&Widget{ID: "compose-send", Parent: "compose-addon", Kind: InputGroupButtonKind, Text: "Send", Variant: Default})
	group("inputgroup-invalid", 400, 192, 36)
	add(&Widget{ID: "invalid-input", Parent: "inputgroup-invalid", Kind: InputKind, Text: "invalid value", Invalid: true})
	addon("invalid-addon", "inputgroup-invalid", InputGroupInlineStart)
	text("invalid-prefix", "invalid-addon", "@")
	group("inputgroup-disabled", 400, 272, 36)
	byID(app, "inputgroup-disabled").Disabled = true
	add(&Widget{ID: "disabled-input", Parent: "inputgroup-disabled", Kind: InputKind, Text: "Unavailable"})
	addon("disabled-addon", "inputgroup-disabled", InputGroupInlineEnd)
	text("disabled-unit", "disabled-addon", "px")
	group("inputgroup-focused", 400, 392, 36)
	add(&Widget{ID: "focused-input", Parent: "inputgroup-focused", Kind: InputKind, Text: "Focus stays in Go"})
	addon("focused-addon", "inputgroup-focused", InputGroupInlineEnd)
	text("focused-unit", "focused-addon", "px")
	focusWidget(app, byID(app, "focused-input"), true)
	status := "Addons share the frame. Editing and buttons keep their behaviour."
	app.OnEvent = func(e Event) {
		if e.Type == Click || e.Type == Change {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Input groups", 22, 600, r.Theme.Foreground, false)
		for _, l := range []struct {
			x, y float64
			text string
		}{{32, 62, "Search with addons"}, {400, 62, "Compact action"}, {32, 162, "Textarea and block addon"}, {400, 162, "Invalid"}, {400, 242, "Disabled"}, {400, 362, "Focused"}} {
			r.Label(Rect{l.x, l.y, 340, 22}, l.text)
		}
		galleryFooter(r, status)
	}
}
