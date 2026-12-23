---
title: "Пустое состояние"
description: "Пустое состояние заполняет область, в которой пока ничего нет, объясняя, чего не хватает и что с этим делать. Добавьте к нему кнопку, запускающую первое действие."
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="Значок папки над заголовком «Проектов пока нет», строка описания и кнопка «Создать проект»; всё выровнено по центру" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="Значок папки над заголовком «Проектов пока нет», строка описания и кнопка «Создать проект»; всё выровнено по центру" width="337" height="340">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такое значение.

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty`, указав любое из приведённых выше имён.
