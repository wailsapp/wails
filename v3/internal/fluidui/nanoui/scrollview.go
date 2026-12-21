package nanoui

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// ScrollViewProps configures a NanoUI scroll view. Content dimensions can be
// omitted when retained children define them. Offset is expressed in content
// pixels; the engine clamps it to the current viewport.
type ScrollViewProps struct {
	ContentWidth, ContentHeight float64
	Offset                      fluidui.ScrollOffset
	// FadeWidth softly fades overflowing content at the viewport edges. Zero
	// keeps NanoUI's plain, content-first edges.
	FadeWidth float64
	Disabled  bool
	// Label and Description give the scroll group a name and state description
	// for accessibility adapters. Empty values keep the native group semantics.
	Label, Description string
	OnScroll           func(fluidui.ScrollOffset)
}

// NewScrollView creates a NanoUI-style vertical scroll container. It is a
// native ScrollAreaKind: wheel, touch, keyboard, focus reveal, scrollbar
// dragging, accessibility and layout all remain owned by FluidUI.
func NewScrollView(id string, props ScrollViewProps, children ...fluidui.Element) fluidui.Element {
	e := fluidui.NewScrollArea(fluidui.ScrollAreaProps{
		ContentWidth:  props.ContentWidth,
		ContentHeight: props.ContentHeight,
		Offset:        props.Offset,
		OnScroll:      props.OnScroll,
	}, children...).ID(id)
	e.Widget.ScrollArea = &fluidui.ScrollAreaOptions{
		FadeWidth:            props.FadeWidth,
		HorizontalElasticity: fluidui.ScrollElasticAutomatic,
		VerticalElasticity:   fluidui.ScrollElasticAutomatic,
	}
	e.Widget.Disabled = props.Disabled
	if props.Label != "" || props.Description != "" {
		options := &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Description: props.Description}
		if props.Label != "" {
			label := props.Label
			options.Label = &label
		}
		e.Widget.Accessibility = options
	}
	return e
}
