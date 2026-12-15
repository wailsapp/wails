package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func ExampleUI_FocusWidget_calendarNavigation() {
	app := fluidui.NewUI()
	selected := time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC)
	calendar := &fluidui.Widget{ID: "calendar", Kind: fluidui.CalendarKind,
		Bounds:    fluidui.Rect{X: 20, Y: 20, W: 248, H: 332},
		Direction: fluidui.RightToLeft,
		Calendar:  &fluidui.CalendarOptions{Today: selected, Selected: []time.Time{selected}}}
	if err := app.Add(calendar); err != nil {
		panic(err)
	}
	if err := app.Layout(fluidui.Rect{W: 400, H: 400}); err != nil {
		panic(err)
	}

	// Generated control IDs describe chronological navigation, including RTL.
	fmt.Println("focus next:", app.FocusWidget("calendar::next"))
	app.KeyDown(fluidui.KeyEnter, false)
	fmt.Println("month:", calendar.Calendar.Month.Format("2006-01"))
	selection, _ := app.CalendarSelection(calendar.ID)
	fmt.Println("selection:", selection.Dates[0].Format("2006-01-02"))

	// Tab continues from Next to the grid; Shift+Tab goes back to Next.
	app.KeyDown(fluidui.KeyTab, false)
	for _, widget := range app.Inspect() {
		if widget.Focused {
			fmt.Println("Tab focuses:", widget.ID)
		}
	}
	// Output:
	// focus next: true
	// month: 2026-11
	// selection: 2026-10-15
	// Tab focuses: calendar
}
