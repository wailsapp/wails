---
title: "Блочная модель"
description: "Диаграмма блочной модели показывает внешние отступы, рамку, внутренние отступы и размер содержимого элемента в виде вложенных прямоугольников, как в инструментах разработчика браузера."
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="Вложенные прямоугольники с метками внешнего отступа, рамки и внутреннего отступа вокруг области содержимого размером 320 на 96" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="Вложенные прямоугольники с метками внешнего отступа, рамки и внутреннего отступа вокруг области содержимого размером 320 на 96" width="817" height="352">
</figure>

## Пример

Этот код создал приведённое выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такое значение.

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel(&fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(values *BoxModelValues) Element
```

NewBoxModel отрисовывает вложенные области внешнего отступа, рамки, внутреннего отступа и содержимого на основе \*values. Приложение обновляет эти значения на месте, а затем инвалидирует хост. Если задан Hover, при наведении на область сведения о ней передаются через OnHover ("margin", "border", "padding", "content" или "").

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues содержит данные, отображаемые на диаграмме блочной модели: используемые размеры краёв сверху, справа, снизу и слева, а также размер содержимого. Для элемента без области значение Present равно false.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel`, указав любое из приведённых выше имён.
