---
title: "Scroll area"
description: "A scroll area gives content that is bigger than its box a scrolling viewport with scrollbars, wheel, touch and keyboard scrolling. It reports its offset and can be told where to scroll."
slug: "experimental/fluidui/reference/components/scroll-area"
sourcePath: "experimental/fluidui/reference/components/scroll-area.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/scroll-area-dark.webp?theme=dark" alt="An outlined box showing a list of versions from 2.30.0 downward, cut off at the bottom of the box with a scrollbar, above a line saying to scroll the list" width="828" height="345">
<img src="/assets/fluidui/reference/scroll-area-light.webp?theme=light" alt="An outlined box showing a list of versions from 2.30.0 downward, cut off at the bottom of the box with a scrollbar, above a line saying to scroll the list" width="828" height="345">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("scroll-status", "Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex("versions", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("version-%d", i), fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}))
	}
	return fluidui.NewFlex("scroll-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea("changelog", fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}
```

## API

### NewScrollArea

```go
func NewScrollArea(id string, props ScrollAreaProps, children ...Element) Element
```

NewScrollArea starts with a 300x200 viewport; use WithBounds/WithFlex to size it. Content dimensions can be omitted when retained children define them.

### ScrollAreaProps

```go
type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}
```

### ScrollOffset

```go
type ScrollOffset struct{ X, Y float64 }
```

ScrollOffset is expressed in logical content pixels.

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}
```

ScrollAreaOptions configures ScrollAreaKind. Nil selects smooth motion and automatic elasticity. Instant also removes spring/easing animation for reduced motion; direct pulls and explicit refresh holds remain available.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewScrollArea`, with any name above.
