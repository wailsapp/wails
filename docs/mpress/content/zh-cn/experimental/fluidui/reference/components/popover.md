---
title: "弹出面板"
description: "弹出面板是在按钮旁边打开的小型面板，用于容纳少量交互式内容，例如简短的表单。它不是模态面板：点击其他位置或按 Escape 键即可将其关闭。"
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="“尺寸”按钮下方打开的弹出面板，其中包含“尺寸”标题、灰显提示以及宽度和高度两个输入框" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="“尺寸”按钮下方打开的弹出面板，其中包含“尺寸”标题、灰显提示以及宽度和高度两个输入框" width="473" height="351">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover 是锚定到 Options.AnchorID 的面板，由 Trigger 指定该面板的按钮打开。设置 Title 或 Description 后，其普通子项将排列在它们下方，间距为12px；使用 Bounds 放置的子项保持原位，其位置从面板的一角开始测量。

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions 用于相对于现有锚点定位弹出窗口。选项为零值时保留手动设置的 Bounds。Side/Align 默认为 bottom/center；SideOffset 为 nil 时使用4个逻辑像素，指向零值的指针则会移除间距。Start/end 遵循锚点的文本方向。Bounds.W 默认为288，自动高度会包围子项，并在底部留出17px 的内边距。Flex 尺寸可以覆盖这些大小。Parent 默认为锚点的父项；放置时可越过祖先元素的滚动裁剪区域。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 显示对话框或弹出面板，发出 OpenChange，并将焦点置于其第一个已启用的子项。关闭后会恢复之前的焦点。对话框会将键盘焦点限制在其中。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay 会关闭一个覆盖层及其所有嵌套的覆盖层和选择控件，而不会激活其下方的控件。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover`，并使用上面的任意名称。
