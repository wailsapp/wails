---
title: "Навигационное меню"
description: "Навигационное меню — это панель со ссылками уровня сайта, некоторые из которых при наведении указателя или нажатии открывают всплывающую область с более подробным содержимым. Пользователи клавиатуры перемещаются между ссылками и переходят во всплывающую область с помощью клавиш со стрелками."
slug: "experimental/fluidui/reference/components/navigation-menu"
sourcePath: "experimental/fluidui/reference/components/navigation-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark" alt="Панель меню с пунктами «Руководства», «Компоненты» и «Журнал изменений»; под ней открыта всплывающая область пункта «Руководства» с заголовком «Освойте инструментарий» и двумя кнопками без заливки: «Установка» и «Первое приложение»" width="574" height="316">
<img src="/assets/fluidui/reference/navigation-menu-light.webp?theme=light" alt="Панель меню с пунктами «Руководства», «Компоненты» и «Журнал изменений»; под ней открыта всплывающая область пункта «Руководства» с заголовком «Освойте инструментарий» и двумя кнопками без заливки: «Установка» и «Первое приложение»" width="574" height="316">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

```go
func navigationMenuExample() fluidui.Element {
	status := fluidui.NewText("Open a menu", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Height: fluidui.Px(300)},
		fluidui.NewNavigationMenu(fluidui.NavigationMenuOptions{
			Items: []fluidui.NavigationItem{
				// An item with Content opens a popup when it is hovered or pressed.
				{ID: "guides", Label: "Guides", Content: []fluidui.Element{
					fluidui.NewTypography("Learn the toolkit", fluidui.TypographyProps{Style: fluidui.Heading4}),
					fluidui.NewButton("Installation", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "Installation" }}),
					fluidui.NewButton("First app", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "First app" }}),
				}},
				{ID: "components", Label: "Components", Content: []fluidui.Element{
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Search components"})}},
				// An item with OnClick and no Content is a plain link.
				{ID: "changelog", Label: "Changelog", OnClick: func() { status.Widget.Text = "Changelog" }},
			},
		}).ID("site-menu"),
		status)
}
```

## API

### NewNavigationMenu

```go
func NewNavigationMenu(options NavigationMenuOptions) Element
```

NewNavigationMenu — это строка ссылок и панелей. Options.ID заменяется значением id. Используйте Into, чтобы получить доступ к его \*NavigationMenu.

### NavigationMenuOptions

```go
type NavigationMenuOptions struct {
	ID, Parent   string
	Bounds       Rect
	Flex         *FlexStyle
	Items        []NavigationItem
	ContentWidth float64
}
```

### NavigationItem

```go
type NavigationItem struct {
	ID, Label string
	// Choice is copied to the trigger, for a host reading it from the Click event.
	Choice   string
	Disabled bool
	Content  []Element
	OnClick  func()
}
```

### UI.AddNavigationMenu

```go
func (ui *UI) AddNavigationMenu(options NavigationMenuOptions) (*NavigationMenu, error)
```

### NavigationMenu

```go
type NavigationMenu struct {
	// contains filtered or unexported fields
}
```

#### Методы

```go
func (n *NavigationMenu) Root() *Widget
```


Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNavigationMenu`, указав любое из приведённых выше имён.
