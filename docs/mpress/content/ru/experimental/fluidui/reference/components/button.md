---
title: "Кнопка"
description: "Кнопка выполняет действие при нажатии указателем, клавишей Enter или пробелом. Она доступна в шести вариантах оформления, может содержать значки или состоять только из значка."
slug: "experimental/fluidui/reference/components/button"
sourcePath: "experimental/fluidui/reference/components/button.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/button-dark.webp?theme=dark" alt="Семь кнопок: основная, дополнительная, контурная, прозрачная, опасного действия, ссылка в виде цветного текста и неактивная с приглушённым оформлением; затем ряд кнопок со значками и строка с количеством нажатий одной из кнопок" width="772" height="270">
<img src="/assets/fluidui/reference/button-light.webp?theme=light" alt="Семь кнопок: основная, дополнительная, контурная, прозрачная, опасного действия, ссылка в виде цветного текста и неактивная с приглушённым оформлением; затем ряд кнопок со значками и строка с количеством нажатий одной из кнопок" width="772" height="270">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func buttonExample() fluidui.Element {
	presses := 0
	status := fluidui.NewText("Press any button", fluidui.TextProps{})
	press := func() {
		presses++
		status.Widget.Text = fmt.Sprintf("Pressed %d times", presses)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Default", fluidui.ButtonProps{OnClick: press}),
			fluidui.NewButton("Secondary", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: press}),
			fluidui.NewButton("Outline", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: press}),
			fluidui.NewButton("Ghost", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: press}),
			fluidui.NewButton("Destructive", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: press}),
			fluidui.NewButton("Link", fluidui.ButtonProps{Variant: fluidui.Link, OnClick: press}),
			fluidui.NewButton("Disabled", fluidui.ButtonProps{Disabled: true})),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, Wrap: fluidui.Wrap},
			fluidui.NewButton("Download", fluidui.ButtonProps{Icons: fluidui.IconSlots{Leading: lucide.Download}, OnClick: press}),
			fluidui.NewButton("Next", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Trailing: lucide.ChevronRight}, OnClick: press}),
			// An icon-only button keeps its text as its tooltip and accessible name.
			fluidui.NewButton("Add", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true, OnClick: press})),
		status)
}
```

## API

### NewButton

```go
func NewButton(text string, props ButtonProps) Element
```

NewButton создаёт кнопку с текстовой меткой, которая выполняет props.OnClick при нажатии указателем, клавишей Enter или пробелом. Если задан IconOnly, text используется как всплывающая подсказка и как название, произносимое программой чтения с экрана.

### ButtonProps

```go
type ButtonProps struct {
	Variant  Variant
	Disabled bool
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square button. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly             bool
	Trigger, CloseTarget string
	OnClick              func()
}
```

ButtonProps настраивает действие. Trigger открывает наложение или переключает сворачиваемый элемент; CloseTarget закрывает наложение. OnClick выполняется после активации.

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

IconSlots размещает значки Lucide до и после текста компонента. Это предпочтительный способ добавить значок в компонент: значки задаются типизированными значениями lucide.Icon, которые проверяются при компиляции кода. Element.Icon(name) делает то же самое по строковому имени, а NewIcon создаёт отдельный значок. Компонент управляет размером, интервалами, цветами состояний и прозрачностью в отключённом состоянии. Для элемента управления, отображающего только значок, задайте IconOnly в ButtonProps или ToggleProps. Options переопределяет цвет или толщину обводки значков, но не оформление метки. Для типизированных значков требуется GPU IconBackend, как и для Renderer.DrawIcon.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButton`, указав любое из приведённых выше имён.
