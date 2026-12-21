---
title: "Группа кнопок"
description: "Группа кнопок объединяет связанные кнопки в один сегментированный элемент управления с необязательными разделителями и текстовыми метками между ними."
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="Объединённый ряд из трёх вторичных кнопок «Список», «Сетка» и «Доска» с тонкими разделителями; вторая объединённая группа с меткой «Масштаб» и двумя кнопками, содержащими только значки; и строка «Выберите макет»" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="Объединённый ряд из трёх вторичных кнопок «Список», «Сетка» и «Доска» с тонкими разделителями; вторая объединённая группа с меткой «Масштаб» и двумя кнопками, содержащими только значки; и строка «Выберите макет»" width="322" height="214">
</figure>

## Пример

Этот код создаёт изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой элемент.

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup объединяет связанные кнопки в один элемент управления: дочерние элементы используют общие границы, а скругляются только внешние углы группы. Каждая кнопка остаётся отдельной позицией табуляции со своими событиями. Дочерними элементами могут быть кнопки, переключатели, метки NewButtonGroupText и линии NewButtonGroupSeparator; вложенная группа сохраняет собственное объединение элементов. Параметр Vertical располагает их вертикально.

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions объединяет углы и границы непосредственных дочерних элементов. Вложенные группы отделяются отступом в восемь пикселей и сохраняют собственное объединение дочерних элементов. Кнопки остаются отдельными позициями табуляции с обычными событиями щелчка и клавиатуры.

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator — это тонкая линия между кнопками группы, предназначенная для разделения кнопок, вариант оформления которых не имеет собственной границы.

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

По умолчанию ButtonGroupSeparatorOptions создаёт вертикальный разделитель независимо от ориентации группы. Для разделителя в вертикальной группе задайте Horizontal.

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText — это метка внутри группы кнопок, например единица измерения или подпись к расположенным рядом кнопкам.

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup`, указав любое из приведённых выше имён.
