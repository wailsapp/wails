// Command screenreadercollections exercises native reader navigation through
// virtual collections. Its synthetic event log proves actions, not speech.
package main

import (
	"flag"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	lifetime := flag.Duration("timeout", 10*time.Minute, "close after this duration; zero waits for window close")
	dark := flag.Bool("dark", false, "use the dark palette")
	flag.Parse()
	if *lifetime < 0 {
		log.Fatal("timeout must be nonnegative")
	}
	app := application.New(application.Options{Name: "FluidUI collection reader check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	_, err := window.NewWindow(app, window.WindowOptions{Window: application.WebviewWindowOptions{Title: "FluidUI collection reader check", Width: 1100, Height: 840}, NewView: func() (*window.View, error) {
		model, err := newCollections()
		theme := borealis.Light()
		if *dark {
			theme = borealis.Dark()
		}
		return &window.View{UI: model, Theme: theme}, err
	}, OnError: func(err error) { log.Print(err); app.Quit() }})
	if err != nil {
		log.Fatal(err)
	}
	if *lifetime > 0 {
		time.AfterFunc(*lifetime, app.Quit)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
