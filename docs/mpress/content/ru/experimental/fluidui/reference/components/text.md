---
title: "Текст"
description: "Text отображает последовательность слов основным шрифтом темы оформления. Текст переносится по заданной ширине либо, если указано обрезать его, остаётся в одной строке и заканчивается многоточием."
slug: "experimental/fluidui/reference/components/text"
sourcePath: "experimental/fluidui/reference/components/text.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-dark.webp?theme=dark" alt="Три строки текста: обычное предложение, более крупная полужирная строка и длинная строка, обрезанная многоточием" width="698" height="161">
<img src="/assets/fluidui/reference/text-light.webp?theme=light" alt="Три строки текста: обычное предложение, более крупная полужирная строка и длинная строка, обрезанная многоточием" width="698" height="161">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такое значение.

```go
func textExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewText("Text wraps at the width it is given, and a single line is only as wide as itself.", fluidui.TextProps{}),
		fluidui.NewText("Heavier and larger", fluidui.TextProps{Size: 20, Weight: 700}),
		// Truncate keeps one line and ends it with an ellipsis where the width runs out.
		fluidui.NewText("Quarterly planning notes, revised after the review with the whole design and platform teams", fluidui.TextProps{Truncate: true}).
			WithWidth(fluidui.Px(320)))
}
```

## API

### NewText

```go
func NewText(text string, props TextProps) Element
```

### TextProps

```go
type TextProps struct {
	// Size zero uses the skin's text size.
	Size   float64
	Weight int
	// Truncate keeps the text to one line, shortened with an ellipsis to fit its width.
	Truncate bool
	// Align places each line across the width: start, centre or end.
	Align TextAlign
}
```

TextProps задаёт стиль Text. Text переносится по ширине, предоставленной компоновкой, а его высота соответствует высоте получившихся строк; если текст помещается, он занимает одну строку шириной с сам текст.

### TextAlign

```go
type TextAlign uint8
```

TextAlign размещает каждую строку Text по его ширине. Нулевое значение соответствует начальному краю, то есть правому краю для текста справа налево.

```go
const (
	TextAlignStart TextAlign = iota
	TextAlignCenter
	TextAlignEnd
)
```

Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewText`, указав любое из приведённых выше имён.
