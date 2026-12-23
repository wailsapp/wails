---
title: "Schieberegler"
description: "Mit einem Schieberegler lässt sich durch Ziehen des Griffs oder mit den Pfeiltasten eine Zahl innerhalb eines Bereichs auswählen. Er kann in festgelegten Schritten einrasten."
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="Zwei horizontale Schieberegler: Der erste steht bei 40 von 100, darunter die Zeile „Lautstärke: 40“. Der zweite steht etwas unterhalb des ersten Drittels seiner Spur." width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="Zwei horizontale Schieberegler: Der erste steht bei 40 von 100, darunter die Zeile „Lautstärke: 40“. Der zweite steht etwas unterhalb des ersten Drittels seiner Spur." width="548" height="176">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung gezeichnet. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func sliderExample() fluidui.Element {
	volume := fluidui.NewText("Volume: 40", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider(fluidui.SliderProps{
			Value: 40,
			Max:   100,
			OnChange: func(v float64) {
				volume.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
			},
		}),
		volume,
		fluidui.NewSlider(fluidui.SliderProps{Min: 0.5, Max: 2, Step: 0.25, Value: 1}))
}
```

## API

### NewSlider

```go
func NewSlider(props SliderProps) Element
```

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps verwendet den Bereich 0..100, wenn beide Grenzen null sind. Der Standardwert für Step ist 1.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider` mit einem beliebigen der oben genannten Namen aus.
