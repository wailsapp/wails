package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func ExampleDirection_calendar() {
	app := fluidui.NewUI()
	root := &fluidui.Widget{ID: "settings", Kind: fluidui.ScrollAreaKind,
		Bounds: fluidui.Rect{W: 400, H: 400}, Direction: fluidui.RightToLeft}
	calendar := &fluidui.Widget{ID: "date", Parent: root.ID, Kind: fluidui.CalendarKind,
		Bounds: fluidui.Rect{X: 20, Y: 20, W: 248, H: 332},
		Calendar: &fluidui.CalendarOptions{
			Today: time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC),
		}}
	for _, widget := range []*fluidui.Widget{root, calendar} {
		if err := app.Add(widget); err != nil {
			panic(err)
		}
	}
	if err := app.Layout(root.Bounds); err != nil {
		panic(err)
	}
	app.FocusWidget(calendar.ID)
	app.KeyDown(fluidui.KeyLeft, false) // RTL: the later date is on the left.
	app.KeyDown(fluidui.KeyEnter, false)
	selection, _ := app.CalendarSelection(calendar.ID)
	fmt.Println("inherited RTL:", selection.Dates[0].Format("2006-01-02"))

	// An explicit value overrides the ancestor. Update retained widgets on the
	// UI update goroutine and lay out again before painting or pointer input.
	calendar.Direction = fluidui.LeftToRight
	if err := app.Layout(root.Bounds); err != nil {
		panic(err)
	}
	app.KeyDown(fluidui.KeyLeft, false)
	app.KeyDown(fluidui.KeyEnter, false)
	selection, _ = app.CalendarSelection(calendar.ID)
	fmt.Println("explicit LTR:", selection.Dates[0].Format("2006-01-02"))
	// Output:
	// inherited RTL: 2024-03-01
	// explicit LTR: 2024-02-29
}
