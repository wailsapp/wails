// Orders is a Constructor database app whose objects refer to each other: an order
// belongs to a customer, and a line to an order. Its Table shows each order's
// customer by name and the total of its lines, and a form adds a line to an order
// chosen by its number, which changes that order's total as it is saved. Its Go
// imports only public packages, and wails3 edit sync writes the rest.
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"

	"orders/views"
)

func main() {
	bindings := view.NewBindings()
	views.Register(bindings)
	page, err := view.LoadView(views.Files, "orders.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name: "Orders",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Content: view.Content(page, view.OnError(func(err error) { log.Print(err) })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
