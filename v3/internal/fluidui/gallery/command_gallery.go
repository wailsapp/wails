package gallery

import . "github.com/wailsapp/wails/v3/pkg/fluidui"

// CommandGallery compares complete, filtered and empty lists with cmdk.
func CommandGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	items := []CommandItem{{ID: "calendar", Text: "Calendar", Group: "suggestions"}, {ID: "search", Text: "Search files", Group: "suggestions"}, {ID: "calculator", Text: "Calculator", Group: "suggestions", Disabled: true}, {ID: "profile", Text: "Profile", Group: "settings", Shortcut: "Ctrl+P"}, {ID: "billing", Text: "Billing", Group: "settings", Shortcut: "Ctrl+B"}}
	groups := []CommandGroup{{ID: "suggestions", Heading: "Suggestions"}, {ID: "settings", Heading: "Settings", SeparatorBefore: true}}
	for _, c := range []struct {
		id, query string
		b         Rect
	}{{"command", "", Rect{32, 92, 340, 350}}, {"command-filtered", "prof", Rect{400, 92, 340, 174}}, {"command-empty", "zzz", Rect{400, 300, 340, 142}}} {
		galleryAdd(app, &Widget{ID: c.id, Kind: CommandKind, Bounds: c.b, Command: &CommandOptions{Items: items, Groups: groups, Query: c.query}})
	}
	status := "Search, use arrow keys, and press Enter to run a command."
	app.OnEvent = func(e Event) {
		if e.Type == Commit {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Command search", 22, 600, r.Theme.Foreground, false)
		r.Label(Rect{32, 62, 340, 22}, "Commands")
		r.Label(Rect{400, 62, 340, 22}, "Filtered results")
		galleryFooter(r, status)
	}
}
