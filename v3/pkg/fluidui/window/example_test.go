package window_test

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// These compile but do not run, because they open windows.

func ExampleContent() {
	notes := func() fluidui.Element {
		return fluidui.FlexColumn("root",
			fluidui.Text("title", "Notes").FontSize(24).Weight(600),
			fluidui.Textarea("note").Placeholder("Write something").Fluid().Grow(1),
		).Padding(24).Gap(12)
	}
	app := application.New(application.Options{
		Name: "Notes",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidWindow(application.FluidWindowOptions{
		Title: "Notes", Width: 800, Height: 600,
		Content: window.Content(notes, window.Skin(skins.Australis)),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// A second window is a second call.
func ExampleContent_secondWindow() {
	content := func() fluidui.Element { return fluidui.Text("hello", "Hello") }
	app := application.New(application.Options{Name: "Main"})
	app.Window.NewFluidWindow(application.FluidWindowOptions{Title: "Main", Content: window.Content(content)})
	app.Window.NewFluidWindow(application.FluidWindowOptions{Title: "Inspector", Width: 320, Height: 480, Content: window.Content(content)})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
