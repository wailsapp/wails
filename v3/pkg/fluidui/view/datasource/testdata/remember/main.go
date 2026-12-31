// Remember is an application whose setting outlasts it: a slider with remember set,
// bound both ways to the application's volume, starts where it was left at the last
// launch, and a note shows while it is loud. Its Go imports only public packages, and
// wails3 edit sync writes the rest.
//
// REMEMBER_TURN_TO turns the volume to a number once the window shows, as a person
// would, and the application prints the volume each time it changes.
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"

	"remember/views"
)

func main() {
	bindings := view.NewBindings()
	volume := fluidui.NewProperty(50.0)
	view.Bind(bindings, "settings.volume", volume)
	volume.Watch(func(to float64) { fmt.Printf("volume %v\n", to) })
	views.Register(bindings)
	page, err := view.LoadView(views.Files, "remember.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}
	if text := os.Getenv("REMEMBER_TURN_TO"); text != "" {
		to, err := strconv.ParseFloat(text, 64)
		if err != nil {
			log.Fatal(err)
		}
		go func() {
			for !page.Post(func() { volume.Set(to) }) {
				time.Sleep(time.Millisecond)
			}
		}()
	}

	app := application.New(application.Options{
		Name: "Remember",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Content: view.Content(page, view.OnError(func(err error) { log.Print(err) })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
