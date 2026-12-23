---
title: "导航菜单"
description: "导航菜单是一栏站点级链接，其中一些链接在悬停或按下时会打开包含更丰富内容的弹出面板。键盘用户可使用方向键在链接之间移动，并进入弹出面板。"
slug: "experimental/fluidui/reference/components/navigation-menu"
sourcePath: "experimental/fluidui/reference/components/navigation-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark" alt="一个包含“指南”“组件”和“更新日志”的菜单栏；其下方已打开“指南”弹出面板，其中有标题“学习工具包”，以及“安装”和“第一个应用”两个幽灵按钮" width="574" height="316">
<img src="/assets/fluidui/reference/navigation-menu-light.webp?theme=light" alt="一个包含“指南”“组件”和“更新日志”的菜单栏；其下方已打开“指南”弹出面板，其中有标题“学习工具包”，以及“安装”和“第一个应用”两个幽灵按钮" width="574" height="316">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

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

NewNavigationMenu 是一行链接和面板。Options.ID 会被 id 替换。使用 Into 可访问其\*NavigationMenu。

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

#### 方法

```go
func (n *NavigationMenu) Root() *Widget
```


要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNavigationMenu`，并使用上述任一名称。
