---
title: "Ползунок"
description: "Ползунок позволяет выбрать число из диапазона перетаскиванием бегунка или клавишами со стрелками. Значение может изменяться с заданным шагом."
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="Два горизонтальных ползунка: первый установлен на 40 из 100, под ним строка «Громкость: 40»; второй установлен чуть ниже первой трети своей дорожки" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="Два горизонтальных ползунка: первый установлен на 40 из 100, под ним строка «Громкость: 40»; второй установлен чуть ниже первой трети своей дорожки" width="548" height="176">
</figure>

## Пример

Этот код создал показанное выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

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

Если обе границы равны нулю, SliderProps использует диапазон 0..100. По умолчанию Step равен 1.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider`, указав любое из приведённых выше имён.
