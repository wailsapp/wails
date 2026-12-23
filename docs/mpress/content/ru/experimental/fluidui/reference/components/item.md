---
title: "Элемент"
description: "Элемент — это одна строка списка: значок, заголовок и описание. Используйте его для настроек, результатов поиска и любых списков, в которых каждая запись именует что-либо."
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="Две строки списка: «Документация» со значком и контуром и «Примечания к выпуску» без значка и контура" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="Две строки списка: «Документация» со значком и контуром и «Примечания к выпуску» без значка и контура" width="644" height="263">
</figure>

## Пример

Это код, который отрисовал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem`, указав любое из приведённых выше имён.
