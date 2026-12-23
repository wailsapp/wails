---
title: "Карточка"
description: "Карточка — это панель с рамкой, которая объединяет связанное содержимое. Если указаны заголовок, описание или действия, у карточки появляется отделённая тонкой линией шапка, а всё остальное располагается под ней."
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="Карточка с заголовком «Командный план», меткой «Популярный» справа от него, описанием, ценой, строкой о количестве мест и кнопкой «Выбрать план»" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="Карточка с заголовком «Командный план», меткой «Популярный» справа от него, описанием, ценой, строкой о количестве мест и кнопкой «Выбрать план»" width="588" height="324">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой элемент.

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(props CardProps, children ...Element) Element
```

NewCard — это контейнер: его дочерние элементы участвуют в компоновке и взаимодействии.

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps управляет компоновкой шапки и содержимого карточки.

Если указаны Title, Description или Actions, у карточки есть шапка: заголовок, описание под ним приглушённым текстом и действия в конце шапки; снизу она отделена тонкой линией. Если Layout равен nil, содержимое располагается в столбец с внутренними отступами 16 пикселей и интервалом 8 пикселей; если шапки нет — в столбец с внутренними отступами 24 пикселей и интервалом 16 пикселей. Переданная компоновка используется без изменений.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard`, указав любое из приведённых выше имён.
