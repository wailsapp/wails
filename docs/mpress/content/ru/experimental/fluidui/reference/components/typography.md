---
title: "Типографика"
description: "Типографика — это текст с определённой ролью: заголовок, вводный абзац, основной текст, цитата или приглушённое примечание. Размер, насыщенность и цвет каждой роли задаются темой оформления, поэтому страница сохраняет единый ритм без ручного выбора размеров."
slug: "experimental/fluidui/reference/components/typography"
sourcePath: "experimental/fluidui/reference/components/typography.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/typography-dark.webp?theme=dark" alt="Крупный заголовок, заголовок раздела меньшего размера, вводный абзац, основной текст, цитата с отступом и приглушённое примечание — от самого крупного к самому мелкому" width="814" height="430">
<img src="/assets/fluidui/reference/typography-light.webp?theme=light" alt="Крупный заголовок, заголовок раздела меньшего размера, вводный абзац, основной текст, цитата с отступом и приглушённое примечание — от самого крупного к самому мелкому" width="814" height="430">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой элемент.

```go
func typographyExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewTypography("Project FluidUI", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("Getting started", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("Build a desktop app with one codebase and a native look.", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("Typography picks the size, weight and colour for a role, so a page keeps one rhythm.", fluidui.TypographyProps{}),
		fluidui.NewTypography("Simplicity is the ultimate sophistication.", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		fluidui.NewTypography("Last edited two days ago", fluidui.TypographyProps{Style: fluidui.MutedText}))
}
```

## API

### NewTypography

```go
func NewTypography(text string, props TypographyProps) Element
```

NewTypography создаёт текст с переносом строк в виде сохраняемого листового элемента макета. BindText отображает Ref, а Tone изменяет его цвет. Если пользователям нужно редактировать и выделять текст, используйте Input или Textarea.

### TypographyProps

```go
type TypographyProps struct{ Style TypographyStyle }
```

TypographyProps задаёт семантическое оформление текста. Текст переносится по выделенной ширине, а его измеренная высота учитывается в гибком макете.

### TypographyStyle

```go
type TypographyStyle string
```

```go
const (
	Paragraph  TypographyStyle = ""
	Heading1   TypographyStyle = "h1"
	Heading2   TypographyStyle = "h2"
	Heading3   TypographyStyle = "h3"
	Heading4   TypographyStyle = "h4"
	Lead       TypographyStyle = "lead"
	SmallText  TypographyStyle = "small"
	MutedText  TypographyStyle = "muted"
	Blockquote TypographyStyle = "blockquote"
	InlineCode TypographyStyle = "code"
	CodeBlock  TypographyStyle = "pre"
)
```

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTypography`, указав любое из приведённых выше имён.
