---
title: "命令"
description: "命令面板是用于搜索操作列表的搜索框。输入内容可筛选列表，使用方向键可在列表中移动，按 Enter 键可执行选中的操作。"
slug: "experimental/fluidui/reference/components/command"
sourcePath: "experimental/fluidui/reference/components/command.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/command-dark.webp?theme=dark" alt="一个命令面板，其中搜索框显示“输入命令或搜索”，并包含“文件”和“视图”两组操作，每个操作都带有对应的键盘快捷键" width="644" height="567">
<img src="/assets/fluidui/reference/command-light.webp?theme=light" alt="一个命令面板，其中搜索框显示“输入命令或搜索”，并包含“文件”和“视图”两组操作，每个操作都带有对应的键盘快捷键" width="644" height="567">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func commandExample() fluidui.Element {
	status := fluidui.NewText("Type to search, Enter to run", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewCommand(fluidui.CommandProps{
			Options: fluidui.CommandOptions{
				Placeholder: "Type a command or search...",
				EmptyText:   "No results found.",
				Groups: []fluidui.CommandGroup{
					{ID: "file", Heading: "File"},
					{ID: "view", Heading: "View", SeparatorBefore: true},
				},
				Items: []fluidui.CommandItem{
					{ID: "new", Text: "New file", Group: "file", Shortcut: "Ctrl+N"},
					{ID: "open", Text: "Open folder", Group: "file", Shortcut: "Ctrl+O"},
					{ID: "save", Text: "Save all", Group: "file", Shortcut: "Ctrl+Shift+S"},
					{ID: "sidebar", Text: "Toggle sidebar", Group: "view", Shortcut: "Ctrl+B"},
					{ID: "zoom", Text: "Zoom in", Group: "view", Keywords: []string{"bigger"}},
				},
			},
			OnSelect: func(selection fluidui.CommandSelection) { status.Widget.Text = "Ran " + selection.Text },
		}).WithWidth(fluidui.Px(420)),
		status)
}
```

## API

### NewCommand

```go
func NewCommand(props CommandProps) Element
```

### CommandProps

```go
type CommandProps struct {
	Options  CommandOptions
	Disabled bool
	OnChange func(CommandState)
	OnSelect func(CommandSelection)
}
```

### CommandOptions

```go
type CommandOptions struct {
	Items                                       []CommandItem
	Groups                                      []CommandGroup
	Query, Selected, Placeholder, EmptyText     string
	Loop, DisableFiltering                      bool
	DisablePointerSelection, DisableVimBindings bool
	Filter                                      func(value, search string, keywords []string) float64
	// contains filtered or unexported fields
}
```

CommandOptions 用于配置可搜索的操作列表。其生成的 InputKind 子项 ID+"::input" 负责获取键盘焦点，并支持常规文本编辑和剪贴板 API。Selected 是项目 ID。可以使用 SetCommandQuery 和 SetCommandSelected 更改 Query 和 Selected。Filter 对匹配项返回正分（分数越高，排序越靠前）；nil 使用 cmdk 的默认模糊匹配评分器。DisableFiltering 按声明顺序显示所有项目。

### CommandItem

```go
type CommandItem struct {
	ID, Text, Value, Group, Icon, Shortcut string
	Icons                                  IconSlots
	Keywords                               []string
	Disabled                               bool
	// PaintIcon draws custom content in the 16px icon slot. When present it
	// takes precedence over Icons.Leading and Icon and inherits clipping and opacity.
	PaintIcon func(*Renderer, Rect)
}
```

CommandItem 表示命令菜单中的一项操作。ID 在其所属菜单中必须唯一。Value 默认取 Text 的值；Keywords 是额外的搜索别名。Group 指定一个 CommandGroup ID；若为空，则表示该操作不属于任何组。Shortcut 仅为视觉提示，不是自动注册的全局键盘快捷键。

### CommandGroup

```go
type CommandGroup struct {
	ID, Heading     string
	SeparatorBefore bool
}
```

CommandGroup 为一组操作提供标题，并可选择在组前显示分隔线。没有查询时，各组保持声明顺序；筛选时，则根据组内匹配度最高的项目进行排序。筛选期间会隐藏分隔线。

### CommandSelection

```go
type CommandSelection struct {
	ID, Value, Text, Query string
}
```

按 Enter 键或完成一次项目点击时，会随 Commit 发出 CommandSelection。仅移动当前结果或编辑查询不会调用操作。

### CommandState

```go
type CommandState struct {
	Query, Selected string
	VisibleIDs      []string
}
```

查询或当前结果发生变化时，会随 Change 发出 CommandState。VisibleIDs 是按显示顺序排列的副本；已禁用的结果仍然可见。

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCommand`。
