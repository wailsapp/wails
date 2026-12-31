---
title: "Раскрывающееся меню"
description: "Раскрывающееся меню — это кнопка, которая открывает список действий. Его пункты могут содержать сочетания клавиш, разделители, флажки и подменю; управление меню с клавиатуры работает так же, как в нативном меню."
slug: "experimental/fluidui/reference/components/dropdown-menu"
sourcePath: "experimental/fluidui/reference/components/dropdown-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dropdown-menu-dark.webp?theme=dark" alt="Открытое меню под кнопкой «Моя учётная запись»: пункт «Профиль» с сочетанием клавиш, пункт «Оплата», разделитель, отмеченный пункт «Компактный вид» и пункт «Справка» со стрелкой подменю" width="281" height="316">
<img src="/assets/fluidui/reference/dropdown-menu-light.webp?theme=light" alt="Открытое меню под кнопкой «Моя учётная запись»: пункт «Профиль» с сочетанием клавиш, пункт «Оплата», разделитель, отмеченный пункт «Компактный вид» и пункт «Справка» со стрелкой подменю" width="281" height="316">
</figure>

## Пример

Этот код сформировал изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой объект.

```go
func dropdownMenuExample() fluidui.Element {
	status := fluidui.NewText("Choose an action", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDropdownMenu("My account", fluidui.DropdownMenuProps{
			Variant: fluidui.Outline,
			Options: []fluidui.SelectOption{
				{Value: "profile", Label: "Profile", Shortcut: "Ctrl+P"},
				{Value: "billing", Label: "Billing"},
				{Value: "sep", Kind: fluidui.MenuSeparator},
				{Value: "compact", Label: "Compact view", Kind: fluidui.MenuCheckbox, Checked: true},
				{Value: "help", Label: "Help", Children: []fluidui.SelectOption{
					{Value: "docs", Label: "Documentation"}, {Value: "support", Label: "Contact support"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Chose " + value },
		}).ID("account"),
		status)
}
```

## API

### NewDropdownMenu

```go
func NewDropdownMenu(text string, props DropdownMenuProps) Element
```

### DropdownMenuProps

```go
type DropdownMenuProps struct {
	Options  []SelectOption
	Variant  Variant
	Disabled bool
	// PopupAnimation overrides the entrance of this menu.
	PopupAnimation PopupAnimation
	OnAction       func(string)
	OnChange       func(MenuChange)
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

### MenuItemKind

```go
type MenuItemKind string
```

```go
const (
	MenuItem MenuItemKind = ""
	// MenuCheckbox toggles without dismissing the menu. Call UI.CloseSelect in
	// an event callback to dismiss it explicitly.
	MenuCheckbox  MenuItemKind = "checkbox"
	MenuRadio     MenuItemKind = "radio"
	MenuSeparator MenuItemKind = "separator"
	MenuLabel     MenuItemKind = "label"
)
```

### MenuChange

```go
type MenuChange struct {
	Value, Group string
	Checked      bool
}
```

MenuChange определяет пункт раскрывающегося меню с флажком, состояние которого изменилось.

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu открывает раскрывающееся меню. Пункты меню используют общую с Select обработку клавиатуры, колеса мыши и коллизий; пункты действий генерируют событие Click со строкой своего значения.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDropdownMenu`, указав любое из приведённых выше имён.
