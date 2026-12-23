---
title: "对话框"
description: "对话框是显示在应用程序之上的窗口，关闭前会一直保持焦点。将对话框指定为按钮的 Trigger，即可通过该按钮打开它；按 Escape 键、单击关闭按钮，或将其指定为按钮的 CloseTarget，均可关闭它。单击对话框外部也会将其关闭，除非设置了 StayOpen。"
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="一个标题为“编辑个人资料”的已打开对话框，其中包含说明、文本输入框和“完成”按钮；对话框显示在变暗的窗口上方，窗口中可见用于打开它的“打开对话框”按钮" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="一个标题为“编辑个人资料”的已打开对话框，其中包含说明、文本输入框和“完成”按钮；对话框显示在变暗的窗口上方，窗口中可见用于打开它的“打开对话框”按钮" width="840" height="319">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog 在视口中居中显示。其普通子项组成垂直内容堆栈，间距为16px。ContentID 用于选择自定义内容容器；FooterID 将指定名称的页脚置于该堆栈之外。如果未指定 FooterID，且最后一个子项是一行按钮，则该子项会作为页脚。ManualPosition 按所提供的值使用 children 和 Bounds。

对话框的高度由标题、内容和页脚的总高度决定，但最多不超过窗口高度减去16px 边距。超过该高度后，内容会在 ID 为 ID::scroll 的滚动区域内滚动，该 ID 会成为 Options.ContentID，而标题和页脚保持不动。若为对话框设置 Height，则改用该值作为其高度。

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions 使用 shadcn 的居中、相对于视口的定位方式。从640px 断点开始，默认宽度上限为512px；低于该断点时，两侧各保留16px 边距。Height 包含页眉、子项和可选的 FooterID 弹性子项。ContentID 可选择性地指定一个直接的弹性子项或滚动区域子项；该子项会填满页眉与页脚之间的空间，两侧内边距为24px，间距为16px。自身未设置 Height 的滚动区域会采用其所含内容的高度，对话框也会随之增高，但最多不超过窗口高度减去16px 边距；超过该高度后，滚动区域会滚动，而页眉和页脚保持不动。若设置了对话框的 Height、MinHeight、MaxHeight 或 Bounds 高度，则改由该值设定其高度。对话框打开期间，如果其内容高度发生变化，对话框会以自身中心为基准平滑过渡到新尺寸。与抽屉和警告对话框一样，子项坐标从边框内侧开始计算。ManualPosition 会保留所提供的 Bounds 和相对于祖先项的坐标。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 显示对话框或弹出框，触发 OpenChange，并将焦点移至其第一个已启用的子项。关闭后会恢复先前的焦点。对话框会将键盘焦点限制在其内部。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog`，并使用上面的任意名称。
