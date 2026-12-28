---
title: "抽屉面板"
description: "抽屉面板是一种从窗口一侧滑入的面板，用于设置等次要任务，页面会保留在其后方。它是模态面板，可通过 Escape 键、关闭按钮或点击外部区域关闭。"
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="变暗的窗口上方打开了一个位于右侧、标题为“设置”的抽屉面板，其中包含说明、显示名称输入框、已开启的“电子邮件通知”开关和“保存更改”按钮" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="变暗的窗口上方打开了一个位于右侧、标题为“设置”的抽屉面板，其中包含说明、显示名称输入框、已开启的“电子邮件通知”开关和“保存更改”按钮" width="475" height="475">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}).ID("open"),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("notify"),
				fluidui.NewText("Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("Save changes", fluidui.ButtonProps{CloseTarget: "settings"}).ID("save"))).ID("settings"))
}
```

## API

### NewSheet

```go
func NewSheet(props SheetProps, children ...Element) Element
```

NewSheet 是一个从窗口一侧滑入的面板。其普通子项以16px 的间距堆叠在标题和说明下方；当子项高度超过可用空间时，可以滚动。如果最后一个子项是一行按钮，或者是 FooterID 指定的子项，它就会作为底部的页脚。将滚动区域命名为 Options.ContentID 可自行排列内容，也可以使用 Bounds 精确放置子项。

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions 控制一个锚定到视口的模态面板。Side 默认为右侧。Extent 是可选的宽度（左侧/右侧）或高度（顶部/底部）；值为零时，使用 shadcn 的响应式侧边宽度或水平抽屉面板的内容高度。FooterID 可选择指定一个直接的 FlexKind 子项。子项以8px 的间距纵向排列，页脚与抽屉面板各边保持16px 的距离。Text 和 Content 提供标题和说明；如要使用自定义标题区子项，请省略它们。普通子项的坐标从单线边框内侧开始计算。

### SheetSide

```go
type SheetSide string
```

SheetSide 表示抽屉面板所附着的视口边缘。

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay 显示对话框或弹出层，发出 OpenChange，并将焦点置于其第一个已启用的子项。关闭后会恢复之前的焦点。对话框会将键盘焦点限制在其内部。

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay 会关闭一个叠加层及其所有嵌套的叠加层和选择控件，而不会激活其下方的控件。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet`，并使用上面的任意名称。
