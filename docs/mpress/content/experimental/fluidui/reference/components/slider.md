---
title: "Slider"
description: "A slider picks a number in a range by dragging a thumb or with the arrow keys. It can snap to a step."
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="Two horizontal sliders, the first at 40 of 100 with the line Volume: 40 under it, the second a little under the first third of its track" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="Two horizontal sliders, the first at 40 of 100 with the line Volume: 40 under it, the second a little under the first third of its track" width="548" height="176">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func sliderExample() fluidui.Element {
	volume := fluidui.NewText("volume-value", "Volume: 40", fluidui.TextProps{})
	return fluidui.NewFlex("slider-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider("volume", fluidui.SliderProps{
			Value: 40,
			Max:   100,
			OnChange: func(v float64) {
				volume.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
			},
		}),
		volume,
		fluidui.NewSlider("speed", fluidui.SliderProps{Min: 0.5, Max: 2, Step: 0.25, Value: 1}))
}
```

## API

### NewSlider

```go
func NewSlider(id string, props SliderProps) Element
```

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps uses a 0..100 range when both bounds are zero. Step defaults to 1.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider`, with any name above.
