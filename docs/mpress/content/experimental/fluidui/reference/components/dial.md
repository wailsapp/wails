---
title: "Dial"
description: "A dial picks a number in a range by dragging or with the arrow keys, for compact controls such as a brush size."
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="A round dial set to the middle, next to the text Brush size: 50" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="A round dial set to the middle, next to the text Brush size: 50" width="268" height="114">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func dialExample() fluidui.Element {
	size := fluidui.NewText("brush-size", "Brush size: 50", fluidui.TextProps{})
	return fluidui.NewFlex("dial-example", fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewDial("brush", fluidui.SliderProps{
			Value: 50,
			Max:   100,
			OnChange: func(v float64) {
				size.Widget.Text = fmt.Sprintf("Brush size: %.0f", v)
			},
		}),
		size)
}
```

## API

### NewDial

```go
func NewDial(id string, p SliderProps) Element
```

NewDial is a slider drawn as a round dial: drag across it, or use the slider's arrow, Home and End keys. Its value, range, step and callbacks are a Slider's.

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps uses a 0..100 range when both bounds are zero. Step defaults to 1.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial`, with any name above.
