// Restock is the stock app with a schedule: each day at 08:00 it reorders each
// product that has run out, by adding a product for the order. Its schedules run on
// a clock fixed at 09:00 on Monday 16 March 2026, so that the test that builds and
// runs it knows what the first check, as the view loads, creates.
package main

import (
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view/datasource"

	"restock/views"
)

func main() {
	bindings := view.NewBindings()
	views.Register(bindings, datasource.ScheduleClock{Now: func() time.Time {
		return time.Date(2026, time.March, 16, 9, 0, 0, 0, time.Local)
	}})
	page, err := view.LoadView(views.Files, "stock.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name: "Restock",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Content: view.Content(page, view.OnError(func(err error) { log.Print(err) })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
