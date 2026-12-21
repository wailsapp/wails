---
title: "Круговой регулятор"
description: "Круговой регулятор позволяет выбирать число из диапазона перетаскиванием или клавишами со стрелками и подходит для компактных элементов управления, например для выбора размера кисти."
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="Круговой регулятор, установленный в среднее положение, рядом с текстом «Размер кисти: 50»" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="Круговой регулятор, установленный в среднее положение, рядом с текстом «Размер кисти: 50»" width="268" height="114">
</figure>

## Пример

Это код, который сформировал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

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

NewDial — это ползунок, отображаемый как круговой регулятор. Перетаскивайте указатель по нему либо используйте поддерживаемые ползунком клавиши со стрелками, Home и End. Значение, диапазон, шаг и функции обратного вызова у него такие же, как у Slider.

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

Если обе границы равны нулю, SliderProps использует диапазон 0..100. По умолчанию шаг равен 1.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial`, указав любое из приведённых выше имён.
