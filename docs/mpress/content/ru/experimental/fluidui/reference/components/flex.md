---
title: "Flex"
description: "Flex-контейнер размещает дочерние элементы в строку или столбец с промежутками между ними и распределяет свободное пространство. Он служит основой большинства компоновок и, подобно CSS flexbox, поддерживает перенос, выравнивание и распределение элементов."
slug: "experimental/fluidui/reference/components/flex"
sourcePath: "experimental/fluidui/reference/components/flex.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/flex-dark.webp?theme=dark" alt="Карточка выпуска: строка с заголовком «Выпуск 2.4» и кнопками «Поделиться» и «Опубликовать» справа, строка тегов с переносом, разделительная линия и нижний колонтитул с датой слева и размером справа" width="829" height="219">
<img src="/assets/fluidui/reference/flex-light.webp?theme=light" alt="Карточка выпуска: строка с заголовком «Выпуск 2.4» и кнопками «Поделиться» и «Опубликовать» справа, строка тегов с переносом, разделительная линия и нижний колонтитул с датой слева и размером справа" width="829" height="219">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func flexExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		// A row: the title takes the free space and the buttons keep their size.
		fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8},
			fluidui.NewText("Release 2.4", fluidui.TextProps{Size: 18, Weight: 600}).WithFlex(fluidui.FlexStyle{Grow: 1}),
			fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.Share2}}),
			fluidui.NewButton("Publish", fluidui.ButtonProps{})),
		// Wrap lets the tags continue on the next line when they run out of room.
		fluidui.NewFlex(fluidui.FlexStyle{Wrap: fluidui.Wrap, Gap: 6},
			fluidui.NewBadge("performance", fluidui.Secondary),
			fluidui.NewBadge("accessibility", fluidui.Secondary),
			fluidui.NewBadge("windows", fluidui.Outline),
			fluidui.NewBadge("macos", fluidui.Outline),
			fluidui.NewBadge("linux", fluidui.Outline),
			fluidui.NewBadge("breaking change", fluidui.Destructive)),
		fluidui.NewSeparator(),
		// Justify spreads the free space between the items.
		fluidui.NewFlex(fluidui.FlexStyle{Justify: fluidui.SpaceBetween, AlignItems: fluidui.AlignCenter},
			fluidui.NewText("Released 12 November", fluidui.TextProps{Size: 12}),
			fluidui.NewText("18.4 MB", fluidui.TextProps{Size: 12})))
}
```

## API

### NewFlex

```go
func NewFlex(style FlexStyle, children ...Element) Element
```

NewFlex размещает дочерние элементы с помощью существующего механизма flex-компоновки.

### FlexStyle

```go
type FlexStyle struct {
	Direction                           FlexDirection
	Wrap                                FlexWrap
	Justify                             FlexJustify
	AlignItems, AlignContent, AlignSelf FlexAlign
	Gap, RowGap, ColumnGap              float64
	Padding, Margin                     Edges
	AutoMargin                          AutoMargins
	Grow, Shrink                        float64
	NoShrink                            bool
	// AspectRatio is the preferred border-box width/height ratio. Zero is auto
	// (ImageKind uses its bitmap's natural ratio);
	// a positive finite ratio supplies an automatic dimension from the other
	// dimension. Two definite dimensions and cross-axis stretching take precedence.
	AspectRatio                              float64
	Basis, Width, Height                     Length
	MinWidth, MinHeight, MaxWidth, MaxHeight Length
	Order                                    int
	Position                                 FlexPosition
	Left, Right, Top, Bottom                 Length
}
```

FlexStyle задаёт как свойства контейнера, так и свойства элемента. FlexKind размещает свои дочерние элементы; виджеты других типов используют только свойства элемента. Width и Height — размеры модели border-box. Автоматические минимальные размеры равны нулю. Нулевое значение Shrink означает 1; NoShrink явно отключает сжатие. Для компоновки не используются внешний механизм, Rust, Cgo или дополнительные нативные библиотеки.

### Edges

```go
type Edges struct{ Top, Right, Bottom, Left float64 }
```

### Length

```go
type Length struct {
	Value float64
	Unit  LengthUnit
}
```

Нулевое значение Length означает auto. Для Percent используются значения вида Percent(50), а не .5.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewFlex`, указав любое из приведённых выше имён.
