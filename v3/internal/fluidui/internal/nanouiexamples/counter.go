package nanouiexamples

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/nanoui"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// CounterState is the small state model behind the upstream counter example.
type CounterState struct{ Value int64 }

func (c *CounterState) Add(delta int64) int64 {
	c.Value += delta
	return c.Value
}

func (c *CounterState) Reset() { c.Value = 0 }

// Counter returns the native counterpart of examples/counter.
func Counter() App {
	state := &CounterState{}
	value := nanoui.NewText("counter-value", "0", nanoui.TextProps{Size: 56, Weight: 700})
	var reset fluidui.Element
	update := func() {
		value.Widget.Text = fmt.Sprint(state.Value)
		reset.Widget.Disabled = state.Value == 0
	}
	minus := nanoui.NewButton("counter-decrement", "−", nanoui.ButtonProps{OnClick: func() { state.Add(-1); update() }, Label: "Decrement"})
	plus := nanoui.NewButton("counter-increment", "Increment", nanoui.ButtonProps{Variant: nanoui.ButtonPrimary, OnClick: func() { state.Add(1); update() }})
	reset = nanoui.NewButton("counter-reset", "Reset", nanoui.ButtonProps{Variant: nanoui.ButtonGhost, Disabled: true, OnClick: func() { state.Reset(); update() }})
	row := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter}, minus, plus, reset).ID("counter-actions")
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Percent(100), Padding: fluidui.AllEdges(32), Gap: 18, AlignItems: fluidui.AlignCenter, Justify: fluidui.JustifyCenter},
		nanoui.NewHeading("counter-title", "Counter", nanoui.HeadingProps{Level: nanoui.HeadingLevel1}),
		value,
		row,
		nanoui.NewText("counter-hint", "Increment, decrement, or reset the value.", nanoui.TextProps{Tone: nanoui.TextToneMuted}),
	).ID("counter-content")
	return App{Title: "Counter", Width: 520, Height: 360, View: func() fluidui.Element { return content }}
}
