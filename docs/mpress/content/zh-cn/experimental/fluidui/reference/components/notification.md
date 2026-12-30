---
title: "通知"
description: "通知是一种消息卡片，包含标题、说明和关闭控件。其严重性级别会赋予它专属的颜色和符号，因此不会仅依赖颜色来传达信息。"
slug: "experimental/fluidui/reference/components/notification"
sourcePath: "experimental/fluidui/reference/components/notification.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/notification-dark.webp?theme=dark" alt="三张堆叠的通知卡片：“更新已就绪”表示信息，“上传已完成”表示成功，“存储空间将满”表示警告；每张卡片都有符号和关闭按钮" width="644" height="390">
<img src="/assets/fluidui/reference/notification-light.webp?theme=light" alt="三张堆叠的通知卡片：“更新已就绪”表示信息，“上传已完成”表示成功，“存储空间将满”表示警告；每张卡片都有符号和关闭按钮" width="644" height="390">
</figure>

## 示例

这是绘制上图的代码。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func notificationExample() fluidui.Element {
	status := fluidui.NewText("Nothing dismissed yet", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(420)},
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Update ready", Description: "Restart to finish installing version 3.2.",
			Severity:  fluidui.ToneInfo,
			OnDismiss: func() { status.Widget.Text = "Dismissed" }}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Upload finished", Description: "12 photos were added to Holiday.", Severity: fluidui.ToneSuccess}),
		fluidui.NewNotification(fluidui.NotificationProps{
			Title: "Storage almost full", Description: "You have used 95% of your space.", Severity: fluidui.ToneWarning}),
		status)
}
```

## API

### NewNotification

```go
func NewNotification(props NotificationProps) Element
```

NewNotification 是一种内联通知，用于说明某项操作的结果，并带有表示其严重性级别的符号和关闭按钮。它与会一直保留的 Alert 不同，可以被关闭。Dismiss 会将其从布局和命中测试中隐藏，并在通过常规按钮激活方式关闭时调用 OnDismiss 一次。

### NotificationProps

```go
type NotificationProps struct {
	Title, Description string
	Severity           Tone
	OnDismiss          func()
}
```

NotificationProps 定义通知所表达的内容。Severity 可以是 ToneInfo（其零值也表示信息）、ToneSuccess、ToneWarning，或用于表示错误的 ToneDestructive；它会显示为专属的颜色和符号，因此不会仅依赖颜色来传达信息。

### Tone

```go
type Tone string
```

Tone 是组件的命名颜色，与其 Variant 无关，例如 Success 徽章、Warning 警告、Purple 开关和 Muted 文本。每种色调都有浅色值和深色值，取自当前主题。若要使用自定义颜色，请使用 Element.Color。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive 是主题的破坏性操作颜色，也就是每种皮肤在浅色和深色模式下 Destructive 按钮所使用的颜色；它用于错误状态，例如失败任务的 StatusDot。Tones 不会列出该色调，因为 Variant Destructive 已经能让控件采用这种外观。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted 是主题中较为柔和的文本颜色，每种皮肤的浅色和深色模式均有对应值。它用于文本和排版，没有可赋予控件的强调色。

```go
const ToneNone Tone = ""
```

```go
const TonePink Tone = "pink"
```

```go
const TonePurple Tone = "purple"
```

```go
const ToneSuccess Tone = "success"
```

```go
const ToneTeal Tone = "teal"
```

```go
const ToneWarning Tone = "warning"
```

若要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNotification`。
