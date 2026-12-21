package transitioneditor_test

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func ExampleEditor_Attach() {
	app := fluidui.NewUI()
	layout := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column},
		fluidui.NewInput(fluidui.InputProps{Placeholder: "Find an invoice"}).ID("invoice-search"),
		fluidui.NewButton("Refresh", fluidui.ButtonProps{}).ID("refresh-invoices")).ID("invoice-layout")
	if err := app.AddTree(layout); err != nil {
		panic(err)
	}

	inspector := transitioneditor.New("motion-tools", transitioneditor.Options{})
	if err := inspector.Attach(app, "invoice-layout"); err != nil {
		panic(err)
	}
	// Mount inspector.Element() in the host's scrollable inspector area.
	inspector.SetTarget("refresh-invoices")
	inspector.SetChannel(transitioneditor.AppearanceChannel)
	fmt.Println(inspector.Selected(), inspector.Channel(), len(inspector.Targets()))
	// Output: refresh-invoices appearance 3
}
