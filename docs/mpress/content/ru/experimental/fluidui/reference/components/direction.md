---
title: "Направление"
description: "Контейнер направления задаёт направление чтения для всего своего содержимого. При направлении справа налево зеркально отражаются строки, внутренние отступы, выравнивание и текст, поэтому интерфейс на арабском языке или иврите строится справа налево."
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="Форма с направлением справа налево: справа расположена арабская метка имени пользователя, рядом — текстовое поле с арабским текстом-заполнителем и две кнопки — «Сохранить» и «Отмена» на арабском языке, начиная от правого края" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="Форма с направлением справа налево: справа расположена арабская метка имени пользователя, рядом — текстовое поле с арабским текстом-заполнителем и две кнопки — «Сохранить» и «Отмена» на арабском языке, начиная от правого края" width="807" height="200">
</figure>

## Пример

Этот код создал показанное выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection(fluidui.RightToLeft,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(direction Direction, children ...Element) Element
```

NewDirection задаёт наследуемое направление визуального потока и логическое выравнивание. Виджеты и стили, принадлежащие вызывающему коду, сохраняются без изменений; фактические стили формируются во время компоновки. Вложенные контейнеры направления переопределяют направление родительского контейнера.

### Direction

```go
type Direction string
```

Direction передаёт наследуемое направление визуального потока поддерживающим его компонентам. Пустое значение наследует направление; корневой элемент без переопределения использует LeftToRight. Оно также задаёт направление текста и зеркально отражает логические отступы flex-контейнера, внутренние и внешние отступы, направление строк и выравнивание. Вложенные контейнеры направления переопределяют направление своих предков.

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection` с любым из указанных выше имён.
