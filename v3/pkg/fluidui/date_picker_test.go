package fluidui

import (
	"math"
	"testing"
	"time"
)

func datePickerFixture(t *testing.T, options *DatePickerOptions) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{0, 0, 772, 636}
	if options == nil {
		options = &DatePickerOptions{}
	}
	if options.Calendar.Today.IsZero() {
		options.Calendar.Today = testDate(2026, time.October, 15)
	}
	w := &Widget{ID: "date", Kind: DatePickerKind, Bounds: Rect{32, 70, 172, 36}, DatePicker: options}
	addWidget(t, ui, w)
	return ui, w
}

func TestDatePickerMouseSelectionAndFocusLifecycle(t *testing.T) {
	selected := testDate(2026, time.October, 15)
	ui, picker := datePickerFixture(t, &DatePickerOptions{Calendar: CalendarOptions{Selected: []time.Time{selected}}})
	if label := datePickerLabel(picker); label != "October 15, 2026" {
		t.Fatalf("initial date label = %q", label)
	}
	var changes []CalendarSelection
	picker.OnEvent = func(e Event) {
		if e.Type == Change {
			if picker.Open || ui.focused != picker.ID {
				t.Fatal("selection callback observed an open single picker or stale focus")
			}
			changes = append(changes, e.Value.(CalendarSelection))
		}
	}
	ui.PointerDown(40, 80)
	ui.PointerUp(40, 80)
	calendar := ui.byID[picker.ID+"::calendar"]
	if !picker.Open || ui.focused != calendar.ID {
		t.Fatalf("click did not open/focus the calendar: open=%v focus=%s", picker.Open, ui.focused)
	}
	clickCalendarDate(t, ui, calendar, selected.AddDate(0, 0, 1))
	if picker.Open || ui.byID[picker.ID+"::popover"].Open || len(ui.overlays) != 0 || len(changes) != 1 {
		t.Fatalf("selection did not close and release popup: open=%v overlays=%v changes=%v", picker.Open, ui.overlays, changes)
	}
	changes[0].Dates[0] = testDate(2000, time.January, 1)
	value, err := ui.DatePickerSelection(picker.ID)
	if err != nil || !value.Dates[0].Equal(selected.AddDate(0, 0, 1)) {
		t.Fatalf("event mutation reached selected value: %v %v", value, err)
	}
}

func TestDatePickerKeyboardEscapeAndOutsideClick(t *testing.T) {
	ui, picker := datePickerFixture(t, nil)
	other := &Widget{ID: "other", Kind: ButtonKind, Bounds: Rect{500, 20, 150, 36}}
	addWidget(t, ui, other)
	clicks := 0
	other.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyEnter, false)
	if !picker.Open || ui.focused != picker.ID+"::calendar" {
		t.Fatal("Enter did not open the date picker")
	}
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyEnter, false)
	value, _ := ui.DatePickerSelection(picker.ID)
	if len(value.Dates) != 1 || !value.Dates[0].Equal(testDate(2026, time.October, 16)) || picker.Open {
		t.Fatalf("keyboard selection failed: %+v open=%v", value, picker.Open)
	}
	ui.KeyDown(KeySpace, false)
	ui.KeyDown(KeyEscape, false)
	if picker.Open || ui.focused != picker.ID {
		t.Fatal("Escape did not restore trigger focus")
	}
	if err := ui.OpenDatePicker(picker.ID); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(510, 30)
	ui.PointerUp(510, 30)
	if picker.Open || clicks != 0 || ui.focused != picker.ID {
		t.Fatalf("outside click leaked through: open=%v clicks=%d focus=%s", picker.Open, clicks, ui.focused)
	}
}

