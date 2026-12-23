---
title: "Боковая панель"
description: "Боковая панель — это основная навигация приложения: список разделов с необязательными верхним и нижним блоками. Она сворачивается до значков, а в узком окне перемещается на выдвижную панель."
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="Высокая боковая панель с заголовком Acme и пунктами «Входящие», «Проекты», «Календарь» и «Настройки»; активен пункт «Входящие», в нижнем блоке указано «Выполнен вход: Alex», а рядом находится строка текста с предложением выбрать раздел" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="Высокая боковая панель с заголовком Acme и пунктами «Входящие», «Проекты», «Календарь» и «Настройки»; активен пункт «Входящие», в нижнем блоке указано «Выполнен вход: Alex», а рядом находится строка текста с предложением выбрать раздел" width="587" height="475">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func sidebarExample() fluidui.Element {
	status := fluidui.NewText("Pick a destination", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16},
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Flex: &fluidui.FlexStyle{Height: fluidui.Px(300)},
			Header: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewTypography("Acme", fluidui.TypographyProps{Style: fluidui.Heading4}))},
			Items: []fluidui.SidebarItem{
				{Value: "inbox", Text: "Inbox"},
				{Value: "projects", Text: "Projects"},
				{Value: "calendar", Text: "Calendar"},
				{Value: "settings", Text: "Settings"},
			},
			Footer: []fluidui.Element{fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.AllEdges(12)},
				fluidui.NewText("Signed in as Alex", fluidui.TextProps{Size: 12}))},
			Active: "inbox",
			// Below this window width the sidebar collapses; the default is 768.
			Breakpoint: 320,
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewSidebar

```go
func NewSidebar(options SidebarOptions) Element
```

NewSidebar — сворачиваемая навигационная панель, которая в узких окнах становится выдвижной панелью. Значение Options.ID заменяется значением id. Используйте Into для доступа к её \*Sidebar.

### SidebarOptions

```go
type SidebarOptions struct {
	ID, Parent                        string
	Bounds                            Rect
	Flex                              *FlexStyle
	Items                             []SidebarItem
	Header, Footer                    []Element
	Active                            string
	Collapsed                         bool
	Width, CollapsedWidth, Breakpoint float64
	OnChange                          func(SidebarState)
	OnNavigate                        func(string)
}
```

SidebarOptions формирует единое дерево навигации с необязательными областями верхнего и нижнего блоков. В узкой области просмотра то же сохранённое дерево перемещается на модальную выдвижную панель Sheet; значения полей ввода и выбранные разделы при перемещении сохраняются. По умолчанию Width равен 256, CollapsedWidth — 56, а Breakpoint — 768 логическим пикселям.

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem — раздел навигации. Icon задаёт необязательную короткую метку-глиф, которая отображается в свёрнутом состоянии; если она не задана, используется первая буква Text.

### SidebarState

```go
type SidebarState struct {
	Active                  string
	Collapsed, Mobile, Open bool
}
```

### UI.AddSidebar

```go
func (ui *UI) AddSidebar(options SidebarOptions) (*Sidebar, error)
```

### Sidebar

```go
type Sidebar struct {
	// contains filtered or unexported fields
}
```

#### Методы

```go
func (s *Sidebar) Open() error
```

Open разворачивает боковую панель в настольном интерфейсе; на мобильном устройстве этот метод открывает модальную выдвижную панель и переводит фокус на уже существующие в ней элементы управления.

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive изменяет выбранный пункт, не вызывая функцию обратного вызова навигационного действия.

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle сворачивает боковую панель в настольном интерфейсе либо открывает или закрывает её мобильную выдвижную панель.

Чтобы ознакомиться с этим API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar`, указав любое из приведённых выше имён.
