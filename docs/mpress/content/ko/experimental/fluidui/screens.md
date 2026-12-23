---
title: "화면과 탐색"
description: "하나의 FluidUI 창에서 여러 화면을 사용하고, 사이드바와 뒤로 및 앞으로 기능을 제공하며, 각 화면의 상태를 유지합니다."
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

여러 화면이 있는 FluidUI 애플리케이션에 여러 창이 필요한 것은 아닙니다. `fluidui.Pages`은
화면을 담아 한 번에 하나씩 표시하며, `fluidui.Nav`은 어느 화면을 표시할지 지정합니다.

## 페이지와 Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")`은 `"home"`이라는 페이지에서 시작합니다. 이 이름은 요소 ID가 아닙니다.
  `Page`의 첫 번째 인수와 일치합니다.
- `Page`은 화면을 추가하며, 먼저 이름을 받고 그다음 표시할 내용을 받습니다.
- 어떤 페이지와도 일치하지 않는 이름은 오류로 보고되며, 화면은 이전 상태로 유지됩니다.

## 화면으로 이동하기

핸들러나 액션에서 페이지 이름을 인수로 `Set`을 호출하세요.

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

`Nav`은 웹 브라우저처럼 방문 기록을 유지합니다. `Back`과 `Forward`는 이 기록을 따라 이동하고,
`CanBack`과 `CanForward`는 해당 이동이 가능한지를 나타냅니다. 이미 열려 있는 페이지를
다시 설정해도 기록에는 아무것도 추가되지 않습니다.

`CanBack`은 `bool`을 반환하는 메서드입니다. 이동할 곳이 없을 때 버튼을 비활성화하려면
`fluidui.Computed`을 사용해 이를 `Nav`을 따르는 값으로 변환하세요.

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## 사이드바 또는 탭

`Nav`은 문자열을 보관하므로, 문자열을 선택하는 위젯으로 이를 제어할 수 있습니다. `BindValue`을 사용해
사이드바를 바인딩하고 각 항목에 페이지 이름을 지정하세요.

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

바인딩은 양방향으로 작동합니다. 항목을 선택하면 페이지가 바뀌고, `nav.Back`이
강조 표시를 이동합니다.

탭에서는 `fluidui.Tabs`이 화면을 직접 담으므로 `Pages`이 필요하지 않습니다.

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## 화면에 유지되는 항목

`Pages`은 창이 열릴 때 모든 화면을 만들고 현재 화면이 아닌 화면은 숨깁니다. 따라서
사용자가 입력하거나 선택한 내용과 스크롤 위치는 다시 돌아와도 그대로 남아 있으며, 포커스도
이전 위치로 돌아갑니다. 저장하거나 복원할 것은 없습니다.

## 맨 위로 다시 스크롤하기

반대로 화면을 열 때마다 맨 위에서 시작해야 할 때도 있습니다. 각 화면에 ID가 있는
[스크롤 영역](/experimental/fluidui/layout/#scrolling)을 지정하고 `Nav`을 관찰한 다음,
창의 `*fluidui.UI`에서 `ScrollTo`을 호출하세요.

`window.WithView`은 창이 열릴 때 `UI`을 제공합니다.

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch`은 페이지를 변경한 고루틴에서 실행되지만, 위젯은 UI 스레드에 속합니다.
`Post`은 해당 스레드에서 호출을 실행합니다.

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

`screen`은 창의 위젯이 만들어진 후에 설정되지만, `Nav`은 그전에 변경될 수 있습니다.
예를 들어 `wails3 dev`이 이전에 열었던 페이지로 돌아가게 할 때 그렇습니다. 따라서 이 검사가 필요합니다.

`ScrollToSmooth`은 같은 인수를 받으며, 해당 위치로 부드럽게 스크롤합니다.

## 전체 프로그램

화면 세 개, 사이드바 하나, 뒤로 및 앞으로 버튼이 있습니다. 각 화면은 맨 위에서 시작합니다.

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

`Nav`은 각 창마다 한 번씩 실행되는 `content` 내부에서 만들어지므로, 각 창에는
자체 방문 기록이 있습니다. `screen`은 한 창의 `UI`을 보관합니다. 창을 두 개 이상 열면 창마다 하나씩 보관하세요.

한 화면의 카드가 다음 화면의 헤더로 커지는 애니메이션을 사용해 화면 사이를 이동하려면
[화면 사이 이동하기](/experimental/fluidui/motion/scenes/)를 참조하세요. 코드를 작업하는 동안
현재 화면을 유지하려면 [재빌드 후에도 상태 유지하기](/experimental/fluidui/rebuild-state/)를 참조하세요.

다음: [나만의 컴포넌트](/experimental/fluidui/components-in-go/).
