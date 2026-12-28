package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// GalleryView selects one of the reference scenes.
func GalleryView(view string, theme Theme) (*UI, func(*Renderer), error) {
	switch view {
	case "tabs":
		app, paint := TabsGallery(theme)
		return app, paint, nil
	case "catalog":
		catalog, err := NewComponentCatalog(theme)
		if err != nil {
			return nil, nil, err
		}
		return catalog.UI, func(r *Renderer) { r.Theme = catalog.Theme }, nil
	case "colorpicker":
		app, paint := ColorPickerGallery(theme)
		return app, paint, nil
	case "contextmenu":
		app, paint := ContextMenuGallery(theme)
		return app, paint, nil
	case "combobox":
		app, paint := ComboboxGallery(theme)
		return app, paint, nil
	case "otp":
		app, paint := InputOTPGallery(theme)
		return app, paint, nil
	case "inputgroup":
		app, paint := InputGroupGallery(theme)
		return app, paint, nil
	case "hovercard":
		app, paint := HoverCardGallery(theme)
		return app, paint, nil
	case "buttongroup":
		app, paint := ButtonGroupGallery(theme)
		return app, paint, nil
	case "flex":
		app, paint := FlexGallery(theme)
		return app, paint, nil
	case "controls":
		app, paint := Gallery(theme)
		return app, paint, nil
	case "groups":
		app, paint := GroupsGallery(theme)
		return app, paint, nil
	case "selection":
		app, paint := SelectionGallery(theme)
		return app, paint, nil
	case "scroll":
		app, paint := ScrollGallery(theme)
		return app, paint, nil
	case "variety":
		app, paint := VarietyGallery(theme)
		return app, paint, nil
	case "content":
		app, paint := ContentGallery(theme)
		return app, paint, nil
	case "command":
		app, paint := CommandGallery(theme)
		return app, paint, nil
	case "sheet":
		app, paint := SheetGallery(theme)
		return app, paint, nil
	case "alertdialog":
		app, paint := AlertDialogGallery(theme)
		return app, paint, nil
	case "structure":
		app, paint := StructureGallery(theme)
		return app, paint, nil
	case "calendar":
		app, paint := CalendarGallery(theme)
		return app, paint, nil
	case "media":
		app, paint := MediaGallery(theme)
		return app, paint, nil
	case "overlays", "dialog":
		app, paint := OverlaysGallery(theme, view == "dialog")
		return app, paint, nil
	case "menus":
		app, paint := MenuGallery(theme)
		return app, paint, nil
	default:
		return nil, nil, fmt.Errorf("unknown gallery view %q", view)
	}
}

// GroupsGallery demonstrates group selection and multiline text events.
func GroupsGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	add := func(w *Widget) {
		if err := app.Add(w); err != nil {
			panic(err)
		}
	}
	add(&Widget{ID: "account", Kind: TabKind, Group: "settings", Bounds: Rect{35, 83.5, 100, 29}, Text: "Account", Checked: true})
	add(&Widget{ID: "password", Kind: TabKind, Group: "settings", Bounds: Rect{135, 83.5, 100, 29}, Text: "Password"})
	add(&Widget{ID: "tab-disabled", Kind: TabKind, Group: "settings", Bounds: Rect{235, 83.5, 100, 29}, Text: "Disabled", Disabled: true})
	for i, choice := range []string{"Personal", "Team", "Enterprise"} {
		add(&Widget{ID: "plan-" + choice, Kind: RadioKind, Group: "plan", Choice: choice, Bounds: Rect{32 + float64(i)*168, 210, 16, 16}, Checked: i == 0, Disabled: i == 2})
	}
	first := &Widget{ID: "faq-one", Kind: AccordionKind, Group: "faq", Bounds: Rect{32, 256, 340, 52}, Text: "Can Go handle events?", Content: "Yes. Callbacks receive the updated value.", Checked: true, Collapsible: true}
	second := &Widget{ID: "faq-two", Kind: AccordionKind, Group: "faq", Bounds: Rect{32, 345, 340, 52}, Text: "Does this use a webview?", Content: "No. Ebitengine presents the native surface.", Collapsible: true}
	add(first)
	add(second)
	add(&Widget{ID: "notes", Kind: TextareaKind, Bounds: Rect{400, 250, 340, 128}, Text: "Go receives each edit.\nMultiline text stays in Go."})
	add(&Widget{ID: "notes-empty", Kind: TextareaKind, Bounds: Rect{400, 408, 340, 64}, Placeholder: "Write a message..."})
	status := "Arrow keys select a group. Enter adds a new line."
	app.OnEvent = func(e Event) {
		if e.Type == Click || e.Type == Change || e.Type == Commit {
			status = eventText(e)
		}
		if e.Type == Change && e.Group == "faq" {
			second.Bounds.Y = 309
			if first.Checked {
				second.Bounds.Y += 36
			}
		}
	}
	paint := func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go groups and text", 22, 600, r.Theme.Foreground, false)
		r.TabsList(Rect{32, 80, 306, 36}, Default)
		value, _ := app.GroupValue("settings")
		content := "Account settings respond to Go selection events."
		if value == "password" {
			content = "Password settings respond to Go selection events."
		}
		bodyText(r, Rect{32, 128, 708, 40}, content, r.Theme.Foreground)
		r.Label(Rect{32, 176, 340, 22}, "Plan")
		for i, choice := range []string{"Personal", "Team", "Enterprise"} {
			r.Label(Rect{56 + float64(i)*168, 207, 140, 22}, choice)
		}
		r.Separator(Rect{32, second.Bounds.Y - 1, 340, 1})
		r.Label(Rect{400, 220, 340, 22}, "Notes")
		r.Label(Rect{400, 386, 340, 22}, "Message")
		r.Card(Rect{32, 494, 708, 110})
		r.Label(Rect{56, 514, 660, 22}, "Go events")
		bodyText(r, Rect{56, 546, 660, 26}, status, r.Theme.MutedForeground)
	}
	return app, paint
}
