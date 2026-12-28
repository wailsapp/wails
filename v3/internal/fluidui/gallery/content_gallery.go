package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// ContentGallery adds fixed references for inline hints, loading and empty/list
// content. The native adapter animates spinners; reference captures fix phase.
func ContentGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	for _, w := range []*Widget{
		{ID: "key-control", Kind: KbdKind, Text: "Ctrl", Bounds: Rect{32, 92, 36, 20}},
		{ID: "key-k", Kind: KbdKind, Text: "K", Bounds: Rect{72, 92, 20, 20}},
		{ID: "key-enter", Kind: KbdKind, Text: "Enter", Bounds: Rect{108, 92, 40, 20}},
		{ID: "spinner", Kind: SpinnerKind, Bounds: Rect{400, 92, 16, 16}},
		{ID: "spinner-large", Kind: SpinnerKind, Value: .25, Bounds: Rect{440, 88, 24, 24}},
		{ID: "empty", Kind: EmptyKind, Text: "No items yet", Content: "Start by adding your first item.", Icon: "info", Bounds: Rect{32, 144, 340, 232}},
		{ID: "empty-search", Kind: EmptyKind, Text: "No results", Content: "Try a different search.", Bounds: Rect{400, 144, 340, 232}},
		{ID: "item-outline", Kind: ItemKind, Text: "Workspace ready", Content: "Your settings are saved.", Icon: "info", Variant: Outline, Bounds: Rect{32, 394, 340, 80}},
		{ID: "item-muted", Kind: ItemKind, Text: "New notification", Content: "A teammate joined your workspace.", Variant: Secondary, Bounds: Rect{400, 394, 340, 80}},
	} {
		galleryAdd(app, w)
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go content components", 22, 600, r.Theme.Foreground, false)
		r.Label(Rect{32, 62, 340, 22}, "Keyboard shortcuts")
		r.Label(Rect{400, 62, 340, 22}, "Loading")
		galleryFooter(r, "Keyboard hints, loading, empty states and list items.")
	}
}
