---
title: "Хлебные крошки"
description: "Хлебные крошки показывают положение пользователя в иерархии в виде цепочки ссылок и позволяют вернуться на вышестоящие уровни. Элемент с пометкой Current обозначает текущую страницу."
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="Цепочка из пунктов «Главная», «Компоненты» и «Хлебные крошки», разделённых шевронами; последний пункт выделен полужирным, а ниже расположена строка с предложением нажать на элемент цепочки" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="Цепочка из пунктов «Главная», «Компоненты» и «Хлебные крошки», разделённых шевронами; последний пункт выделен полужирным, а ниже расположена строка с предложением нажать на элемент цепочки" width="411" height="114">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такой элемент.

```go
func breadcrumbExample() fluidui.Element {
	status := fluidui.NewText("Click a crumb", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{
			Items: []fluidui.BreadcrumbItem{
				{Value: "home", Text: "Home"},
				{Value: "components", Text: "Components"},
				{Value: "breadcrumb", Text: "Breadcrumb", Current: true},
			},
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewBreadcrumb

```go
func NewBreadcrumb(props BreadcrumbProps) Element
```

### BreadcrumbProps

```go
type BreadcrumbProps struct {
	Items      []BreadcrumbItem
	OnNavigate func(string)
}
```

### BreadcrumbItem

```go
type BreadcrumbItem struct {
	Value, Text string
	Current     bool
}
```

Чтобы просмотреть описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb`, указав любое из приведённых выше имён.
