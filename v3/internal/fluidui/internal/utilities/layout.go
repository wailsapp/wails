package utilities

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func fill() fluidui.FlexStyle {
	return fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinHeight: fluidui.Px(3)}
}
func column() fluidui.FlexStyle {
	return fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(12)}
}
func ptr[T any](value T) *T { return &value }
func utilityPage(title string, children ...fluidui.Element) fluidui.Element {
	heading := fluidui.NewText(title, fluidui.TextProps{Size: 24, Weight: 600}).ID("title").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(36), NoShrink: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(20)}, append([]fluidui.Element{heading}, children...)...).ID("app")
}
func (e *Explorer) View() *fluidui.UI { return e.UI }
