// Command invocationcheck supplies synthetic stateless commands for a real UIA
// event subscriber. Its callback log proves application completion, not delivery.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	statePath := flag.String("state", "", "owned synthetic callback state file")
	lifetime := flag.Duration("timeout", 3*time.Minute, "bounded fixture lifetime")
	flag.Parse()
	if *statePath == "" || *lifetime <= 0 {
		log.Fatal("state path and positive lifetime required")
	}
	app := application.New(application.Options{Name: "FluidUI invocation audit", Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	_, err := window.NewWindow(app, window.WindowOptions{Window: application.WebviewWindowOptions{Title: "FluidUI invocation audit", Width: 520, Height: 500}, NewView: func() (*window.View, error) {
		model := fluidui.NewUI()
		model.SetSkin(borealis.Skin())
		state := struct {
			PID    int
			Counts map[string]int
			Focus  string
		}{PID: os.Getpid(), Counts: map[string]int{}}
		write := func() {
			data, err := json.Marshal(state)
			if err != nil {
				panic(err)
			}
			temporary := *statePath + ".tmp"
			if err = os.WriteFile(temporary, data, 0600); err != nil {
				panic(err)
			}
			if err = os.Rename(temporary, *statePath); err != nil {
				panic(err)
			}
		}
		complete := func(id string) { state.Counts[id]++; write(); log.Printf("completed %s %d", id, state.Counts[id]) }
		run := fluidui.NewButton("Run command", fluidui.ButtonProps{OnClick: func() { complete("run") }}).ID("run")
		remove := fluidui.NewButton("Remove command", fluidui.ButtonProps{OnClick: func() { complete("remove"); _ = model.Remove("remove") }}).ID("remove")
		disabled := fluidui.NewButton("Disabled command", fluidui.ButtonProps{OnClick: func() { complete("disabled") }}).ID("disabled")
		disabled.Widget.Disabled = true
		menu := fluidui.NewDropdownMenu("Commands", fluidui.DropdownMenuProps{Options: []fluidui.SelectOption{{Value: "run", Label: "Menu command"}}, OnAction: func(string) { complete("menu") }}).ID("menu")
		rejectName := "Reject command"
		reject := fluidui.NewCustomElement(&rejectedCommand{}, fluidui.CustomElementOptions{Focusable: true, Accessibility: &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityButton, Label: &rejectName}}).ID("reject")
		model.OnEvent = func(event fluidui.Event) {
			if event.Type == fluidui.Focus {
				state.Focus = event.ID
				write()
			}
		}
		err := model.AddTree(fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(24), Gap: 16}, fluidui.NewText("Invocation completion audit", fluidui.TextProps{Size: 16, Weight: 600, Truncate: true}).ID("title"), run, remove, disabled, reject, menu).ID("root"))
		write()
		return &window.View{UI: model, Theme: borealis.Light()}, err
	}, OnError: func(err error) { log.Print(err); app.Quit() }})
	if err != nil {
		log.Fatal(err)
	}
	time.AfterFunc(*lifetime, app.Quit)
	if err = app.Run(); err != nil {
		log.Fatal(err)
	}
}

type rejectedCommand struct{}

func (*rejectedCommand) Measure(fluidui.ElementConstraints) fluidui.ElementSize {
	return fluidui.ElementSize{Width: 240, Height: 32}
}
func (*rejectedCommand) Layout(fluidui.ElementSize)                          {}
func (*rejectedCommand) Paint(*fluidui.Renderer, fluidui.CustomPaintContext) {}
func (*rejectedCommand) Accessibility() fluidui.CustomAccessibility {
	return fluidui.CustomAccessibility{Actions: fluidui.AccessibilityActivate}
}
func (*rejectedCommand) PerformAccessibilityAction(fluidui.CustomElementContext, fluidui.AccessibilityAction) bool {
	return false
}
