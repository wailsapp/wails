package main

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// say updates the text of a status line by ID. Mount callbacks use it because
// they run on widgets the UI owns rather than ones the demo kept a pointer to.
func say(u *fluidui.UI, id, text string) {
	if w, ok := u.Lookup(id); ok {
		w.Text = text
	}
}

// column is a vertical stack with the showcase's usual gap.
func column(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 14}, children...).ID(id)
}

// row is a horizontal, vertically centred stack.
func row(id string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter}, children...).ID(id)
}
