package gallery

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Small compositions of ui widgets the gallery uses in several places, written as an
// application would write them.

// disclosure is a titled section that opens and closes, its content kept while closed:
// an accordion of one item.
func disclosure(id, title string, open bool, children ...fluidui.Element) fluidui.Element {
	var values []string
	if open {
		values = []string{id}
	}
	return fluidui.NewAccordion(fluidui.AccordionProps{Collapsible: true, Values: values,
		Items: []fluidui.AccordionItem{{Value: id, Title: title, Children: []fluidui.Element{
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6}, children...).ID(id + "-body")}}}}).ID(id)
}

// numberField edits a number between low and high, stepping by step and keeping up to
// two decimals of what is typed.
func numberField(id string, value, low, high, step float64, onChange func(float64)) fluidui.Element {
	return fluidui.NewNumberInput(fluidui.NumberInputOptions{Value: fluidui.NumberValue{Number: value}, Min: &low, Max: &high, Step: step, Precision: 2,
		OnChange: func(v fluidui.NumberValue) {
			if onChange != nil {
				onChange(v.Number)
			}
		}}).ID(id)
}

// colorEditor edits a colour in place.
func colorEditor(id string, value color.NRGBA, onChange func(color.NRGBA)) fluidui.Element {
	return fluidui.NewColorPicker(fluidui.ColorPickerOptions{Color: value, OnChange: onChange}).Element(id)
}

// newWorkspace is a docking workspace laid out as root, with the toolkit's motion.
func newWorkspace(panels []fluidui.DockPanel, root *fluidui.DockNode) (*fluidui.DockWorkspace, error) {
	ws, err := fluidui.NewDockWorkspace(panels, fluidui.DockLayout{Version: 1, Root: root})
	if err != nil {
		return nil, err
	}
	ws.AnimationDuration, ws.DropSettle = fluidui.DockAnimationDuration, fluidui.DockDropSettle
	return ws, nil
}
