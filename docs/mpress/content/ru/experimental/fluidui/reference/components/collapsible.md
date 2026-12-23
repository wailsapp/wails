---
title: "Сворачиваемая область"
description: "Сворачиваемая область показывает или скрывает одну область содержимого при нажатии на её переключатель. Пока содержимое скрыто, его состояние, например введённый текст, сохраняется."
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="Контурная кнопка «Показать изменённые файлы» со значком разворачивания, под которой расположен открытый список из трёх имён файлов" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="Контурная кнопка «Показать изменённые файлы» со значком разворачивания, под которой расположен открытый список из трёх имён файлов" width="308" height="214">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой элемент.

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible`, указав любое из приведённых выше имён.
