package main

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// motionViewport gives moving samples a fixed paint/input boundary. The inner
// row centres their untransformed layout, reserving room for both directions of
// travel. Its dimensions equal the viewport, so the motion does not create
// scrollbars; transforms never enlarge scroll content. Disable elastic gestures
// so a preview cannot be pulled away from its boundary.
func motionViewport(id string, height float64, content fluidui.Element) fluidui.Element {
	lane := fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Row, Justify: fluidui.JustifyCenter, AlignItems: fluidui.AlignCenter,
		Width: fluidui.Percent(100), Height: fluidui.Px(height),
	}, content).ID(id + "::content")
	viewport := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, lane).ID(id).WithFlex(fluidui.FlexStyle{
		Width: fluidui.Percent(100), Height: fluidui.Px(height), NoShrink: true, MinWidth: fluidui.Px(0),
	})
	viewport.Widget.ScrollArea = &fluidui.ScrollAreaOptions{
		Behavior:             fluidui.ScrollInstant,
		HorizontalElasticity: fluidui.ScrollElasticNone, VerticalElasticity: fluidui.ScrollElasticNone,
	}
	return viewport
}
