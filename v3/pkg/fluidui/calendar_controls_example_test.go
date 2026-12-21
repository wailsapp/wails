package fluidui_test

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"time"
)

func ExampleNewCalendarControls() {
	app := fluidui.NewUI()
	calendar := fluidui.NewCalendarControls(fluidui.CalendarControlsProps{
		StartYear: 2025, EndYear: 2027,
		CalendarProps: fluidui.CalendarProps{
			Options: fluidui.CalendarOptions{
				Today:    time.Date(2026, time.October, 15, 0, 0, 0, 0, time.UTC),
				CellSize: 40, ShowWeekNumbers: true, ISOWeek: true,
			},
			OnMonthChange: func(month time.Time) { fmt.Println(month.Format("2006-01")) },
		},
	}).ID("booking")
	if err := app.AddTree(calendar); err != nil {
		panic(err)
	}
	if err := app.SetCalendarMonth("booking::calendar", time.Date(2027, time.December, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		panic(err)
	}
	month, _ := app.SelectValue("booking::month")
	year, _ := app.SelectValue("booking::year")
	fmt.Println(month, year)
	// Output:
	// 2027-12
	// 12 2027
}
