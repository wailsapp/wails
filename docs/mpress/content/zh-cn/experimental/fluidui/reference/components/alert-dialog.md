---
title: "警告对话框"
description: "警告对话框会要求用户确认无法撤销的操作。它是模态对话框，会忽略对话框外部的点击；当 CancelID 指定了其“取消”按钮时，焦点会置于该按钮上，因此按 Enter 键绝不会意外确认操作。"
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="打开的警告对话框询问“删除此项目？”，并警告此操作无法撤销，包含“取消”和“删除”按钮；对话框覆盖在变暗的窗口上，窗口中有一个“删除项目”按钮" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="打开的警告对话框询问“删除此项目？”，并警告此操作无法撤销，包含“取消”和“删除”按钮；对话框覆盖在变暗的窗口上，窗口中有一个“删除项目”按钮" width="840" height="324">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型的位置。

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("Project kept", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog(fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}).ID("cancel"),
				fluidui.NewButton("Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }})).ID("confirm-footer")).ID("confirm"))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(props AlertDialogProps, children ...Element) Element
```

NewAlertDialog 是一个确认对话框，包含标题、描述和按钮。如果未指定 FooterID，则唯一的一行会作为页脚，最后一行按钮也会作为页脚；没有指定行的按钮会自动获得一行。请参阅 AlertDialog。

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions 用于配置确认模态对话框。CancelID 用于标识接收初始焦点的已启用后代元素，不受插入顺序影响。如果没有可用的取消控件，焦点将置于模态对话框本身。按钮可以使用 CloseTarget 关闭对话框。在对话框外按下指针绝不会将其关闭。FooterID 可选地指定一个直接的 FlexKind 子元素；其响应式排列与 AlertDialogFooter 一致。Small 使用 shadcn 紧凑、居中的320px 变体。

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 显示对话框或弹出框，发出 OpenChange，并将焦点置于其第一个已启用的子元素。关闭后会恢复之前的焦点。对话框会将键盘焦点限制在其内部。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay 会关闭一个叠加层及其所有嵌套的叠加层和选择控件，同时不会激活其下方的控件。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog`，并使用上面的任意名称。
