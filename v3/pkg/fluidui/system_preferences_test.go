package fluidui

import (
	"image/color"
	"math"
	"testing"
	"time"
)

func TestPreferencePaletteKeepsFamilyAndContrast(t *testing.T) {
	light, dark := NeutralLight(), NeutralDark()
	light.Radius, dark.Radius = 7, 7
	p := SystemPreferences{Known: PreferenceAll, Dark: true, Accent: RGB(0xffff00), TextScale: 1.5}
	got := PreferenceTheme(light, dark, p, PreferenceAll)
	if !got.Dark || got.Radius != 7 || got.Primary != p.Accent || got.PrimaryForeground != RGB(0) {
		t.Fatalf("accent palette: %+v", got)
	}
	p.HighContrast = true
	got = PreferenceTheme(light, dark, p, PreferenceAll)
	if got.Background != RGB(0) || got.Foreground != RGB(0xffffff) || got.MutedForeground != got.Foreground || got.Border != got.Foreground || got.PrimaryForeground != got.Background {
		t.Fatal("high contrast has dim text or invisible borders")
	}
	if PreferenceTheme(light, dark, SystemPreferences{}, PreferenceAll) != light {
		t.Fatal("unknown preference changed theme")
	}
	for _, scale := range []float64{0, .4, 4.1, math.NaN(), math.Inf(1)} {
		if (SystemPreferences{Known: PreferenceTextScale, TextScale: scale}).Validate() == nil {
			t.Fatal("invalid scale accepted", scale)
		}
	}
}

type scaledTextGPU struct {
	recordingGPU
	sizes []float64
}

func (g *scaledTextGPU) Text(_ Rect, _ string, size float64, _ int, _ color.Color, _ bool, _ float64) {
	g.sizes = append(g.sizes, size)
}
func TestSystemTextScaleKeepsPaintLayoutCaretAndMenuAligned(t *testing.T) {
	gpu := &scaledTextGPU{}
	r, err := newGPURenderer(800, 600, 1, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui := NewUI()
	ui.MeasureWidget = r.MeasureWidget
	input := &Widget{ID: "input", Kind: TextareaKind, Text: "abc def ghi", Bounds: Rect{W: 150, H: 120}}
	addWidget(t, ui, input)
	_ = r.SetTextScale(2)
	_ = ui.SetTextScale(2)
	ui.prepareTextPresentation(r, 800)
	p := input.textPresentation
	if p.lineHeight != 40 || p.effectiveFontSize() != 28 {
		t.Fatalf("editor metrics %g/%g", p.lineHeight, p.effectiveFontSize())
	}
	width, _ := r.Measure("abc", 14, 400)
	if width != 42 {
		t.Fatal("measurement failed to scale", width)
	}
	r.Text(Rect{W: 100, H: 40}, "abc", 14, 400, RGB(0), false)
	if gpu.sizes[0] != 28 {
		t.Fatal("paint does not use measured size", gpu.sizes)
	}
	row := ui.menuOptionRow(Rect{W: 200, H: 200}, []SelectOption{{Label: "a"}, {Kind: MenuSeparator}, {Label: "b"}}, 2, 0)
	if row.Y != 78 || row.H != 64 {
		t.Fatal("menu hit targets differ from scaled paint", row)
	}
	_, height := ui.skinMeasure(&Widget{Kind: InputKind}, 240, 36)
	if height != 72 {
		t.Fatal("natural control height", height)
	}
	if err := ui.SetTextScale(math.NaN()); err == nil || ui.TextScale() != 2 {
		t.Fatal("invalid scale mutated UI")
	}
}

func TestLocaleUpdatesMountedControlsAndHonorsOverrides(t *testing.T) {
	ui := NewUI()
	picker := &Widget{ID: "date", Kind: DatePickerKind, DatePicker: &DatePickerOptions{Calendar: CalendarOptions{Month: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)}}}
	addWidget(t, ui, picker)
	clock := &Widget{ID: "time", Kind: TimePickerKind, TimePicker: &TimePickerOptions{Value: TimeOfDay{Hour: 15, Minute: 4}}}
	addWidget(t, ui, clock)
	fr, err := NewLocale("fr-FR")
	if err != nil {
		t.Fatal(err)
	}
	ui.SetLocale(fr)
	c := &picker.DatePicker.Calendar
	if c.monthLabel(c.Month) != "novembre 2026" || c.weekdayLabel(time.Monday) != "lu" || c.weekStartsOn() != time.Monday {
		t.Fatal("calendar did not inherit locale")
	}
	if ui.byID["date::calendar::next"].Text != "Mois suivant" || datePickerLabel(picker) != "Choisir une date" {
		t.Fatal("mounted labels stayed English")
	}
	c.WeekStartsOnExplicit = true
	if c.weekStartsOn() != time.Sunday {
		t.Fatal("explicit Sunday overwritten")
	}
	c.Formatters.Caption = func(time.Time) string { return "Custom" }
	if c.monthLabel(c.Month) != "Custom" {
		t.Fatal("custom formatter lost")
	}
	us, _ := NewLocale("en-US")
	ui.SetLocale(us)
	if clock.Text != "3:04 PM" {
		t.Fatal("regional clock not updated", clock.Text)
	}
	if fr.Date(time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)) != "02/11/2026" || us.Date(time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)) != "11/02/2026" {
		t.Fatal("date region ignored")
	}
	custom := fr.WithTranslations(map[string]string{"pick-date": "Sélectionner"})
	if fr.Text("pick-date") == custom.Text("pick-date") {
		t.Fatal("translation override mutated original")
	}
}

