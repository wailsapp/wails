package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// HoverCardGallery keeps two previews initially open for deterministic visual
// comparisons. Closing and revisiting either trigger exercises the real delays.
func HoverCardGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	galleryAdd(app, &Widget{ID: "hover-trigger", Kind: ButtonKind, Variant: Link, Text: "@shadcn", Bounds: Rect{112, 92, 128, 36}})
	galleryAdd(app, &Widget{ID: "hover-preview", Kind: HoverCardKind, Text: "@shadcn", Content: "Go widgets with browser-style layout, scrolling, and keyboard input.", Open: true, HoverCard: &HoverCardOptions{AnchorID: "hover-trigger"}})
	galleryAdd(app, &Widget{ID: "hover-above-trigger", Kind: ButtonKind, Variant: Link, Text: "Rendering details", Bounds: Rect{512, 392, 192, 36}})
	galleryAdd(app, &Widget{ID: "hover-above", Kind: HoverCardKind, Text: "Rendering details", Content: "Themed components share one layout and event model.", Open: true, HoverCard: &HoverCardOptions{AnchorID: "hover-above-trigger", Side: HoverTop}})
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Hover previews", 22, 600, r.Theme.Foreground, false)
		r.Label(Rect{48, 62, 300, 22}, "Delayed pointer and focus preview")
		r.Label(Rect{448, 62, 292, 22}, "Positioned above the trigger")
		galleryFooter(r, "Hover or focus a trigger. Drag across preview text to select it.")
	}
}
