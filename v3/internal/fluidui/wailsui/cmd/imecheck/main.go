// Command imecheck exposes only owned fixture state for actual OS IME acceptance.
package main

import (
	"encoding/json"
	"flag"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"log"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	statePath := flag.String("state", "", "private fixture state JSON path")
	dark := flag.Bool("dark", false, "use the dark palette")
	flag.Parse()
	if *statePath == "" {
		log.Fatal("-state is required")
	}
	app := application.New(application.Options{Name: "FluidUI IME check", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	var win *window.Window
	composition := fluidui.TextComposition{}
	win, err := window.NewWindow(app, window.WindowOptions{
		Window: application.WebviewWindowOptions{Title: "FluidUI IME check", Width: 760, Height: 420},
		NewView: func() (*window.View, error) {
			model := fluidui.NewUI()
			model.SetSkin(borealis.Skin())
			input := fluidui.NewInput(fluidui.InputProps{Value: "FluidUI"}).ID("ime-input").Width(fluidui.Percent(100))
			input.Widget.OnEvent = func(event fluidui.Event) {
				if event.Type == fluidui.CompositionChange {
					composition, _ = event.Value.(fluidui.TextComposition)
				}
			}
			root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(32), Gap: 20, Width: fluidui.Percent(100)},
				fluidui.NewText("Native IME acceptance", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("title"),
				fluidui.NewText("Compose, cancel, commit and undo using the operating system input method.", fluidui.TextProps{Truncate: true}).ID("hint"), input).ID("content")
			if err := model.AddTree(root); err != nil {
				return nil, err
			}
			if err := model.Focus("ime-input"); err != nil {
				return nil, err
			}
			theme := borealis.Light()
			if *dark {
				theme = borealis.Dark()
			}
			view := &window.View{UI: model, Theme: theme}
			view.Host(uihost.Key{}).FrameObserver = func(_ stage.FrameMetrics) {
				bounds, _ := model.Bounds("ime-input")
				anchor, caret, _ := model.Selection("ime-input")
				state := struct {
					PID                         int
					Text, Focused, NativeSource string
					Anchor, Caret               int
					Composition                 fluidui.TextComposition
					Bounds, NativeCaret         fluidui.Rect
				}{os.Getpid(), input.Widget.Text, model.Focused(), nativeInputSource(win), anchor, caret, composition, bounds, nativeCaret(win)}
				data, err := json.Marshal(state)
				if err == nil {
					err = os.WriteFile(*statePath+".tmp", data, 0600)
				}
				if err == nil {
					err = os.Rename(*statePath+".tmp", *statePath)
				}
				if err != nil {
					log.Print(err)
					app.Quit()
				}
			}
			return view, nil
		},
		OnError: func(err error) { log.Print(err); app.Quit() },
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
