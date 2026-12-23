package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

func galleryAdd(app *UI, w *Widget) {
	if err := app.Add(w); err != nil {
		panic(err)
	}
}

func galleryFooter(r *Renderer, status string) {
	r.Card(Rect{32, 494, 708, 110})
	r.Label(Rect{56, 514, 660, 22}, "Go events")
	bodyText(r, Rect{56, 546, 660, 26}, status, r.Theme.MutedForeground)
}

func ScrollGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	galleryAdd(app, &Widget{ID: "vertical", Kind: ScrollAreaKind, Bounds: Rect{32, 92, 340, 332}, Variant: Outline, ContentHeight: 728})
	galleryAdd(app, &Widget{ID: "scroll-title", Parent: "vertical", Kind: LabelKind, Bounds: Rect{16, 12, 280, 24}, Text: "Components"})
	variants := []Variant{Default, Secondary, Outline, Ghost}
	for i := 0; i < 12; i++ {
		galleryAdd(app, &Widget{ID: fmt.Sprintf("scroll-button-%d", i), Parent: "vertical", Kind: ButtonKind, Bounds: Rect{16, 52 + float64(i)*52, 296, 36}, Text: fmt.Sprintf("Component %02d", i+1), Variant: variants[i%4]})
	}
	galleryAdd(app, &Widget{ID: "horizontal", Kind: ScrollAreaKind, Bounds: Rect{400, 92, 340, 164}, Variant: Outline, ContentWidth: 864})
	for i := 0; i < 4; i++ {
		galleryAdd(app, &Widget{ID: fmt.Sprintf("scroll-card-%d", i), Parent: "horizontal", Kind: CardKind, Bounds: Rect{16 + float64(i)*212, 16, 196, 128}})
		galleryAdd(app, &Widget{ID: fmt.Sprintf("scroll-card-title-%d", i), Parent: "horizontal", Kind: LabelKind, Bounds: Rect{32 + float64(i)*212, 40, 164, 22}, Text: fmt.Sprintf("Card %d", i+1)})
	}
	galleryAdd(app, &Widget{ID: "nested-outer", Kind: ScrollAreaKind, Bounds: Rect{400, 292, 340, 132}, Variant: Outline, ContentHeight: 260})
	galleryAdd(app, &Widget{ID: "nested-inner", Parent: "nested-outer", Kind: ScrollAreaKind, Bounds: Rect{16, 16, 300, 160}, Variant: Outline, ContentHeight: 480})
	for i := 0; i < 8; i++ {
		galleryAdd(app, &Widget{ID: fmt.Sprintf("nested-button-%d", i), Parent: "nested-inner", Kind: ButtonKind, Bounds: Rect{12, 12 + float64(i)*52, 264, 36}, Text: fmt.Sprintf("Nested action %d", i+1), Variant: Outline})
	}
	_ = app.ScrollTo("vertical", 0, 104)
	_ = app.ScrollTo("horizontal", 120, 0)
	status := "Wheel, drag a scrollbar or use Page Up / Page Down."
	app.OnEvent = func(e Event) {
		if e.Type == Scroll || e.Type == Click {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go scroll areas", 22, 600, r.Theme.Foreground, false)
		galleryFooter(r, status)
	}
}

func VarietyGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	galleryAdd(app, &Widget{ID: "home", Kind: BreadcrumbKind, Bounds: Rect{32, 72, 50, 20}, Text: "Home"})
	galleryAdd(app, &Widget{ID: "components", Kind: BreadcrumbKind, Bounds: Rect{106, 72, 104, 20}, Text: "Components"})
	galleryAdd(app, &Widget{ID: "examples", Kind: BreadcrumbKind, Bounds: Rect{234, 72, 104, 20}, Text: "Examples", Checked: true})
	for i, size := range []float64{24, 32, 40} {
		galleryAdd(app, &Widget{ID: fmt.Sprintf("avatar-%d", i), Kind: AvatarKind, Bounds: Rect{552 + float64(i)*72, 68, size, size}, Text: []string{"AL", "GO", "NY"}[i]})
	}
	galleryAdd(app, &Widget{ID: "alert", Kind: AlertKind, Bounds: Rect{32, 116, 340, 88}, Text: "Changes saved", Content: "Your settings are ready to use.", Icon: "info"})
	galleryAdd(app, &Widget{ID: "alert-error", Kind: AlertKind, Bounds: Rect{400, 116, 340, 88}, Text: "Could not save", Content: "Check the fields and try again.", Icon: "info", Variant: Destructive})
	for i, text := range []string{"Bold", "Italic", "Underline"} {
		galleryAdd(app, &Widget{ID: "format-" + text, Kind: ToggleGroupKind, Group: "format", Choice: text, Multiple: true, Bounds: Rect{32 + float64(i)*108, 248, 100, 36}, Text: text, Variant: Outline, Checked: i == 0})
	}
	for i := 0; i < 5; i++ {
		galleryAdd(app, &Widget{ID: fmt.Sprintf("page-%d", i+1), Kind: PaginationKind, Group: "pages", Choice: fmt.Sprint(i + 1), Bounds: Rect{472 + float64(i)*40, 248, 36, 36}, Text: fmt.Sprint(i + 1), Checked: i == 1})
	}
	columns := []TableColumn{{"Component", 220, false}, {"Status", 180, false}, {"Theme", 170, false}, {"Count", 136, true}}
	var rows [][]string
	for i, text := range []string{"Button", "Select", "Scroll area", "Dialog", "Popover", "Tooltip", "Alert", "Table", "Avatar", "Pagination"} {
		rows = append(rows, []string{text, "Available", "Light + dark", fmt.Sprint(i + 1)})
	}
	galleryAdd(app, &Widget{ID: "table-scroll", Kind: ScrollAreaKind, Bounds: Rect{32, 332, 708, 132}, Variant: Outline, ContentHeight: 410})
	galleryAdd(app, &Widget{ID: "table", Kind: CustomKind, Parent: "table-scroll", Bounds: Rect{0, 0, 706, 410}, Paint: func(r *Renderer, b Rect) { r.Table(b, columns, rows) }})
	status := "New components keep state and events in Go."
	app.OnEvent = func(e Event) {
		if e.Type == Click || e.Type == Change || e.Type == Scroll {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go component variety", 22, 600, r.Theme.Foreground, false)
		drawIcon(r, Rect{84, 75, 14, 14}, "chevron-right", r.Theme.MutedForeground)
		drawIcon(r, Rect{212, 75, 14, 14}, "chevron-right", r.Theme.MutedForeground)
		r.Label(Rect{32, 218, 340, 22}, "Formatting")
		r.Label(Rect{400, 218, 340, 22}, "Pages")
		r.Label(Rect{32, 302, 708, 22}, "Scrollable table")
		galleryFooter(r, status)
	}
}

