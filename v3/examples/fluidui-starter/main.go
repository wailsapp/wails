package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	name, greeting := fluidui.NewProperty(""), fluidui.NewProperty("Who are you?")
	hello := func() fluidui.Element {
		return fluidui.FlexColumn("root",
			fluidui.Text("greeting", "").BindText(greeting).FontSize(24).Weight(600),
			fluidui.Input("name").Placeholder("Your name").BindValue(name).Fluid(),
			fluidui.Button("greet", "Greet").Do(func() error {
				greeting.Set("Hello, " + name.Get())
				return nil
			}),
		).Padding(24).Gap(12)
	}

	app := application.New(application.Options{
		Name: "fluidui-starter",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "fluidui-starter", Width: 420, Height: 220,
		Content: window.Content(hello),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
