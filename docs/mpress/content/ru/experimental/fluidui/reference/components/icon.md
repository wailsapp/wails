---
title: "Значок"
description: "Значок отображает один глиф из встроенного набора Lucide в виде чёткого контурного рисунка. По умолчанию он использует цвет текста темы, если не задан другой цвет, и масштабируется до указанного размера."
slug: "experimental/fluidui/reference/components/icon"
sourcePath: "experimental/fluidui/reference/components/icon.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/icon-dark.webp?theme=dark" alt="Четыре значка в ряд: лупа, красное сердце, шестерёнка с тонким контуром и звезда большего размера" width="302" height="115">
<img src="/assets/fluidui/reference/icon-light.webp?theme=light" alt="Четыре значка в ряд: лупа, красное сердце, шестерёнка с тонким контуром и звезда большего размера" width="302" height="115">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой элемент.

```go
func iconExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 20, AlignItems: fluidui.AlignCenter},
		fluidui.NewIcon(lucide.Search, fluidui.IconOptions{}),
		// With no colour an icon follows the theme's foreground.
		fluidui.NewIcon(lucide.Heart, fluidui.IconOptions{Color: color.NRGBA{R: 225, G: 29, B: 72, A: 255}}),
		fluidui.NewIcon(lucide.Settings, fluidui.IconOptions{StrokeWidth: 1}).ID("settings"),
		fluidui.NewIcon(lucide.Star, fluidui.IconOptions{}).WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)))
}
```

## API

### NewIcon

```go
func NewIcon(glyph lucide.Icon, options IconOptions) Element
```

NewIcon отображает один отдельный значок Lucide. Его естественный размер — 24×24. Чтобы поместить значок в кнопку, переключатель или аналогичный компонент, вместо этого передайте компоненту IconSlots. Element.Icon(name) принимает имя в виде строки и подходит для имён, которые становятся известны только во время выполнения.

### IconOptions

```go
type IconOptions struct {
	// Nil inherits Theme.Foreground. A ThemeColor is read from the theme as the icon
	// draws, so it follows a theme change. Explicit transparent colours draw nothing.
	Color color.Color
	// Zero selects Lucide's default 2; negative or nonfinite widths draw nothing.
	StrokeWidth float64
	// Keep stroke width in logical pixels as the icon is resized. Device scale
	// still applies, just as CSS pixels become physical pixels on Retina screens.
	AbsoluteStrokeWidth bool
}
```

IconOptions следует стандартным настройкам SVG в Lucide: скруглённые концы и соединения линий, отсутствие заливки, кроме залитых деталей из исходного набора, и толщина линии 2 единиц viewBox.

Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewIcon`, указав любое из приведённых выше имён.
