---
title: "Контекстное меню"
description: "Контекстное меню открывается в месте щелчка правой кнопкой мыши или при нажатии Shift+F10 на клавиатуре и содержит действия для объекта под указателем. Оно принимает те же параметры, что и раскрывающееся меню."
slug: "experimental/fluidui/reference/components/context-menu"
sourcePath: "experimental/fluidui/reference/components/context-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/context-menu-dark.webp?theme=dark" alt="Строка файла с именем Quarterly report.pdf и открытым рядом меню, в котором перечислены пункты «Открыть», «Переименовать», разделитель и выделенный красным пункт «Переместить в корзину»" width="639" height="260">
<img src="/assets/fluidui/reference/context-menu-light.webp?theme=light" alt="Строка файла с именем Quarterly report.pdf и открытым рядом меню, в котором перечислены пункты «Открыть», «Переименовать», разделитель и выделенный красным пункт «Переместить в корзину»" width="639" height="260">
</figure>

## Пример

Этот код создал показанное выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func contextMenuExample() fluidui.Element {
	status := fluidui.NewText("Right-click the file", fluidui.TextProps{})
	file := fluidui.NewContextMenu(fluidui.ContextMenuProps{
		Options: []fluidui.SelectOption{
			{Value: "open", Label: "Open", Shortcut: "Enter"},
			{Value: "rename", Label: "Rename", Shortcut: "F2"},
			{Value: "sep", Kind: fluidui.MenuSeparator},
			{Value: "delete", Label: "Move to trash", Variant: fluidui.Destructive},
		},
		OnAction: func(value string) { status.Widget.Text = "Chose " + value },
	}, fluidui.NewItem("Quarterly report.pdf", fluidui.ItemProps{Description: "2.4 MB, edited yesterday", Variant: fluidui.Outline})).ID("file").
		WithWidth(fluidui.Px(320))
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart}, file, status)
}
```

## API

### NewContextMenu

```go
func NewContextMenu(props ContextMenuProps, children ...Element) Element
```

### ContextMenuProps

```go
type ContextMenuProps = DropdownMenuProps
```

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption отделяет значение, передаваемое в Go, от отображаемой метки.

### UI.OpenContextMenu

```go
func (ui *UI) OpenContextMenu(id string, x, y float64) error
```

OpenContextMenu открывает меню в указанной точке области просмотра, заданной в логических пикселях. Меню по возможности располагается справа от этой точки, а при необходимости переносится на другую сторону или сдвигается, чтобы оставаться в пределах области просмотра.

Чтобы просмотреть документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewContextMenu`, указав любое из приведённых выше имён.
