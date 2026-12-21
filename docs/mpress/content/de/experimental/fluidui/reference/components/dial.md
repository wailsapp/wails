---
title: "Drehregler"
description: "Ein Drehregler wählt durch Ziehen oder mit den Pfeiltasten eine Zahl innerhalb eines Bereichs aus und eignet sich für kompakte Steuerelemente wie die Pinselgröße."
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="Ein runder Drehregler in Mittelstellung neben dem Text „Pinselgröße“: 50" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="Ein runder Drehregler in Mittelstellung neben dem Text „Pinselgröße“: 50" width="268" height="114">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung gezeichnet. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func dialExample() fluidui.Element {
	size := fluidui.NewText("Brush size: 50", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewDial(fluidui.SliderProps{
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
func NewDial(p SliderProps) Element
```

NewDial ist ein als runder Drehregler dargestellter Schieberegler: Ziehen Sie darüber oder verwenden Sie die Pfeil-, Pos1- und Ende-Tasten des Schiebereglers. Wert, Bereich, Schrittweite und Callbacks entsprechen denen eines Sliders.

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

SliderProps verwendet den Bereich 0..100, wenn beide Grenzen null sind. Die Schrittweite ist standardmäßig 1.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial` mit einem beliebigen der oben genannten Namen aus.
