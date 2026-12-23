---
title: "Выбор"
description: "Элемент выбора показывает выбранный вариант на кнопке и выводит список вариантов во всплывающем окне. Поддерживает группы, значки и поиск с клавиатуры."
slug: "experimental/fluidui/reference/components/select"
sourcePath: "experimental/fluidui/reference/components/select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/select-dark.webp?theme=dark" alt="Элемент выбора со значением «Банан» и открытым под ним всплывающим окном, в котором перечислены «Яблоко», «Банан» (отмечен), «Вишня» и «Виноград»" width="436" height="312">
<img src="/assets/fluidui/reference/select-light.webp?theme=light" alt="Элемент выбора со значением «Банан» и открытым под ним всплывающим окном, в котором перечислены «Яблоко», «Банан» (отмечен), «Вишня» и «Виноград»" width="436" height="312">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func selectExample() fluidui.Element {
	status := fluidui.NewText("Pick a fruit", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewSelect(fluidui.SelectProps{
			Placeholder: "Select a fruit",
			Value:       "banana",
			Options: []fluidui.SelectOption{
				{Value: "apple", Label: "Apple"},
				{Value: "banana", Label: "Banana"},
				{Value: "cherry", Label: "Cherry"},
				{Value: "grape", Label: "Grape"},
			},
			OnChange: func(fruit string) { status.Widget.Text = "You picked " + fruit },
		}).ID("fruit"),
		status)
}
```

## API

### NewSelect

```go
func NewSelect(props SelectProps) Element
```

### SelectProps

```go
type SelectProps struct {
	Value, Placeholder string
	Options            []SelectOption
	Disabled, Invalid  bool
	// PopupAnimation overrides the entrance of this select's menu.
	PopupAnimation PopupAnimation
	OnChange       func(string)
}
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

### UI.OpenSelect

```go
func (ui *UI) OpenSelect(id string) error
```

OpenSelect открывает список активного элемента выбора. PopupBounds позволяет переопределить его стандартное расположение под элементом, открывающим список; варианты отображаются строками высотой 32 пикселей.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSelect`, указав любое из приведённых выше имён.
