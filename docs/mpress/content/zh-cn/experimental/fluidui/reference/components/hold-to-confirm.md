---
title: "按住以确认"
description: "“按住以确认”按钮可防止意外执行破坏性操作：用户必须使用指针或按住 Enter 或 Space，直至进度填充完成。提前松开会取消操作。"
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="一个红色的“删除项目”按钮，下方一行文字显示“按住以删除”" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="一个红色的“删除项目”按钮，下方一行文字显示“按住以删除”" width="263" height="137">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该对象的位置。

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm 创建一个具有按住确认行为的紧凑按钮。按钮将其可见文本用作无障碍名称，并添加有关使用指针、键盘和辅助技术激活按钮的说明。

生成的状态为内部状态；只挂载 Element 一次，并在 UI goroutine 上调用控制器方法。使用 Into 访问其\*HoldToConfirm。

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps 用于配置只有在持续按住后才会完成的破坏性操作或影响重大的操作。

Duration 默认为1.5秒。零值或负值会选择默认值；正的持续时间将完全按所提供的值使用。持续时间结束后，每次按住操作会运行一次 OnConfirm。如果在完成前松开指针或指针离开控件、松开相应按键、焦点移开，或者控件变为禁用、隐藏或加载状态，则 OnCancel 会运行一次。

Description 会覆盖无障碍描述。生成的描述会同时说明按住时长和取消行为。

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm 是一个保留的操作。Element 用于挂载它；Progress 和 Holding 为应用程序和测试公开实时状态。指针和键盘按住操作共用同一个 UI.AnimationTime 时钟，因此两者都会恰好在所配置的持续时间到达时完成。

指针：在控件内按住；指针离开控件边界或提前松开都会取消。键盘：聚焦控件并按住 Enter 或 Space；松开相应按键会取消。失去焦点、控件被禁用或祖先元素被隐藏也会取消。

按住时，可见反馈会从左向右填充按钮，并显示已经过的百分比。启用 UI.ReducedMotion 时，填充进度会按八分之一阶梯跳变，而不是连续移动，但按住时长和完成阈值保持不变。每次取消按住操作后，都会短暂显示“已取消”状态。辅助技术激活也会启动相同的按住计时器，而不会绕过它。

#### 方法

```go
func (h *HoldToConfirm) Holding() bool
```

Holding 报告当前是否正在使用指针或键盘执行按住操作。

```go
func (h *HoldToConfirm) Progress() float64
```

Progress 返回当前按住进度的比例，范围为\[0, 1]。操作确认时该值达到一，松开或取消后恢复为零。

```go
func (h *HoldToConfirm) Root() *Widget
```

Root 返回保留的按钮微件。

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm`。
