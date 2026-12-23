---
title: "屏幕与导航"
description: "在一个 FluidUI 窗口中使用多个屏幕，并提供侧边栏、后退和前进功能，同时保留每个屏幕的状态。"
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

包含多个屏幕的 FluidUI 应用程序不需要多个窗口。`fluidui.Pages`
容纳这些屏幕并一次显示一个，`fluidui.Nav`则指明要显示哪一个。

## 页面与 Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")`从名为`"home"`的页面开始。该名称不是元素 ID，
而是与`Page`的第一个实参相匹配。
- `Page`添加一个屏幕：先指定名称，再指定其显示内容。
- 如果名称与任何页面都不匹配，系统会报告错误，并且屏幕保持原样。

## 转到屏幕

在处理程序或操作中，以页面名称为参数调用`Set`：

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

`Nav`会像 Web 浏览器一样保留历史记录。`Back`和`Forward`用于在历史记录中前后移动，
`CanBack`和`CanForward`则表示相应操作是否会产生效果。再次设置当前所在的页面不会向历史记录添加任何内容。

`CanBack`是一个返回`bool`的方法。若要在无处可去时禁用按钮，请使用`fluidui.Computed`将其转换为跟随`Nav`的值：

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## 侧边栏或标签页

`Nav`保存一个字符串，因此能够选择字符串的微件可以驱动它。使用`BindValue`将侧边栏绑定到它，
并将每一项设为相应页面的名称：

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

该绑定是双向的：选择某一项会切换页面，而`nav.Back`会移动高亮项。

对于标签页，`fluidui.Tabs`本身容纳这些屏幕，因此不需要`Pages`：

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## 屏幕会保留什么

窗口打开时，`Pages`会构建每个屏幕，并隐藏当前未显示的屏幕。因此，用户输入的内容、所做的选择或滚动到的位置在返回时仍会保留，焦点也会回到原来的位置。无需保存或恢复任何内容。

## 滚动回顶部

有时你需要相反的行为，希望屏幕每次都从顶部开始。为每个屏幕提供一个带 ID 的[滚动区域](/experimental/fluidui/layout/#scrolling)，监听`Nav`，
并对窗口的`*fluidui.UI`调用`ScrollTo`。

窗口打开时，`window.WithView`会向你提供`UI`：

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch`会在更改页面的 goroutine 上运行，而微件属于 UI 线程。
`Post`会在 UI 线程上运行该调用：

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

窗口的微件构建完成后才会设置`screen`，但`Nav`可能在此之前发生变化，
例如`wails3 dev`将你带回先前所在的页面时。因此需要进行这项检查。

`ScrollToSmooth`接受相同的参数，但会改为以缓动方式滚动到该位置。

## 完整程序

三个屏幕、一个侧边栏，以及后退和前进按钮。每个屏幕都会从顶部开始：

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

`Nav`在`content`内部创建，而后者会为每个窗口运行一次，因此每个窗口都有自己的历史记录。`screen`保存一个窗口的`UI`：如果打开多个窗口，请为每个窗口分别保存一个。

若要使用动画在屏幕之间切换，让一个屏幕上的卡片放大并变成下一个屏幕上的标题，请参阅[在屏幕之间切换](/experimental/fluidui/motion/scenes/)。若要在修改代码时保留当前屏幕，请参阅
[跨重新构建保留状态](/experimental/fluidui/rebuild-state/)。

下一篇：[自定义组件](/experimental/fluidui/components-in-go/)。