func TestDatePickerRangeMultipleAndKeepOpen(t *testing.T) {
	for _, mode := range []CalendarSelectionMode{CalendarRange, CalendarMultiple, CalendarSingle} {
		t.Run(string(mode), func(t *testing.T) {
			ui, picker := datePickerFixture(t, &DatePickerOptions{KeepOpen: mode == CalendarSingle, Calendar: CalendarOptions{Mode: mode}})
			if err := ui.OpenDatePicker(picker.ID); err != nil {
				t.Fatal(err)
			}
			calendar := ui.byID[picker.ID+"::calendar"]
			clickCalendarDate(t, ui, calendar, testDate(2026, time.October, 12))
			if !picker.Open {
				t.Fatal("picker closed before the user could finish editing")
			}
			clickCalendarDate(t, ui, calendar, testDate(2026, time.October, 16))
			value, _ := ui.DatePickerSelection(picker.ID)
			if !picker.Open || len(value.Dates) == 0 || mode != CalendarSingle && len(value.Dates) != 2 {
				t.Fatalf("multi-step selection failed: %+v open=%v", value, picker.Open)
			}
			ui.KeyDown(KeyEscape, false)
			if picker.Open {
				t.Fatal("Escape did not dismiss the picker")
			}
		})
	}
}

func TestDatePickerDisabledValidationAndProgrammaticSelection(t *testing.T) {
	ui, picker := datePickerFixture(t, &DatePickerOptions{Calendar: CalendarOptions{MinDate: testDate(2026, time.October, 10)}})
	picker.Disabled = true
	if err := ui.OpenDatePicker(picker.ID); err == nil {
		t.Fatal("disabled picker opened")
	}
	ui.PointerDown(40, 80)
	ui.PointerUp(40, 80)
	if picker.Open {
		t.Fatal("disabled trigger reacted to pointer")
	}
	picker.Disabled = false
	_ = ui.OpenDatePicker(picker.ID)
	if err := ui.SetDatePickerSelection(picker.ID, testDate(2026, time.October, 9)); err == nil {
		t.Fatal("disabled date selected programmatically")
	}
	if err := ui.SetDatePickerSelection(picker.ID, testDate(2026, time.October, 20)); err != nil {
		t.Fatal(err)
	}
	if !picker.Open {
		t.Fatal("programmatic value change unexpectedly closed popup")
	}
	picker.Disabled = true
	ui.layoutDatePickers()
	if picker.Open || len(ui.overlays) != 0 || ui.focused != "" {
		t.Fatal("disabling trigger retained popup or inaccessible focus")
	}
	if err := ui.OpenDatePicker("missing"); err == nil {
		t.Fatal("missing picker opened")
	}
	if label := datePickerLabel(&Widget{Placeholder: "Choose a date"}); label != "Choose a date" {
		t.Fatalf("unadded widget label %q", label)
	}
	before := len(ui.widgets)
	if err := ui.Add(&Widget{ID: "invalid", Kind: DatePickerKind, DatePicker: &DatePickerOptions{Calendar: CalendarOptions{Mode: "unsupported"}}}); err == nil || len(ui.widgets) != before {
		t.Fatal("invalid options partially registered a date picker")
	}
	addWidget(t, ui, &Widget{ID: "collision::calendar", Kind: LabelKind})
	before = len(ui.widgets)
	if err := ui.Add(&Widget{ID: "collision", Kind: DatePickerKind}); err == nil || len(ui.widgets) != before {
		t.Fatal("child ID collision partially registered a date picker")
	}
}

func TestDatePickerPopupFollowsScrollAndEscapesAncestorClip(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{0, 0, 700, 700}
	area := &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{20, 40, 300, 200}, ContentHeight: 500}
	addWidget(t, ui, area)
	picker := &Widget{ID: "date", Kind: DatePickerKind, Parent: area.ID, Bounds: Rect{20, 150, 172, 36},
		DatePicker: &DatePickerOptions{Calendar: CalendarOptions{Today: testDate(2024, time.February, 29)}}}
	addWidget(t, ui, picker)
	if err := ui.OpenDatePicker(picker.ID); err != nil {
		t.Fatal(err)
	}
	if area.ScrollY != 0 {
		t.Fatalf("focusing calendar scrolled trigger ancestor by %f", area.ScrollY)
	}
	popup := ui.byID[picker.ID+"::popover"]
	before := ui.worldBounds(popup)
	if err := ui.ScrollTo(area.ID, 0, 70); err != nil {
		t.Fatal(err)
	}
	after := ui.worldBounds(popup)
	if before.Y-after.Y != 70 || after.X != before.X {
		t.Fatalf("popup did not follow trigger scrolling: before=%+v after=%+v", before, after)
	}
	calendar := ui.byID[picker.ID+"::calendar"]
	day := testDate(2024, time.February, 29)
	start, _ := calendar.Calendar.grid()
	index := int(day.Sub(start).Hours() / 24)
	cell := calendarCellBounds(ui.worldBounds(calendar), index, widgetDirection(calendar))
	if ui.scrollViewport(area).Contains(cell.X+16, cell.Y+16) {
		t.Fatal("test day is not outside ancestor scroll clip")
	}
	clickCalendarDate(t, ui, calendar, day)
	selection, _ := ui.DatePickerSelection(picker.ID)
	if len(selection.Dates) != 1 || !selection.Dates[0].Equal(day) {
		t.Fatal("portal day outside ancestor clip was not clickable")
	}
}