func TestLocaleICURegionOverrideAndLateScaledCalendar(t *testing.T) {
	locale, err := NewLocale("en_US@rg=gbzzzz;calendar=gregorian")
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	if locale.FirstWeekday != time.Monday || locale.Date(date) != "02/11/2026" {
		t.Fatal("ICU regional override ignored", locale)
	}
	ui := NewUI()
	_ = ui.SetTextScale(2)
	w := &Widget{ID: "late", Kind: DatePickerKind}
	addWidget(t, ui, w)
	if w.DatePicker.Calendar.cellSize() != 64 || ui.byID["late::calendar"].Calendar != &w.DatePicker.Calendar {
		t.Fatal("late picker failed to inherit shared calendar scale")
	}
}

func TestTextRelativeDimensionsPreserveExplicitPixels(t *testing.T) {
	ui := NewUI()
	_ = ui.SetTextScale(1.5)
	scaled := &Widget{ID: "scaled", Kind: InputKind, Flex: &FlexStyle{Height: TextPx(32), Width: Px(200)}}
	addWidget(t, ui, scaled)
	style := flexStyle(scaled)
	if style.Height != Px(48) || style.Width != Px(200) || scaled.Flex.Height != TextPx(32) {
		t.Fatal("text-relative dimensions not resolved without mutating styles", style)
	}
	_ = ui.SetTextScale(2)
	if flexStyle(scaled).Height != Px(64) {
		t.Fatal("live text scale did not update dimensions")
	}
	measure := componentTextMeasurer(ui, scaled, 14, 400)
	if measure("abc") != 3*14*2*.52 {
		t.Fatal("headless typography fallback ignored scale")
	}
}

func TestTextScaleKeepsEditorScrollAndSelection(t *testing.T) {
	app := NewUI()
	field := &Widget{ID: "field", Kind: InputKind, Text: "abcdefghijklmnopqrstuvwxyz", Bounds: Rect{W: 100, H: 32}}
	addWidget(t, app, field)
	_ = app.Focus("field")
	_ = app.SetSelection("field", 20, 24)
	p := app.textPresentationFor(field)
	p.scrollX = 40
	p.measured = true
	_ = app.SetTextScale(2)
	if field.textPresentation != p || p.scrollX != 80 || !p.reveal || p.measured {
		t.Fatal("text scale discarded editing presentation")
	}
	if field.selectionAnchor != 20 || field.cursor != 24 {
		t.Fatal("selection changed")
	}
	next := app.textPresentationFor(field)
	if next.rows[0].x(2) != 28 {
		t.Fatal("prepaint input geometry still uses old font size", next.rows[0].x(2))
	}
}
