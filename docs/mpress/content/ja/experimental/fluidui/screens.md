---
title: "画面とナビゲーション"
description: "1つの FluidUI ウィンドウに複数の画面を配置し、サイドバー、戻る／進む操作、画面ごとの状態保持を実現します。"
slug: "experimental/fluidui/screens"
sourcePath: "experimental/fluidui/screens.md"
---

複数の画面を持つ FluidUI アプリケーションでも、ウィンドウを複数用意する必要はありません。`fluidui.Pages`
が画面を保持して一度に1つずつ表示し、`fluidui.Nav` が表示する画面を指定します。

## Pages と Nav

```go
nav := fluidui.NewNav("home")

fluidui.Pages(nav).
	Page("home", fluidui.Text("Welcome back.")).
	Page("settings", fluidui.Input().Placeholder("Your name"))
```

- `NewNav("home")` は、`"home"` という名前のページから開始します。この名前は要素 ID ではありません。
  `Page` の第1引数と一致します。
- `Page` は、名前と表示内容の順に指定して画面を追加します。
- どのページにも一致しない名前はエラーとして報告され、画面はそのまま変わりません。

## 画面へ移動する

ハンドラーまたはアクションから、ページ名を指定して `Set` を呼び出します。

```go
fluidui.Button("Settings").OnClick(func() { nav.Set("settings") })
```

`Nav` は、Web ブラウザーと同じように履歴を保持します。`Back` と `Forward` で履歴内を移動し、
`CanBack` と `CanForward` で移動可能かどうかを確認できます。現在表示しているページを
再度設定しても、履歴には何も追加されません。

`CanBack` は `bool` を返すメソッドです。移動先がないときにボタンを無効にするには、
`fluidui.Computed` を使って、`Nav` に追従する値へ変換します。

```go
canBack := fluidui.Computed(nav, func(string) bool { return nav.CanBack() })

fluidui.Button("Back").OnClick(nav.Back).BindEnabled(canBack)
```

## サイドバーまたはタブ

`Nav` は文字列を保持するため、文字列を選択するウィジェットから操作できます。`BindValue` を使って
サイドバーをバインドし、各項目にページ名を指定します。

```go
fluidui.NewSidebar(fluidui.SidebarOptions{
	Items: []fluidui.SidebarItem{
		{Value: "home", Text: "Home"},
		{Value: "settings", Text: "Settings"},
	},
	Active: "home",
}).BindValue(nav)
```

バインディングは双方向です。項目を選択するとページが変わり、`nav.Back` によって
ハイライトが移動します。

タブの場合、`fluidui.Tabs` 自体が画面を保持するため、`Pages` は必要ありません。

```go
fluidui.Tabs().
	Tab("home", "Home", fluidui.Text("Welcome back.")).
	Tab("settings", "Settings", fluidui.Input().Placeholder("Your name")).
	BindValue(nav)
```

## 画面に保持されるもの

`Pages` はウィンドウが開くときにすべての画面を構築し、現在表示していない画面を非表示にします。そのため、
ユーザーが入力した内容、選択した内容、スクロール位置は戻ったときにもそのまま残り、フォーカスも
元の位置に戻ります。保存や復元は必要ありません。

## 画面上部へスクロールして戻す

逆に、画面を開くたびに上部から表示したい場合もあります。各画面に ID を持つ
[スクロール領域](/experimental/fluidui/layout/#scrolling)を用意し、`Nav` を監視して、
ウィンドウの `*fluidui.UI` で `ScrollTo` を呼び出します。

`window.WithView` は、ウィンドウが開くときに `UI` を渡します。

```go
var screen *fluidui.UI

window.Content(content, window.WithView(func(v *window.View) { screen = v.UI }))
```

`Watch` はページを変更した goroutine 上で実行されますが、ウィジェットは UI スレッドに属します。
`Post` は、その UI スレッド上で呼び出しを実行します。

```go
nav.Watch(func(place string) {
	if screen != nil {
		screen.Post(func() { _ = screen.ScrollTo(place+"-scroll", 0, 0) })
	}
})
```

`screen` はウィンドウのウィジェットが構築された後に設定されますが、`Nav` はそれより前に変更される場合があります。
たとえば、`wails3 dev` によって直前に表示していたページへ戻る場合です。そのため、このチェックが必要です。

`ScrollToSmooth` は同じ引数を取り、代わりにイージングを適用してその位置まで移動します。

## プログラム全体

3つの画面、サイドバー、戻るボタン、進むボタンを備えています。各画面は上部から表示されます。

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

`Nav` は、ウィンドウごとに一度実行される `content` の内部で作成されるため、各ウィンドウが
独自の履歴を持ちます。`screen` は、1つのウィンドウの `UI` を保持します。複数のウィンドウを開く場合は、それぞれに1つずつ保持してください。

ある画面のカードが次の画面のヘッダーへ拡大するようなアニメーション付きで画面間を移動する方法については、
[画面間の移動](/experimental/fluidui/motion/scenes/)を参照してください。コードの作業中も
現在の画面を維持する方法については、
[再ビルド後も状態を保持する](/experimental/fluidui/rebuild-state/)を参照してください。

次へ：[独自のコンポーネント](/experimental/fluidui/components-in-go/)
