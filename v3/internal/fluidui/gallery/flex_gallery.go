package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"io/fs"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// FlexGallery is the responsive showcase. The reference galleries deliberately
// retain fixed positions so raster comparisons remain reproducible.
func FlexGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	app.Motion = DefaultMotion()
	add := func(w *Widget) { galleryAdd(app, w) }
	const cardDragType = "application/x-gallery-card"
	add(&Widget{ID: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Padding: AllEdges(24), Gap: 16}})
	add(&Widget{ID: "header", Parent: "root", Kind: FlexKind, Flex: &FlexStyle{Wrap: Wrap, Gap: 12, AlignItems: AlignCenter, NoShrink: true}})
	add(&Widget{ID: "heading", Parent: "header", Kind: TextKind, Text: "Go flexbox gallery", Size: 22, Weight: 600, Flex: &FlexStyle{Grow: 1, Basis: Px(280), Height: Px(32), MinWidth: Px(220)}})
	add(&Widget{ID: "theme", Parent: "header", Kind: ToggleKind, Text: "Dark mode", Icons: IconSlots{Leading: lucide.Moon}, Checked: theme.Dark, Variant: Outline, Flex: &FlexStyle{Width: Px(136), Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "body", Parent: "root", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 300, 200}, DropTypes: []string{FilesDropType}, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(96)}})
	add(&Widget{ID: "cards", Parent: "body", Kind: FlexKind, Flex: &FlexStyle{Width: Percent(100), Wrap: Wrap, Gap: 16, Padding: AllEdges(2), AlignItems: AlignStart, AlignContent: AlignStart}})
	card := func(id, title string) {
		panel := &Widget{ID: id, Kind: FlexKind, Parent: "cards", Variant: Outline, DropTypes: []string{cardDragType}, Flex: &FlexStyle{Direction: Column, Grow: 1, Basis: Px(320), MinWidth: Px(260), Height: Px(320), Padding: AllEdges(20), Gap: 12}}
		panel.CanDrop = func(e DragEvent) bool {
			source, ok := e.Data.(string)
			return ok && source != id
		}
		add(panel)
		var previousOpacity *float64
		dragOpacity := .35
		add(&Widget{ID: id + "-title", Parent: id, Kind: LabelKind, Text: title, Draggable: true, DragType: cardDragType, DragData: id, Tooltip: "Drag to reorder. Space picks up; arrows choose a card; Enter drops.", Flex: &FlexStyle{Height: Px(22), NoShrink: true}, OnEvent: func(e Event) {
			switch e.Type {
			case DragStart:
				previousOpacity, panel.Opacity = panel.Opacity, &dragOpacity
			case DragEnd:
				panel.Opacity = previousOpacity
			}
		}})
	}
	card("buttons", "Buttons and values")
	byID(app, "buttons").Flex.Height = Px(360)
	add(&Widget{ID: "variants", Parent: "buttons", Kind: FlexKind, Flex: &FlexStyle{Wrap: Wrap, Gap: 8, AlignItems: AlignCenter, NoShrink: true}})
	for i, v := range []Variant{Default, Outline, Destructive, Ghost} {
		icons := IconSlots{Leading: []lucide.Icon{lucide.Download, lucide.Copy, lucide.Trash, lucide.Invalid}[i]}
		if i == 3 {
			icons.Trailing = lucide.ArrowRight
		}
		add(&Widget{ID: fmt.Sprintf("variant-%d", i), Parent: "variants", Kind: ButtonKind, Text: []string{"Download", "Copy", "Delete", "Next"}[i], Icons: icons, Variant: v, Flex: &FlexStyle{Width: Px(112), Height: Px(36), NoShrink: true}})
	}
	addGalleryIconActions(app)
	add(&Widget{ID: "notifications", Parent: "buttons", Kind: FlexKind, Flex: &FlexStyle{Gap: 12, AlignItems: AlignCenter, NoShrink: true}})
	add(&Widget{ID: "notify-switch", Parent: "notifications", Kind: SwitchKind, Checked: true, Flex: &FlexStyle{Width: Px(32), Height: Px(18.390625), NoShrink: true}})
	add(&Widget{ID: "notify-label", Parent: "notifications", Kind: LabelKind, Text: "Notifications", Flex: &FlexStyle{Height: Px(22)}})
	add(&Widget{ID: "volume-label", Parent: "buttons", Kind: LabelKind, Text: "Volume", Flex: &FlexStyle{Height: Px(22)}})
	volume := &Widget{ID: "volume", Parent: "buttons", Kind: SliderKind, Min: 0, Max: 100, Step: 1, Value: 40, Flex: &FlexStyle{Height: Px(20), NoShrink: true}}
	add(volume)
	progress := &Widget{ID: "progress", Parent: "buttons", Kind: ProgressKind, Value: .4, Flex: &FlexStyle{Height: Px(8), NoShrink: true}}
	add(progress)
	add(&Widget{ID: "hints", Parent: "buttons", Kind: FlexKind, Flex: &FlexStyle{Gap: 4, AlignItems: AlignCenter, Height: Px(20), NoShrink: true}})
	add(&Widget{ID: "hint-tab", Parent: "hints", Kind: KbdKind, Text: "Tab", Flex: &FlexStyle{NoShrink: true}})
	add(&Widget{ID: "hint-enter", Parent: "hints", Kind: KbdKind, Text: "Enter", Flex: &FlexStyle{NoShrink: true}})
	add(&Widget{ID: "hint-space", Parent: "hints", Kind: KbdKind, Text: "Space", Flex: &FlexStyle{NoShrink: true}})
	add(&Widget{ID: "loading", Parent: "hints", Kind: SpinnerKind, Flex: &FlexStyle{NoShrink: true}})
	card("form", "Go receives every edit")
	add(&Widget{ID: "name-label", Parent: "form", Kind: LabelKind, Text: "Name", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	add(&Widget{ID: "name", Parent: "form", Kind: InputKind, Text: "Alex Lee", Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "notes-label", Parent: "form", Kind: LabelKind, Text: "Notes", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	add(&Widget{ID: "notes", Parent: "form", Kind: TextareaKind, Text: "Resize the window.\nThe layout stays in Go.", Flex: &FlexStyle{Height: Px(80), NoShrink: true}})
	add(&Widget{ID: "save", Parent: "form", Kind: ButtonKind, Text: "Save changes", Icons: IconSlots{Leading: lucide.Save}, Flex: &FlexStyle{Height: Px(36), NoShrink: true, AlignSelf: AlignStart}})
	card("scrolling", "Independent scroll area")
	add(&Widget{ID: "scroll-description", Parent: "scrolling", Kind: CustomKind, Flex: &FlexStyle{Height: Px(40), NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		for i, line := range r.WrapText("Scroll with a wheel or trackpad. Pull past the top and release.", b.W, 14, 400) {
			r.Text(Rect{b.X, b.Y + float64(i)*20, b.W, 20}, line, 14, 400, r.Theme.MutedForeground, false)
		}
	}})
	add(&Widget{ID: "list", Parent: "scrolling", Kind: ScrollAreaKind, Variant: Outline, Bounds: Rect{0, 0, 200, 100}, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(100)}})
	add(&Widget{ID: "list-content", Parent: "list", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Percent(100), Padding: AllEdges(12), Gap: 8}})
	for i := 0; i < 12; i++ {
		add(&Widget{ID: fmt.Sprintf("action-%d", i+1), Parent: "list-content", Kind: ButtonKind, Text: fmt.Sprintf("Action %02d", i+1), Variant: Outline, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	}
	updateRefresh := addGalleryScrollRefresh(app)
	card("table-card", "Scrollable table")
	add(&Widget{ID: "table-scroll", Parent: "table-card", Kind: ScrollAreaKind, Variant: Outline, Bounds: Rect{0, 0, 200, 100}, ContentWidth: 640, ContentHeight: 410, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(100)}})
	columns := []TableColumn{{"Component", 200, false}, {"Status", 160, false}, {"Theme", 180, false}, {"Count", 100, true}}
	rows := make([][]string, 10)
	for i, name := range []string{"Button", "Input", "Switch", "Slider", "Scroll area", "Flexbox", "Table", "Popover", "Dialog", "Pagination"} {
		rows[i] = []string{name, "Available", "Light + dark", fmt.Sprint(i + 1)}
	}
	add(&Widget{ID: "table", Parent: "table-scroll", Kind: CustomKind, Bounds: Rect{0, 0, 640, 410}, Paint: func(r *Renderer, b Rect) { r.Table(b, columns, rows) }})
	card("content", "Empty states and items")
	add(&Widget{ID: "empty-content", Parent: "content", Kind: EmptyKind, Text: "No items yet", Content: "Start by adding your first item.", Icons: IconSlots{Leading: lucide.FolderOpen}, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(120)}})
	add(&Widget{ID: "ready-item", Parent: "content", Kind: ItemKind, Text: "Workspace ready", Content: "Your settings are saved.", Icons: IconSlots{Leading: lucide.CircleCheck}, Variant: Outline, Flex: &FlexStyle{Height: Px(80), NoShrink: true}})
	card("media", "Images and carousel")
	add(&Widget{ID: "gallery-carousel", Parent: "media", Kind: CarouselKind, Carousel: &CarouselOptions{Loop: true}, Flex: &FlexStyle{AspectRatio: 16. / 9, Margin: Edges{Left: 48, Right: 48}, NoShrink: true}})
	for i, bitmap := range galleryImages()[:3] {
		add(&Widget{ID: fmt.Sprintf("gallery-slide-%d", i), Parent: "gallery-carousel", Kind: ImageKind, Image: bitmap, ImageFit: ImageCover, ImageRadius: 6})
	}
	add(&Widget{ID: "avatar-row", Parent: "media", Kind: FlexKind, Flex: &FlexStyle{Gap: 8, Height: Px(32), NoShrink: true, AlignItems: AlignCenter}})
	for i, bitmap := range galleryImages()[:3] {
		add(&Widget{ID: fmt.Sprintf("gallery-avatar-%d", i), Parent: "avatar-row", Kind: AvatarKind, Image: bitmap, ImageFit: ImageCover, Text: "GO", Flex: &FlexStyle{Width: Px(32), Height: Px(32), NoShrink: true}})
	}
	add(&Widget{ID: "media-hint", Parent: "media", Kind: TextKind, Text: "Swipe an image or use the arrows.", Size: 12, Flex: &FlexStyle{Height: Px(20), NoShrink: true}})
	card("dates", "Calendars and date picker")
	byID(app, "dates").Flex.Height = Px(492)
	date := time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)
	add(&Widget{ID: "calendar", Parent: "dates", Kind: CalendarKind, Calendar: &CalendarOptions{Month: date, Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC), Selected: []time.Time{date}, FixedWeeks: true}, Flex: &FlexStyle{Width: Px(248), Height: Px(331.1875), NoShrink: true, AlignSelf: AlignCenter}})
	add(&Widget{ID: "date-picker", Parent: "dates", Kind: DatePickerKind, DatePicker: &DatePickerOptions{Calendar: CalendarOptions{Month: date, Selected: []time.Time{date}}}, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	add(&Widget{ID: "date-hint", Parent: "dates", Kind: TextKind, Text: "Arrow keys move between dates.", Size: 12, Flex: &FlexStyle{Height: Px(20), NoShrink: true}})
	addAdvancedGalleryCards(app, card)
	addCompositionGalleryCard(app, card)
	addChoiceGalleryCard(app, card)
	add(&Widget{ID: "footer", Parent: "root", Kind: FlexKind, Variant: Outline, Flex: &FlexStyle{Direction: Column, Padding: AllEdges(16), Gap: 4, Height: Px(88), NoShrink: true}})
	add(&Widget{ID: "events-label", Parent: "footer", Kind: LabelKind, Text: "Go events", Flex: &FlexStyle{Height: Px(22), NoShrink: true}})
	status := "Resize, drag card titles, or drop a file."
	add(&Widget{ID: "events", Parent: "footer", Kind: CustomKind, Flex: &FlexStyle{Height: Px(30), NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		r.Clip(b, 0, func() {
			for i, line := range r.WrapText(status, b.W, 12, 400) {
				r.Text(Rect{b.X, b.Y + float64(i)*15, b.W, 15}, line, 12, 400, r.Theme.MutedForeground, false)
			}
		})
	}})
	currentTheme := theme
	app.OnEvent = func(e Event) {
		if e.Type == DragStart {
			status = "Dragging card. Drop on another card, or press Escape to cancel."
			return
		}
		if e.Type == DragEnd {
			drag := e.Value.(DragEvent)
			if drag.Cancelled {
				status = "Drag cancelled."
			} else if !drag.Dropped {
				status = "No card moved."
			}
			return
		}
		if e.Type == Drop {
			drag := e.Value.(DragEvent)
			if drag.DataType == cardDragType {
				moveGalleryCard(app, drag.Data.(string), e.ID)
				status = "Cards reordered."
			} else if drag.DataType == FilesDropType {
				entries, err := fs.ReadDir(drag.Files, ".")
				if err != nil {
					status = "Could not list dropped files."
				} else {
					status = fmt.Sprintf("Received %d dropped file(s).", len(entries))
				}
			}
			return
		}
		if e.ID == "theme" && e.Type == Change {
			if e.Value.(bool) {
				currentTheme = NeutralDark()
			} else {
				currentTheme = NeutralLight()
			}
		}
		if e.ID == "volume" && e.Type == Change {
			progress.Value = volume.Value / 100
		}
		if e.ID == "notes" && e.Type == Resize {
			byID(app, "notes").Flex.Height = Px(byID(app, "notes").Bounds.H)
		}
		if e.Type == Click || e.Type == Change || e.Type == Commit || e.Type == Scroll || e.Type == Resize {
			status = eventText(e)
		}
	}
	addEffectsGallery(app)
	byID(app, "list").ScrollArea.FadeWidth = 16
	return app, func(r *Renderer) {
		updateRefresh()
		byID(app, "effects-reduce").Checked = app.ReducedMotion
		if r.Theme != currentTheme {
			r.Theme = currentTheme
			r.Clear()
		}
	}
}

func moveGalleryCard(app *UI, source, target string) {
	if source == target {
		return
	}
	ordered := paintChildren(app, "cards")
	var moved *Widget
	var remaining []*Widget
	for _, card := range ordered {
		if card.ID == source {
			moved = card
		} else {
			remaining = append(remaining, card)
		}
	}
	if moved == nil {
		return
	}
	var reordered []*Widget
	for _, card := range remaining {
		if card.ID == target {
			reordered = append(reordered, moved)
		}
		reordered = append(reordered, card)
	}
	for i, card := range reordered {
		card.Flex.Order = i
	}
}
