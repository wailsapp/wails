---
title: "Экраны и навигация"
description: "Несколько экранов в одном окне FluidUI с боковой панелью, переходами назад и вперёд и сохранением состояния каждого экрана."
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

Приложению FluidUI с несколькими экранами не требуется несколько окон. `fluidui.Pages`
содержит экраны и показывает их по одному, а `fluidui.Nav` определяет, какой именно экран показывать.

## Pages и Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")` начинает работу со страницы под названием `"home"`. Это название — не идентификатор элемента. Оно
  соответствует первому аргументу `Page`.
- `Page` добавляет экран: сначала его название, затем содержимое.
- Если название не соответствует ни одной странице, сообщается об ошибке, а экран остаётся без изменений.

## Переход к экрану

Вызовите `Set` с названием страницы из обработчика или действия:

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

`Nav` хранит историю, как веб-браузер. `Back` и `Forward` перемещаются по ней, а
`CanBack` и `CanForward` показывают, приведёт ли их вызов к какому-либо действию. Повторная установка уже
открытой страницы ничего не добавляет в историю.

`CanBack` — это метод, возвращающий `bool`. Чтобы отключать кнопку, когда переходить
некуда, преобразуйте результат в значение, которое следует за `Nav`, с помощью `fluidui.Computed`:

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## Боковая панель или вкладки

`Nav` хранит строку, поэтому им может управлять виджет выбора строки. Привяжите к нему боковую панель
с помощью `BindValue` и присвойте каждому элементу название страницы:

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

Привязка работает в обе стороны: выбор элемента меняет страницу, а `nav.Back` перемещает
выделение.

При использовании вкладок `fluidui.Tabs` сам содержит экраны, поэтому `Pages` ему не требуется:

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## Что сохраняет экран

`Pages` создаёт все экраны при открытии окна и скрывает неактивные. Поэтому
введённые данные, выбранные значения и положение прокрутки сохраняются после возвращения на экран, а фокус
возвращается в прежнее место. Ничего сохранять или восстанавливать не нужно.

## Прокрутка обратно к началу

Иногда требуется обратное: при каждом переходе экран должен открываться с начала. Добавьте на каждый
экран [область прокрутки](/experimental/fluidui/layout/#scrolling) с идентификатором, отслеживайте `Nav`
и вызывайте `ScrollTo` у `*fluidui.UI` окна.

`window.WithView` предоставляет `UI` при открытии окна:

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch` выполняется в той горутине, которая изменила страницу, а виджеты принадлежат потоку пользовательского интерфейса.
`Post` выполняет вызов в этом потоке:

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

`screen` задаётся после создания виджетов окна, но `Nav` может измениться раньше,
например когда `wails3 dev` возвращает вас на ранее открытую страницу. Поэтому и нужна эта проверка.

`ScrollToSmooth` принимает те же аргументы, но вместо мгновенного перехода плавно прокручивает к указанному месту.

## Программа целиком

Три экрана, боковая панель и кнопки перехода назад и вперёд. Каждый экран открывается с начала:

<!-- compile: screens -->
```go
package main

import (
	"fmt"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// The names of the pages. A scroll area's ID is its page's name and "-scroll".
const (
	homePage     = "home"
	booksPage    = "books"
	settingsPage = "settings"
)

// screen is the window's UI, which ScrollTo is called on.
var screen *fluidui.UI

// page is one screen: a title over its content, in a scroll area of its own.
func page(name, title string, children ...fluidui.Element) fluidui.Element {
	body := append([]fluidui.Element{fluidui.Text(title).FontSize(24).Weight(600)}, children...)
	return fluidui.ScrollArea(
		fluidui.FlexColumn(body...).Gap(12).Padding(24).Fluid(),
	).ID(name + "-scroll").Fill()
}

func content() fluidui.Element {
	nav := fluidui.NewNav(homePage)
	nav.Watch(func(place string) {
		if screen != nil { // not yet set while the window is being built
			screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
		}
	})
	canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })
	canForward := fluidui.Computed(nav, func(string) bool { return nav.CanForward() })

	var books []fluidui.Element
	for i := range 30 {
		books = append(books, fluidui.Text(fmt.Sprintf("Book %d", i+1)))
	}

	home := page(homePage, "Home",
		fluidui.Text("Welcome back."),
		fluidui.Button("Browse books").OnClick(func() { nav.Set(booksPage) }),
	)
	library := page(booksPage, "Books", books...)
	settings := page(settingsPage, "Settings",
		fluidui.Input().Placeholder("Your name").Fluid(),
	)

	return fluidui.FlexRow(
		fluidui.NewSidebar(fluidui.SidebarOptions{
			Items: []fluidui.SidebarItem{
				{Value: homePage, Text: "Home"},
				{Value: booksPage, Text: "Books"},
				{Value: settingsPage, Text: "Settings"},
			},
			Active: homePage,
		}).BindValue(nav),
		fluidui.FlexColumn(
			fluidui.FlexRow(
				fluidui.Button("Back").Variant(fluidui.Outline).OnClick(nav.Back).BindEnabled(canBack),
				fluidui.Button("Forward").Variant(fluidui.Outline).OnClick(nav.Forward).BindEnabled(canForward),
			).Gap(8).Padding(12),
			fluidui.Pages(nav).
				Page(homePage, home).
				Page(booksPage, library).
				Page(settingsPage, settings),
		).Grow(1),
	)
}

func main() {
	app := application.New(application.Options{
		Name: "Screens",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Screens", Width: 800, Height: 500,
		Content: window.Content(content, window.WithView(func(v *window.View) { screen = v.UI })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`Nav` создаётся внутри `content`, который выполняется один раз для каждого окна, поэтому у каждого окна есть
собственная история. `screen` хранит `UI` одного окна: если открыто несколько окон, храните отдельный экземпляр для каждого.

Чтобы переходить между экранами с анимацией, при которой карточка на одном экране увеличивается и превращается в заголовок
на следующем, см. [Переход между экранами](/experimental/fluidui/motion/scenes/). Чтобы сохранять
текущий экран во время работы над кодом, см.
[Сохранение состояния при повторной сборке](/experimental/fluidui/rebuild-state/).

Далее: [Собственные компоненты](/experimental/fluidui/components-in-go/).
