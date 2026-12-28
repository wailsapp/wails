---
title: "Разделитель"
description: "Разделитель — это тонкая линия, которая отделяет содержимое по ширине столбца или соседние элементы в строке. Чтобы провести линию поперёк, задайте ей высоту в один пиксель; чтобы поставить её между элементами, задайте ширину в один пиксель и нужную высоту."
slug: "experimental/fluidui/reference/components/separator"
sourcePath: "experimental/fluidui/reference/components/separator.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/separator-dark.webp?theme=dark" alt="Заголовок и слоган, горизонтальная линия, а под ней три ссылки — Docs, Source и Blog, разделённые короткими вертикальными линиями" width="503" height="189">
<img src="/assets/fluidui/reference/separator-light.webp?theme=light" alt="Заголовок и слоган, горизонтальная линия, а под ней три ссылки — Docs, Source и Blog, разделённые короткими вертикальными линиями" width="503" height="189">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func separatorExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(320)},
		fluidui.NewTypography("Wails", fluidui.TypographyProps{Style: fluidui.Heading4}).ID("name"),
		fluidui.NewText("Desktop apps in Go.", fluidui.TextProps{}),
		fluidui.NewSeparator().WithHeight(fluidui.Px(1)),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(20)},
			fluidui.NewText("Docs", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Source", fluidui.TextProps{}),
			fluidui.NewSeparator().WithWidth(fluidui.Px(1)).WithHeight(fluidui.Px(16)),
			fluidui.NewText("Blog", fluidui.TextProps{})))
}
```

## API

### NewSeparator

```go
func NewSeparator() Element
```

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSeparator`, указав любое из приведённых выше имён.
