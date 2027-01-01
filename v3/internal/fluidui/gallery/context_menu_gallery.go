package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

func contextMenuExampleOptions() []SelectOption {
	return []SelectOption{
		{Kind: MenuLabel, Label: "Workspace", Inset: true},
		{Value: "back", Label: "Back", Inset: true},
		{Value: "forward", Label: "Forward", Inset: true, Disabled: true},
		{Kind: MenuSeparator},
		{Value: "bookmarks", Label: "Show bookmarks", Kind: MenuCheckbox, Checked: true},
		{Value: "tools", Label: "More tools", Inset: true, SubmenuWidth: 196, Children: []SelectOption{
			{Value: "save", Label: "Save page as…"},
			{Value: "shortcut", Label: "Create shortcut…"},
			{Kind: MenuSeparator},
			{Value: "developer", Label: "Developer tools", Children: []SelectOption{
				{Value: "inspect", Label: "Inspect"},
				{Value: "source", Label: "View source"},
			}},
		}},
		{Kind: MenuSeparator},
		{Value: "personal", Label: "Personal", Kind: MenuRadio, Group: "workspace", Checked: true},
		{Value: "team", Label: "Team", Kind: MenuRadio, Group: "workspace"},
		{Kind: MenuSeparator},
		{Value: "delete", Label: "Delete workspace", Inset: true, Variant: Destructive},
	}
}

func ContextMenuGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	galleryAdd(app, &Widget{ID: "contextmenu-target", Kind: ContextMenuKind, Bounds: Rect{32, 92, 300, 180},
		PopupBounds: Rect{W: 240}, Options: contextMenuExampleOptions(), Paint: func(r *Renderer, b Rect) {
			r.Border(b, 8, 1, r.Theme.Border)
			r.Text(b, "Right-click here", 14, 400, r.Theme.MutedForeground, true)
		}})
	_ = app.OpenContextMenu("contextmenu-target", 292, 112)
	openContextSubmenu(app)
	status := "Right-click, use Shift+F10, or explore nested actions."
	app.OnEvent = func(e Event) {
		if e.Type == Click || e.Type == Change || e.Type == OpenChange {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go context menus", 22, 600, r.Theme.Foreground, false)
		galleryFooter(r, status)
	}
}

// openContextSubmenu walks to the nested entry as a keyboard user would.
func openContextSubmenu(app *UI) {
	app.KeyDown(KeyHome, false)
	app.KeyDown(KeyDown, false)
	app.KeyDown(KeyDown, false)
	app.KeyDown(KeyRight, false)
}
