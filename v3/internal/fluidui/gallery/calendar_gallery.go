package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

// CalendarGallery compares single and range selections against the browser.
func CalendarGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	day := func(n int) time.Time { return time.Date(2026, 10, n, 0, 0, 0, 0, time.UTC) }
	galleryAdd(app, &Widget{ID: "calendar-single", Kind: CalendarKind, Bounds: Rect{32, 92, 248, 331.1875}, Calendar: &CalendarOptions{Month: day(1), Today: day(4), Selected: []time.Time{day(15)}}})
	galleryAdd(app, &Widget{ID: "calendar-range", Kind: CalendarKind, Bounds: Rect{300, 92, 248, 331.1875}, Calendar: &CalendarOptions{Month: day(1), Today: day(4), Mode: CalendarRange, Selected: []time.Time{day(12), day(18)}}})
	galleryAdd(app, &Widget{ID: "date-picker", Kind: DatePickerKind, Bounds: Rect{568, 100, 172, 36}, DatePicker: &DatePickerOptions{Calendar: CalendarOptions{Month: day(1), Today: day(4)}}})
	status := "Choose a day or range. Arrow keys and Page Up/Down navigate."
	app.OnEvent = func(e Event) {
		if e.Type == Change {
			status = eventText(e)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Calendars and date pickers", 22, 600, r.Theme.Foreground, false)
		r.Label(Rect{32, 62, 320, 22}, "Single date")
		r.Label(Rect{300, 62, 248, 22}, "Date range")
		r.Label(Rect{568, 62, 172, 22}, "Date picker")
		galleryFooter(r, status)
	}
}
