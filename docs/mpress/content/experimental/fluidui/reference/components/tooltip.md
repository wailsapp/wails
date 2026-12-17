---
title: "Tooltip"
description: "A tooltip is a short hint that appears beside a control when the pointer rests on it or it takes keyboard focus. Any element can have one with WithTooltip, and WithTooltipOptions sets its side, alignment and width."
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="A Save button with a small hint below it, aligned to its left edge, reading Save the document (Ctrl+S), next to a Share button" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="A Save button with a small hint below it, aligned to its left edge, reading Save the document (Ctrl+S), next to a Share button" width="313" height="151">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex("tooltip-example", fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("save", "Save", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("share", "Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip adds a tooltip to the element's root widget.

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions configures placement, delay and hover behaviour of WithTooltip.

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions controls an attached tooltip. Defaults match Australis: top, centre, zero side offset, and viewport collisions enabled. The measured 10px arrow is added to SideOffset. Start/end follow the trigger's text direction. Explicit positive TooltipBounds width and height retain manual placement.

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming configures all attached tooltips in a UI. OpenDelay defaults to zero (Australis). NewUI uses a 300ms SkipDelay: after a tooltip closes, hovering another trigger within that interval opens immediately. Zero disables skipping. Keyboard focus always opens immediately. Negative durations act as zero.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip`, with any name above.
