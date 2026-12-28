---
title: "Панель пути"
description: "Панель пути — это цепочка элементов, представляющая путь к файлу или другому глубоко вложенному расположению, как в файловом менеджере. Если путь длиннее доступного пространства, его конец остаётся видимым, а каждый элемент можно выбрать."
slug: "experimental/fluidui/reference/components/path-bar"
sourcePath: "experimental/fluidui/reference/components/path-bar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/path-bar-dark.webp?theme=dark" alt="Цепочка из пяти элементов — Home, Projects, website, assets и images, — разделённых шевронами; последний элемент выделен, а ниже находится строка с предложением щёлкнуть папку" width="505" height="122">
<img src="/assets/fluidui/reference/path-bar-light.webp?theme=light" alt="Цепочка из пяти элементов — Home, Projects, website, assets и images, — разделённых шевронами; последний элемент выделен, а ниже находится строка с предложением щёлкнуть папку" width="505" height="122">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой элемент.

```go
func pathBarExample() fluidui.Element {
	status := fluidui.NewText("Click a folder", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewPathBar(&fluidui.PathBar{
			Items: []fluidui.PathStep{
				{ID: "home", Text: "Home"},
				{ID: "projects", Text: "Projects"},
				{ID: "website", Text: "website"},
				{ID: "assets", Text: "assets"},
				{ID: "images", Text: "images"},
			},
			Active:   "images",
			OnSelect: func(id string) { status.Widget.Text = "Open " + id },
		}),
		status)
}
```

## API

### NewPathBar

```go
func NewPathBar(b *PathBar) Element
```

NewPathBar предоставляет одну позицию табуляции. Клавиши «Стрелка влево»/«Стрелка вправо» и Home/End перемещают клавиатурный курсор; Enter/Пробел активируют выбранный элемент через OnSelect. Каждый элемент также предоставляет нативные действия фокусировки и активации для специальных возможностей.

### PathBar

```go
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	// contains filtered or unexported fields
}
```

PathBar представляет состояние цепочки: приложение изменяет Items и Active на месте, а затем инициирует перерисовку хоста. Если цепочка длиннее своей ширины, её конец остаётся видимым. При фокусировке с клавиатуры отображается элемент, на котором находится фокус.

### PathStep

```go
type PathStep struct{ ID, Text string }
```

PathStep представляет один элемент цепочки навигации. Идентификаторы обозначают логические элементы и должны быть уникальными в пределах цепочки.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPathBar`, указав любое из приведённых выше имён.
