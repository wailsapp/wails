package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// SelectionGallery shows closed, disabled and open select controls.
func SelectionGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	options := []SelectOption{{Value: "go", Label: "Go"}, {Value: "rust", Label: "Rust"}, {Value: "typescript", Label: "TypeScript", Disabled: true}, {Value: "python", Label: "Python"}}
	for _, w := range []*Widget{
		{ID: "language", Kind: SelectKind, Bounds: Rect{32, 100, 220, 36}, Choice: "go", Options: options},
		{ID: "placeholder", Kind: SelectKind, Bounds: Rect{284, 100, 220, 36}, Placeholder: "Choose a language", Options: options},
		{ID: "disabled-select", Kind: SelectKind, Bounds: Rect{536, 100, 204, 36}, Choice: "go", Options: options, Disabled: true},
		{ID: "open-select", Kind: SelectKind, Bounds: Rect{32, 212, 220, 36}, Choice: "rust", Options: options},
	} {
		if err := app.Add(w); err != nil {
			panic(err)
		}
	}
	if err := app.OpenSelect("open-select"); err != nil {
		panic(err)
	}
	status := "Choose a language. Go receives its value."
	app.OnEvent = func(e Event) {
		if e.Type == Change || e.Type == OpenChange {
			status = eventText(e)
		}
	}
	paint := func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go selection", 22, 600, r.Theme.Foreground, false)
		r.Label(Rect{32, 70, 220, 22}, "Language")
		r.Label(Rect{284, 70, 220, 22}, "Placeholder")
		r.Label(Rect{536, 70, 204, 22}, "Disabled")
		r.Label(Rect{32, 182, 220, 22}, "Open menu")
		r.Card(Rect{32, 494, 708, 110})
		r.Label(Rect{56, 514, 660, 22}, "Go events")
		bodyText(r, Rect{56, 546, 660, 26}, status, r.Theme.MutedForeground)
	}
	return app, paint
}
