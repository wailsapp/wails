// Members is a Constructor database app on wails' data model whose fields say what
// their values may be: a member's level is one of three choices, a new member starts
// as an adult who joined today with no visits, no two members share an email, and
// visits are never below 0. A form adding a member shows what Save refuses by the
// field it is about. Its Go imports only public packages, and wails3 edit sync
// writes the rest.
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"

	"members/views"
)

func main() {
	bindings := view.NewBindings()
	views.Register(bindings)
	page, err := view.LoadView(views.Files, "members.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name: "Members",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Content: view.Content(page, view.OnError(func(err error) { log.Print(err) })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
