---
title: "Команда"
description: "Палитра команд — это поле поиска по списку действий. При вводе текста список фильтруется, клавиши со стрелками перемещают выбор по нему, а Enter запускает выбранное действие."
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="Палитра команд с полем поиска с текстом «Введите команду или поисковый запрос» и двумя группами действий — «Файл» и «Вид»; для каждого действия указано сочетание клавиш" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="Палитра команд с полем поиска с текстом «Введите команду или поисковый запрос» и двумя группами действий — «Файл» и «Вид»; для каждого действия указано сочетание клавиш" width="644" height="567">
</figure>

## Пример

Ниже приведён код, который создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions настраивает список действий с возможностью поиска. Созданный для него дочерний элемент InputKind с идентификатором ID+"::input" получает фокус клавиатуры и поддерживает стандартные API редактирования текста и работы с буфером обмена. Selected содержит идентификатор элемента. Значения Query и Selected можно изменять с помощью SetCommandQuery и SetCommandSelected. Filter возвращает положительную оценку при совпадении (результаты с более высокой оценкой отображаются первыми); при значении nil используется стандартный алгоритм нечёткого поиска cmdk. DisableFiltering отображает все элементы в порядке объявления.

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem представляет действие в меню команд. Значение ID должно быть уникальным в пределах меню. По умолчанию Value принимает значение Text; Keywords содержит дополнительные псевдонимы для поиска. Group содержит идентификатор CommandGroup или остаётся пустым для действия вне группы. Shortcut — это визуальная подсказка, а не автоматически зарегистрированное глобальное сочетание клавиш.

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup задаёт заголовок и необязательный разделитель перед группой. При пустом поисковом запросе группы сохраняют порядок объявления, а во время фильтрации ранжируются по элементу с наилучшим совпадением. Во время фильтрации разделители скрыты.

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

CommandSelection отправляется вместе с Commit при нажатии Enter или после завершённого щелчка по элементу. Простое перемещение активного результата или редактирование поискового запроса не вызывает действия.

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

CommandState отправляется вместе с Change при изменении поискового запроса или активного результата. VisibleIDs содержит копию списка идентификаторов в порядке отображения; отключённые результаты остаются видимыми.

Чтобы прочитать описание этого API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand`, указав любое из приведённых выше имён.