func TestDatePickerSmallViewportClampingAndFocusedDayReveal(t *testing.T) {
	ui, picker := datePickerFixture(t, nil)
	picker.Bounds = Rect{340, 180, 172, 36}
	ui.Viewport = Rect{10, 20, 380, 210}
	if err := ui.OpenDatePicker(picker.ID); err != nil {
		t.Fatal(err)
	}
	assertPopupInside := func() {
		t.Helper()
		b := ui.worldBounds(ui.byID[picker.ID+"::popover"])
		v := ui.Viewport
		if b.X < v.X+8 || b.Y < v.Y+8 || b.X+b.W > v.X+v.W-8 || b.Y+b.H > v.Y+v.H-8 {
			t.Fatalf("popup exceeds viewport: popup=%+v view=%+v", b, v)
		}
	}
	assertPopupInside()
	calendar := ui.byID[picker.ID+"::calendar"]
	viewport := ui.byID[picker.ID+"::viewport"]
	for i := 0; i < 2; i++ {
		ui.KeyDown(KeyDown, false)
		ui.layoutDatePickers()
	}
	if viewport.ScrollY == 0 {
		t.Fatal("keyboard focus did not scroll to lower month rows")
	}
	assertFocusedDateVisible := func() {
		t.Helper()
		start, _ := calendar.Calendar.grid()
		index := int(calendar.Calendar.focusedDate.Sub(start).Hours() / 24)
		cell := calendarCellBounds(ui.worldBounds(calendar), index, widgetDirection(calendar))
		view := ui.scrollViewport(viewport)
		if cell.X < view.X-.01 || cell.Y < view.Y-.01 || cell.X+cell.W > view.X+view.W+.01 || cell.Y+cell.H > view.Y+view.H+.01 {
			t.Fatalf("focused date clipped: cell=%+v view=%+v", cell, view)
		}
	}
	assertFocusedDateVisible()
	// A same-height width reduction must also reveal the selected weekday.
	if err := ui.Layout(Rect{10, 20, 165, 210}); err != nil {
		t.Fatal(err)
	}
	assertPopupInside()
	assertFocusedDateVisible()
	_ = ui.ScrollTo(viewport.ID, viewport.ScrollX, 0)
	ui.layoutDatePickers()
	if math.Abs(viewport.ScrollY) > .01 {
		t.Fatal("ordinary reanchoring undid manual calendar scrolling")
	}
}

func TestDatePickerInDialogRestoresNestedFocus(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{0, 0, 772, 636}
	dialog := &Widget{ID: "dialog", Kind: DialogKind, Open: true, HideClose: true, Bounds: Rect{60, 70, 500, 440}}
	addWidget(t, ui, dialog)
	picker := &Widget{ID: "date", Kind: DatePickerKind, Parent: dialog.ID, Bounds: Rect{20, 40, 172, 36},
		DatePicker: &DatePickerOptions{Calendar: CalendarOptions{Today: testDate(2026, time.October, 15)}}}
	addWidget(t, ui, picker)
	if err := ui.OpenDatePicker(picker.ID); err != nil {
		t.Fatal(err)
	}
	if ui.focused != picker.ID+"::calendar" || !ui.available(ui.byID[ui.focused]) {
		t.Fatal("modal ancestry excluded date picker popup")
	}
	ui.KeyDown(KeyEscape, false)
	if !dialog.Open || picker.Open || ui.focused != picker.ID {
		t.Fatal("Escape dismissed the modal instead of nested date popup")
	}
	_ = ui.OpenDatePicker(picker.ID)
	_ = ui.CloseOverlay(dialog.ID)
	if picker.Open || len(ui.overlays) != 0 {
		t.Fatal("closing parent modal retained date picker popup")
	}
}

