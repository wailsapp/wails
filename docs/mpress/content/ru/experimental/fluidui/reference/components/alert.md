---
title: "Оповещение"
description: "Оповещение — это баннер на странице, который сообщает читателю информацию и содержит заголовок, описание и значок. Деструктивный вариант предназначен для ошибок."
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="Два баннера с рамкой: «Изменения сохранены» с описанием и «Не удалось подключиться» в красном деструктивном стиле" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="Два баннера с рамкой: «Изменения сохранены» с описанием и «Не удалось подключиться» в красном деструктивном стиле" width="828" height="296">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно разместить в любом месте дерева окна, где принимается такое значение.

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
}
```

### Variant

```go
type Variant string
```

Variant определяет внешний вид элемента управления. Нулевое значение эквивалентно Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert`, указав любое из приведённых выше имён.
