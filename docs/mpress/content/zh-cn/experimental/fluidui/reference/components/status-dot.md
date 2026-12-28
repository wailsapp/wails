---
title: "状态点"
description: "状态点是一个彩色小圆点，用于表示某项内容正在运行、状态正常、运行失败或已离线。由于仅靠颜色不足以传达状态，其 Label 会为屏幕阅读器提供状态名称，并显示为工具提示。"
slug: "experimental/fluidui/reference/components/status-dot"
sourcePath: "experimental/fluidui/reference/components/status-dot.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/status-dot-dark.webp?theme=dark" alt="四行内容，每行都有一个彩色圆点和一个标签：琥珀色圆点表示“构建正在运行”，绿色表示“测试已通过”，红色表示“部署失败”，灰色表示“代理已离线”" width="191" height="191">
<img src="/assets/fluidui/reference/status-dot-light.webp?theme=light" alt="四行内容，每行都有一个彩色圆点和一个标签：琥珀色圆点表示“构建正在运行”，绿色表示“测试已通过”，红色表示“部署失败”，灰色表示“代理已离线”" width="191" height="191">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受此类型的位置。

```go
func statusDotExample() fluidui.Element {
	dot := func(id string, props fluidui.StatusDotProps, label string) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewStatusDot(props).ID(id), fluidui.NewText(label, fluidui.TextProps{}).ID(id+"-label")).ID(id + "-row")
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 10},
		dot("running", fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}, "Build running"),
		dot("passed", fluidui.StatusDotProps{Tone: fluidui.ToneSuccess, Label: "Passed"}, "Tests passed"),
		dot("failed", fluidui.StatusDotProps{Tone: fluidui.ToneDestructive, Label: "Failed"}, "Deploy failed"),
		dot("offline", fluidui.StatusDotProps{Tone: fluidui.ToneMuted, Label: "Offline"}, "Agent offline"))
}
```

## API

### NewStatusDot

```go
func NewStatusDot(props StatusDotProps) Element
```

NewStatusDot 是一个直径为8px、颜色由 props.Tone 决定的圆形指示器。它会在行内垂直居中，位于其所说明的文本旁边。使用 Into 可访问其\*StatusDot。

	var agent *fluidui.StatusDot
	fluidui.FlexRow(
		fluidui.NewStatusDot(fluidui.StatusDotProps{Tone: fluidui.ToneWarning, Pulse: true, Label: "Running"}).Into(&agent),
		fluidui.Text("Claude Code"),
	).Gap(8)
	// when it finishes
	agent.SetPulse(false)
	agent.SetTone(fluidui.ToneSuccess)

### StatusDotProps

```go
type StatusDotProps struct {
	Tone Tone
	// Pulse fades the dot in and out, for something in progress. With
	// reduced motion the dot stays solid.
	Pulse bool
	Label string
}
```

StatusDotProps 用于配置 StatusDot。Tone 指定其颜色：对于正在运行的代理，使用 ToneWarning 并启用 Pulse；对于空闲代理，使用 ToneSuccess；对于错误，使用 ToneDestructive；对于离线状态，使用 ToneMuted。ToneNone 同样使用柔和色。Label 表示圆点的含义，但圆点本身不会显示它：它既是无障碍名称，也是工具提示。没有 Label 的圆点仅作装饰。

### Tone

```go
type Tone string
```

Tone 是组件的命名颜色，与其 Variant 无关，例如 Success 徽章、Warning 警告、Purple 开关和 Muted 文本。每种色调都有浅色值和深色值，并根据当前主题选用。若要使用自定义颜色，请使用 Element.Color。

```go
const ToneDestructive Tone = "destructive"
```

ToneDestructive 是主题中的破坏性操作颜色，也就是每种皮肤在浅色和深色模式下 Destructive 按钮所使用的颜色。它适用于错误状态，例如任务失败时的 StatusDot。Tones 不会列出它，因为 Destructive Variant 已经能让控件采用这种外观。

```go
const ToneInfo Tone = "info"
```

```go
const ToneMuted Tone = "muted"
```

ToneMuted 是主题中较为低调的文本颜色，每种皮肤的浅色和深色模式分别提供相应取值。它用于文本和排版，不提供可供控件使用的强调色。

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

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewStatusDot`。
