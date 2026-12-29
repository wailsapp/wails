package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// ComboboxGallery shows an editable open list, a clearable selection, and a
// disabled input. Its initial state is deterministic for browser comparisons.
func ComboboxGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	app.Viewport = Rect{W: 772, H: 636}
	options := []ComboboxOption{
		{Value: "next", Text: "Next.js"},
		{Value: "svelte", Text: "Svelte"},
		{Value: "vue", Text: "Vue.js"},
		{Value: "nuxt", Text: "Nuxt.js", Disabled: true},
		{Value: "remix", Text: "Remix"},
	}
	galleryAdd(app, &Widget{ID: "combobox", Kind: ComboboxKind, Bounds: Rect{32, 92, 280, 36}, Placeholder: "Select a framework", Combobox: &ComboboxOptions{Options: options}})
	galleryAdd(app, &Widget{ID: "combobox-selected", Kind: ComboboxKind, Bounds: Rect{400, 92, 280, 36}, Placeholder: "Select a framework", Combobox: &ComboboxOptions{Options: options, Selected: "svelte", ShowClear: true}})
	galleryAdd(app, &Widget{ID: "combobox-disabled", Kind: ComboboxKind, Bounds: Rect{400, 224, 280, 36}, Placeholder: "Select a framework", Disabled: true, Combobox: &ComboboxOptions{Options: options, Selected: "vue"}})
	_ = app.OpenCombobox("combobox")
	status := "Type to filter, use arrow keys, and press Enter to select."
	app.OnEvent = func(e Event) {
		if e.Type == Change && e.ID == "combobox" || e.Type == Change && e.ID == "combobox-selected" {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Combobox", 22, 600, r.Theme.Foreground, false)
		r.Label(Rect{32, 62, 280, 22}, "Framework")
		r.Label(Rect{400, 62, 280, 22}, "Selected and clearable")
		r.Label(Rect{400, 194, 280, 22}, "Disabled")
		galleryFooter(r, status)
	}
}
