---
title: "Строка меню"
description: "Строка меню — это ряд меню в верхней части приложения: «Файл», «Правка», «Вид». Каждое из них открывает меню действий; когда одно меню открыто, остальные открываются при наведении указателя или переходе к ним клавишами со стрелками."
slug: "experimental/fluidui/reference/components/menubar"
sourcePath: "experimental/fluidui/reference/components/menubar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/menubar-dark.webp?theme=dark" alt="Над строкой меню с пунктами «Файл», «Правка» и «Вид» отображается строка «Последнее действие: нет»; под строкой меню открыто меню «Файл» с пунктами «Новое окно», «Открыть», разделителем и пунктом «Выход», для каждого из которых указано сочетание клавиш" width="645" height="320">
<img src="/assets/fluidui/reference/menubar-light.webp?theme=light" alt="Над строкой меню с пунктами «Файл», «Правка» и «Вид» отображается строка «Последнее действие: нет»; под строкой меню открыто меню «Файл» с пунктами «Новое окно», «Открыть», разделителем и пунктом «Выход», для каждого из которых указано сочетание клавиш" width="645" height="320">
</figure>

## Пример

Этот код сформировал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func menubarExample() fluidui.Element {
	status := fluidui.NewText("Last action: none", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		status,
		fluidui.NewMenubar(fluidui.MenubarOptions{
			Menus: []fluidui.MenubarMenu{
				{ID: "file", Label: "File", Items: []fluidui.SelectOption{
					{Value: "new", Label: "New window", Shortcut: "Ctrl+N"},
					{Value: "open", Label: "Open...", Shortcut: "Ctrl+O"},
					{Value: "sep", Kind: fluidui.MenuSeparator},
					{Value: "quit", Label: "Quit", Shortcut: "Ctrl+Q"}}},
				{ID: "edit", Label: "Edit", Items: []fluidui.SelectOption{
					{Value: "undo", Label: "Undo", Shortcut: "Ctrl+Z"}, {Value: "redo", Label: "Redo", Shortcut: "Ctrl+Shift+Z"}}},
				{ID: "view", Label: "View", Items: []fluidui.SelectOption{
					{Value: "sidebar", Label: "Sidebar", Kind: fluidui.MenuCheckbox, Checked: true}, {Value: "zoom", Label: "Zoom in"}}},
			},
			OnAction: func(value string) { status.Widget.Text = "Last action: " + value },
		}).ID("bar"))
}
```

## API

### NewMenubar

```go
func NewMenubar(options MenubarOptions) Element
```

NewMenubar — это строка меню приложения. Значение Options.ID заменяется значением id. Используйте Into, чтобы получить доступ к соответствующему \*Menubar.

### MenubarOptions

```go
type MenubarOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Menus      []MenubarMenu
	OnAction   func(string)
	OnChange   func(MenuChange)
}
```

### MenubarMenu

```go
type MenubarMenu struct {
	ID, Label string
	Disabled  bool
	Items     []SelectOption
}
```

### Menubar

```go
type Menubar struct {
	// contains filtered or unexported fields
}
```

#### Методы

```go
func (m *Menubar) Root() *Widget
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

SelectOption позволяет отделить значение, передаваемое в Go, от отображаемой метки.

### UI.AddMenubar

```go
func (ui *UI) AddMenubar(options MenubarOptions) (*Menubar, error)
```

### UI.OpenMenu

```go
func (ui *UI) OpenMenu(id string) error
```

OpenMenu открывает раскрывающееся меню. Его элементы используют общую с Select обработку клавиатуры, колеса мыши и столкновений; элементы действий генерируют событие Click, передавая строку своего значения.

Чтобы просмотреть этот API в терминале, выполните команду `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMenubar`, указав любое из приведённых выше имён.
