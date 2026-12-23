---
title: "侧边栏"
description: "侧边栏是应用程序的主导航：它是一个目标位置列表，可选择添加页眉和页脚。侧边栏可折叠为图标，并会在窄窗口中移入抽屉式面板。"
slug: "experimental/fluidui/reference/components/sidebar"
sourcePath: "experimental/fluidui/reference/components/sidebar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sidebar-dark.webp?theme=dark" alt="一个标题为 Acme 的纵向侧边栏，其中列出了收件箱、项目、日历和设置，收件箱处于选中状态，页脚显示“已以 Alex 身份登录”；侧边是一行提示用户选择目标位置的文字" width="587" height="475">
<img src="/assets/fluidui/reference/sidebar-light.webp?theme=light" alt="一个标题为 Acme 的纵向侧边栏，其中列出了收件箱、项目、日历和设置，收件箱处于选中状态，页脚显示“已以 Alex 身份登录”；侧边是一行提示用户选择目标位置的文字" width="587" height="475">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以将其放在窗口树中任何接受该类型的位置。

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

NewSidebar 是一种可折叠导航，在窄窗口中会变为抽屉式面板。Options.ID 会被 id 替换。使用 Into 可访问其\*Sidebar。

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

SidebarOptions 将一个导航树与可选的页眉和页脚插槽组合起来。在窄视口中，同一个保留状态的树会移入模态 Sheet；移动后，输入值和选中的目标位置都会保留。Width 默认为256，CollapsedWidth 默认为56，Breakpoint 默认为768逻辑像素。

### SidebarItem

```go
type SidebarItem struct {
	Value, Text, Icon string
	Disabled          bool
}
```

SidebarItem 表示一个导航目标位置。Icon 是可选的简短字形标签，在折叠状态下使用；未提供时则使用 Text 的首字母。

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

#### 方法

```go
func (s *Sidebar) Open() error
```

Open 会展开桌面端导航栏；在移动端，它会打开模态面板，并将焦点移入其中已有的控件。

```go
func (s *Sidebar) Root() *Widget
```

```go
func (s *Sidebar) SetActive(value string) error
```

SetActive 会更改选中项，但不会调用导航操作回调。

```go
func (s *Sidebar) SetCollapsed(collapsed bool) error
```

```go
func (s *Sidebar) State() SidebarState
```

```go
func (s *Sidebar) Toggle() error
```

Toggle 会折叠桌面端导航栏，或者打开或关闭其移动端面板。

若要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSidebar`，并使用上述任意名称。
