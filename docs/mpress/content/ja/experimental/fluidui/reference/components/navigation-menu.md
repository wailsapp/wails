---
title: "ナビゲーションメニュー"
description: "ナビゲーションメニューは、サイト全体を対象とするリンクのバーです。一部のリンクでは、ホバーまたは押下すると、より詳しいコンテンツを含むポップアップが開きます。キーボードユーザーは、矢印キーを使用してリンク間を移動し、ポップアップ内に入ります。"
slug: "experimental/fluidui/reference/components/navigation-menu"
sourcePath: "experimental/fluidui/reference/components/navigation-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark" alt="「ガイド」、「コンポーネント」、「変更履歴」を含むメニューバー。その下には「ガイド」のポップアップが開いており、「ツールキットを学ぶ」という見出しと、「インストール」と「最初のアプリ」という2つのゴーストボタンが表示されている" width="574" height="316">
<img src="/assets/fluidui/reference/navigation-menu-light.webp?theme=light" alt="「ガイド」、「コンポーネント」、「変更履歴」を含むメニューバー。その下には「ガイド」のポップアップが開いており、「ツールキットを学ぶ」という見出しと、「インストール」と「最初のアプリ」という2つのゴーストボタンが表示されている" width="574" height="316">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返すため、ウィンドウツリーがそれを受け付ける任意の場所に配置できます。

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

NewNavigationMenu は、リンクとパネルを横一列に並べたものです。Options.ID は id に置き換えられます。対応する \*NavigationMenu にアクセスするには、Into を使用します。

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

#### メソッド

```go
func (n *NavigationMenu) Root() *Widget
```


この API をターミナルで読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNavigationMenu` を実行します。