func TestDatePickerInactiveCarouselClosesPortal(t *testing.T) {
	ui := carouselFixture(t, nil)
	picker := &Widget{ID: "date", Kind: DatePickerKind, Parent: "first", Bounds: Rect{W: 172, H: 36},
		DatePicker: &DatePickerOptions{Calendar: CalendarOptions{Today: testDate(2026, time.October, 15)}}}
	addWidget(t, ui, picker)
	if err := ui.Layout(Rect{W: 700, H: 700}); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenDatePicker(picker.ID); err != nil {
		t.Fatal(err)
	}
	calendar := ui.byID[picker.ID+"::calendar"]
	start, _ := calendar.Calendar.grid()
	index := int(testDate(2026, time.October, 29).Sub(start).Hours() / 24)
	cell := calendarCellBounds(ui.worldBounds(calendar), index, widgetDirection(calendar))
	if !ui.pointVisible(calendar, cell.X+16, cell.Y+16) {
		t.Fatal("calendar portal remained clipped to carousel")
	}
	if err := ui.SetCarouselIndex("carousel", 1); err != nil {
		t.Fatal(err)
	}
	if picker.Open || len(ui.overlays) != 0 || ui.focused != "carousel" {
		t.Fatalf("inactive slide retained popup/focus: open=%v focus=%q", picker.Open, ui.focused)
	}
	if err := ui.OpenDatePicker(picker.ID); err == nil {
		t.Fatal("date picker on inactive slide opened")
	}
}

func TestDatePickerOverlayCallbacksMayCloseReopenOrOpenAnother(t *testing.T) {
	t.Run("close during open", func(t *testing.T) {
		ui, picker := datePickerFixture(t, nil)
		picker.OnEvent = func(e Event) {
			if e.Type == OpenChange && e.Value == true {
				_ = ui.CloseDatePicker(picker.ID)
			}
		}
		if err := ui.OpenDatePicker(picker.ID); err != nil {
			t.Fatal(err)
		}
		if picker.Open || len(ui.overlays) != 0 || ui.focused != picker.ID {
			t.Fatalf("close-on-open left inaccessible focus: open=%v focus=%q", picker.Open, ui.focused)
		}
	})
	t.Run("reopen during close", func(t *testing.T) {
		ui, picker := datePickerFixture(t, nil)
		_ = ui.OpenDatePicker(picker.ID)
		picker.OnEvent = func(e Event) {
			if e.Type == OpenChange && e.Value == false {
				_ = ui.OpenDatePicker(picker.ID)
			}
		}
		if err := ui.CloseDatePicker(picker.ID); err != nil {
			t.Fatal(err)
		}
		if !picker.Open || len(ui.overlays) != 1 || ui.focused != picker.ID+"::calendar" {
			t.Fatalf("reopen-on-close lost popup or focus: open=%v overlays=%v focus=%q", picker.Open, ui.overlays, ui.focused)
		}
	})
	t.Run("open another", func(t *testing.T) {
		ui, picker := datePickerFixture(t, nil)
		other := &Widget{ID: "other-date", Kind: DatePickerKind, Bounds: Rect{400, 70, 172, 36}}
		addWidget(t, ui, other)
		picker.OnEvent = func(e Event) {
			if e.Type == OpenChange && e.Value == true {
				_ = ui.OpenDatePicker(other.ID)
			}
		}
		_ = ui.OpenDatePicker(picker.ID)
		if !other.Open || ui.topOverlay().ID != other.ID+"::popover" || ui.focused != other.ID+"::calendar" {
			t.Fatalf("first popup stole callback-opened popup focus: focus=%q", ui.focused)
		}
	})
}
