---
title: "组合框"
description: "组合框是带有建议列表的文本输入框；随着用户输入，列表会逐步缩小。它适合较长的列表，并且可以清除已选项。"
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="一个占位文本为“搜索框架”的组合框，其列表在下方展开，显示 Wails、Gio、Ebitengine 和 Fyne" width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="一个占位文本为“搜索框架”的组合框，其列表在下方展开，显示 Wails、Gio、Ebitengine 和 Fyne" width="487" height="315">
</figure>

## 示例

以下代码生成了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions 用于配置可编辑的单选组合框。Selected 是已确认的 Value，而 Query 是可编辑的标签。生成的 ID+"::input" 支持常规文本选择、编辑历史记录和剪贴板操作。调用 Add 后，请使用 setter，而不要直接为 Selected 或 Query 赋值。

筛选会保留选项顺序，并对标签和 Keywords 执行不区分大小写的子字符串匹配。Filter 可提供考虑区域设置的匹配方式或其他策略；默认方式不会复现 Intl.Collator 的区域设置规则。MaxHeight 限制可滚动列表的高度（默认为348个逻辑像素）。AutoHighlight 会在输入时选中第一个启用的结果；否则，只有方向键和指针移动才会高亮结果。默认情况下，导航会循环。

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption 表示一个选项。Value 必须非空且唯一；Text 默认为 Value。禁用的选项仍然可见，但无法选择。

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection 是已确认选项的不可变快照。清除后，两个字段均为空；高亮的结果不属于已选项。

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox 会打开锚定的列表，同时键盘焦点仍保留在其输入框中。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox`，并使用上面的任意名称。
