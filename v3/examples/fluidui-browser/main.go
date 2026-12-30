package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// The same program is a desktop application and a page: nothing here knows which.
func main() {
	name, greeting, presses := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?"), 0
	var app *application.App
	content := func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.Text("").ID("greeting").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input().ID("name").Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.FlexRow(
				fluidui.Button("Greet").ID("greet").Do(func() error {
					presses++
					greeting.Set(fmt.Sprintf("Hello, %s (%d)", name.Get(), presses))
					return nil
				}),
				fluidui.Button("Quit").ID("quit").Do(func() error {
					go app.Quit() // which waits for actions such as this one
					return nil
				}),
			).ID("buttons").Gap(12),
		).ID("root").Padding(24).Gap(12)
	}

	app = application.New(application.Options{
		Name: "fluidui-browser",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "fluidui-browser", Width: 420, Height: 220,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
