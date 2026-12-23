package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// StructureGallery exercises state-preserving disclosure and both panel axes.
func StructureGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	galleryAdd(app, &Widget{ID: "collapsible", Kind: CollapsibleKind, Open: true, Bounds: Rect{32, 92, 340, 350}, Flex: &FlexStyle{Direction: Column, Width: Px(340), Height: Px(350), Gap: 12}})
	galleryAdd(app, &Widget{ID: "details-trigger", Parent: "collapsible", Kind: ButtonKind, Text: "Project details", Trigger: "collapsible", Variant: Outline, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	galleryAdd(app, &Widget{ID: "details", Parent: "collapsible", Kind: CollapsibleContentKind, Flex: &FlexStyle{Direction: Column, Gap: 12}})
	for _, w := range []*Widget{
		{ID: "details-name-label", Kind: LabelKind, Text: "Name", Flex: &FlexStyle{Height: Px(22), NoShrink: true}},
		{ID: "details-name", Kind: InputKind, Text: "Native UI", Flex: &FlexStyle{Height: Px(36), NoShrink: true}},
		{ID: "details-notes-label", Kind: LabelKind, Text: "Notes", Flex: &FlexStyle{Height: Px(22), NoShrink: true}},
		{ID: "details-notes", Kind: TextareaKind, Text: "State stays in Go when this section closes.", Flex: &FlexStyle{Height: Px(96), NoShrink: true}},
	} {
		w.Parent = "details"
		galleryAdd(app, w)
	}
	for _, g := range []struct {
		id            string
		b             Rect
		vertical      bool
		first, second string
		ratio         float64
	}{{"horizontal", Rect{401, 93, 338, 156}, false, "Navigation", "Workspace", 40}, {"vertical", Rect{401, 281, 338, 160}, true, "Preview", "Inspector", 50}} {
		galleryAdd(app, &Widget{ID: g.id, Kind: ResizableKind, Bounds: g.b, Resizable: &ResizableOptions{Vertical: g.vertical, WithHandle: true, Panels: map[string]ResizablePanelOptions{g.id + "-first": {Size: g.ratio, MinSize: 15}, g.id + "-second": {Size: 100 - g.ratio, MinSize: 20}}}})
		for index, text := range []string{g.first, g.second} {
			id := g.id + "-first"
			if index == 1 {
				id = g.id + "-second"
			}
			galleryAdd(app, &Widget{ID: id, Parent: g.id, Kind: CustomKind, Paint: func(r *Renderer, b Rect) {
				if index == 0 {
					r.Fill(b, 0, r.Theme.Muted)
				}
				r.Text(Rect{b.X, b.Y + (b.H-21)/2, b.W, 21}, text, 14, 400, r.Theme.Foreground, true)
			}})
		}
	}
	status := "Collapse preserves values. Drag handles or use arrow keys."
	app.OnEvent = func(e Event) {
		if e.Type == Commit || e.Type == OpenChange {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Collapsible and resizable", 22, 600, r.Theme.Foreground, false)
		r.Label(Rect{32, 62, 340, 22}, "Preserved form state")
		r.Label(Rect{400, 62, 340, 22}, "Resizable panels")
		r.Border(Rect{400, 92, 340, 158}, 8, 1, r.Theme.Border)
		r.Border(Rect{400, 280, 340, 162}, 8, 1, r.Theme.Border)
		galleryFooter(r, status)
	}
}
