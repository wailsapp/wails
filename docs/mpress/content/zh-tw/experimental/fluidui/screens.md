---
title: "畫面與導覽"
description: "在單一 FluidUI 視窗中顯示多個畫面，搭配側邊欄、上一頁與下一頁功能，並保留各畫面的狀態。"
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

包含多個畫面的 FluidUI 應用程式不需要使用多個視窗。`fluidui.Pages`
會容納這些畫面，並一次顯示一個；`fluidui.Nav`則指出要顯示哪一個。

## Pages 與 Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")`會從名為`"home"`的頁面開始。這個名稱不是元素 ID，而是
  與`Page`的第一個引數相符。
- `Page`會新增一個畫面：先指定其名稱，再指定其顯示內容。
- 若名稱與任何頁面都不相符，系統會回報錯誤，且畫面維持原狀。

## 前往畫面

在處理常式或動作中，以頁面名稱呼叫`Set`：

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

`Nav`會像網頁瀏覽器一樣保留歷程記錄。`Back`與`Forward`可在歷程記錄中移動，而
`CanBack`與`CanForward`則指出這些操作是否會產生作用。將頁面設為目前已顯示的頁面，
不會在歷程記錄中新增項目。

`CanBack`是會傳回`bool`的方法。若要在無處可前往時停用按鈕，請使用`fluidui.Computed`
將它轉換成會隨`Nav`變化的值：

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## 側邊欄或分頁

`Nav`會保存字串，因此可由選擇字串的元件來控制。使用`BindValue`將側邊欄繫結至它，
並將各項目的值設為頁面名稱：

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

此繫結是雙向的：選擇項目會切換頁面，而`nav.Back`則會移動
醒目提示。

若使用分頁，`fluidui.Tabs`本身會容納畫面，因此不需要`Pages`：

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## 畫面會保留哪些內容

視窗開啟時，`Pages`會建構所有畫面，並隱藏目前未顯示的畫面。因此，
使用者輸入、選擇或捲動到的內容，在返回時仍會保留，焦點也會回到原處。
不需要儲存或還原任何內容。

## 捲動回頂端

有時你會需要相反的行為，讓畫面每次都從頂端開始。請為每個畫面提供一個具有 ID 的
[捲動區域](/experimental/fluidui/layout/#scrolling)、監看`Nav`，
並對視窗的`*fluidui.UI`呼叫`ScrollTo`。

視窗開啟時，`window.WithView`會提供`UI`：

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch`會在變更頁面的 goroutine 上執行，而元件屬於 UI 執行緒。
`Post`會在 UI 執行緒上執行此呼叫：

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

視窗的元件建構完成後才會設定`screen`，但`Nav`可能在此之前變更，
例如`wails3 dev`讓你回到先前所在的頁面時。因此需要進行此檢查。

`ScrollToSmooth`接受相同的引數，但會改以平滑動畫捲動到該處。

## 完整程式

三個畫面、一個側邊欄，以及上一頁與下一頁按鈕。每個畫面都從頂端開始：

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

`Nav`是在`content`內建立的，而後者會針對每個視窗執行一次，因此每個視窗都有自己的
歷程記錄。`screen`保存單一視窗的`UI`：若開啟多個視窗，請為每個視窗各保存一個。

若要使用動畫在畫面之間切換，讓某個畫面上的卡片放大成下一個畫面的標題，請參閱
[在畫面之間切換](/experimental/fluidui/motion/scenes/)。若要在修改程式碼時保留目前畫面，請參閱
[在重新建構後保留狀態](/experimental/fluidui/rebuild-state/)。

下一步：[自訂元件](/experimental/fluidui/components-in-go/)。
