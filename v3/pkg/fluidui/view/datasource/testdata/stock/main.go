// Stock is a Constructor database app on wails' data model: a product object in
// views/data, a Table showing it with a computed value, a form that adds to it, and a
// rule that says so. Its Go imports only public packages, and wails3 edit sync writes
// the rest.
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"

	"stock/views"
)

func main() {
	bindings := view.NewBindings()
	views.Register(bindings)
	page, err := view.LoadView(views.Files, "stock.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name: "Stock",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Content: view.Content(page, view.OnError(func(err error) { log.Print(err) })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
