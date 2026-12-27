// Tasks is a Constructor database app on wails' data model whose rules do the
// work: a new task starts To do, finishing one sets its stage and date and writes a
// history record, and a finished task stays finished. Its Go imports only public
// packages, and wails3 edit sync writes the rest.
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"

	"tasks/views"
)

func main() {
	bindings := view.NewBindings()
	views.Register(bindings)
	page, err := view.LoadView(views.Files, "tasks.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name: "Tasks",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Content: view.Content(page, view.OnError(func(err error) { log.Print(err) })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