func OverlaysGallery(theme Theme, dialog bool) (*UI, func(*Renderer)) {
	app := NewUI()
	galleryAdd(app, &Widget{ID: "popover-trigger", Kind: ButtonKind, Bounds: Rect{32, 96, 220, 36}, Text: "Open popover", Variant: Outline, Trigger: "dimensions"})
	galleryAdd(app, &Widget{ID: "dialog-trigger", Kind: ButtonKind, Bounds: Rect{400, 96, 200, 36}, Text: "Edit profile", Variant: Outline, Trigger: "profile"})
	galleryAdd(app, &Widget{ID: "dimensions", Kind: PopoverKind, Bounds: Rect{32, 136, 288, 252}, Text: "Dimensions", Content: "Set the dimensions for this view.", Open: !dialog})
	galleryAdd(app, &Widget{ID: "width-label", Parent: "dimensions", Kind: LabelKind, Bounds: Rect{17, 80, 72, 22}, Text: "Width"})
	galleryAdd(app, &Widget{ID: "width", Parent: "dimensions", Kind: InputKind, Bounds: Rect{101, 73, 170, 36}, Text: "100%"})
	galleryAdd(app, &Widget{ID: "height-label", Parent: "dimensions", Kind: LabelKind, Bounds: Rect{17, 132, 72, 22}, Text: "Height"})
	galleryAdd(app, &Widget{ID: "height", Parent: "dimensions", Kind: InputKind, Bounds: Rect{101, 125, 170, 36}, Text: "300px"})
	galleryAdd(app, &Widget{ID: "auto", Parent: "dimensions", Kind: SwitchKind, Bounds: Rect{17, 192, 32, 18.390625}, Checked: true})
	galleryAdd(app, &Widget{ID: "auto-label", Parent: "dimensions", Kind: LabelKind, Bounds: Rect{61, 189, 204, 22}, Text: "Automatic sizing"})
	galleryAdd(app, &Widget{ID: "profile", Kind: DialogKind, Bounds: Rect{130, 186, 512, 264}, Text: "Edit profile", Content: "Make changes to your profile here.", Open: dialog})
	galleryAdd(app, &Widget{ID: "profile-name", Parent: "profile", Kind: InputKind, Bounds: Rect{25, 85, 462, 36}, Text: "Alex Lee"})
	galleryAdd(app, &Widget{ID: "profile-email", Parent: "profile", Kind: InputKind, Bounds: Rect{25, 137, 462, 36}, Text: "alex@example.com"})
	galleryAdd(app, &Widget{ID: "save-profile", Parent: "profile", Kind: ButtonKind, Bounds: Rect{379, 203, 108, 36}, Text: "Save changes", CloseTarget: "profile"})
	galleryAdd(app, &Widget{ID: "tip", Kind: ButtonKind, Bounds: Rect{552, 444, 188, 36}, Text: "Hover for help", Variant: Outline, Tooltip: "Helpful Go hint", TooltipBounds: Rect{578, 398, 136, 28}})
	if !dialog {
		app.PointerMove(646, 462)
	}
	status := "Escape dismisses overlays. Go receives each edit."
	app.OnEvent = func(e Event) {
		if e.Type == Click || e.Type == Change || e.Type == OpenChange {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go overlays", 22, 600, r.Theme.Foreground, false)
		galleryFooter(r, status)
	}
}

func MenuGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	options := []SelectOption{{Kind: MenuLabel, Label: "Workspace"}, {Value: "edit", Label: "Edit profile"}, {Value: "notifications", Label: "Notifications", Kind: MenuCheckbox, Checked: true}, {Kind: MenuSeparator}, {Value: "personal", Label: "Personal", Kind: MenuRadio, Group: "plan", Checked: true}, {Value: "team", Label: "Team", Kind: MenuRadio, Group: "plan"}, {Kind: MenuSeparator}, {Value: "archive", Label: "Archive", Disabled: true}, {Value: "delete", Label: "Delete workspace", Variant: Destructive}}
	galleryAdd(app, &Widget{ID: "actions", Kind: DropdownKind, Bounds: Rect{32, 96, 220, 36}, Text: "Workspace actions", Variant: Outline, Options: options, PopupBounds: Rect{32, 136, 260, 252}})
	_ = app.OpenMenu("actions")
	status := "Actions and checkable menu items emit Go events."
	app.OnEvent = func(e Event) {
		if e.Type == Click || e.Type == Change || e.Type == OpenChange {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Go menus", 22, 600, r.Theme.Foreground, false)
		galleryFooter(r, status)
	}
}
