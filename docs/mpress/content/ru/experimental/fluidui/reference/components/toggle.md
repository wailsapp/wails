---
title: "Переключатель"
description: "Переключатель — это кнопка, которая остаётся нажатой до следующего нажатия. Он подходит для выбора между включённым и выключенным состояниями, например для полужирного начертания текста, и сообщает о каждом изменении."
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="Три контурные кнопки-переключателя в ряд: «Полужирный», «Курсив» (нажата) и кнопка «Подчёркивание» только со значком; ниже — строка «Полужирный выключен»" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="Три контурные кнопки-переключателя в ряд: «Полужирный», «Курсив» (нажата) и кнопка «Подчёркивание» только со значком; ниже — строка «Полужирный выключен»" width="368" height="137">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такое значение.

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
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

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots размещает значки Lucide до и после текста компонента. Это предпочтительный способ добавить значок в компонент: значки представлены типизированными значениями lucide.Icon, которые проверяются при компиляции кода. Element.Icon(name) делает то же самое, используя строковое имя, а NewIcon создаёт самостоятельный значок. Компонент управляет размером, интервалами, цветами состояний и прозрачностью в отключённом состоянии. Чтобы элемент управления отображал только значок, задайте IconOnly в ButtonProps или ToggleProps. Options переопределяет цвет или обводку значков, но не внешний вид метки. Для типизированных значков, как и для Renderer.DrawIcon, требуется GPU IconBackend.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle`, указав любое из приведённых выше имён.
