---
title: "工具调用"
description: "工具调用是智能体工作中的一行：包含工具名称、单行摘要和状态。将其展开后，会显示输入和输出，并根据内容以 JSON、差异或代码形式着色。"
slug: "experimental/fluidui/reference/components/tool-call"
sourcePath: "experimental/fluidui/reference/components/tool-call.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tool-call-dark.webp?theme=dark" alt="四个工具调用行：已完成的 Read、已展开并显示彩色差异的 Edit、正在运行的 Bash 行，以及失败的 Bash 行" width="828" height="488">
<img src="/assets/fluidui/reference/tool-call-light.webp?theme=light" alt="四个工具调用行：已完成的 Read、已展开并显示彩色差异的 Edit、正在运行的 Bash 行，以及失败的 Bash 行" width="828" height="488">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func toolCallExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: fluidui.ToolCallSucceeded}),
		fluidui.NewToolCall(fluidui.ToolCallProps{
			Name: "Edit", Summary: "config.go, +2 -1", Status: fluidui.ToolCallSucceeded, Open: true,
			Output:         "@@ -10,3 +10,4 @@\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err",
			OutputLanguage: syntax.Diff,
		}).ID("edit"),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning}),
		fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: fluidui.ToolCallFailed}))
}
```

## API

### NewToolCall

```go
func NewToolCall(props ToolCallProps) Element
```

NewToolCall 是智能体单次工具调用所对应的行。折叠时，它只占一行：调用运行期间显示旋转指示器；调用成功或失败后显示勾号或叉号；此外还显示等宽字体的工具名称、弱化显示的摘要和一个 V 形图标。可使用指针、Enter 或 Space 将其展开，以便在只读的等宽字体块中显示 Input 和 Output；内容超出限定高度时可以滚动。失败调用的输出会以破坏性操作颜色加框。BindOpen 控制其展开和折叠，BindEnabled 控制是否禁用该行。使用 Into 可访问其\*ToolCall：

	var call *fluidui.ToolCall
	fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...",
		Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON}).Into(&call)
	// when the result arrives
	call.SetOutput(result)
	call.SetStatus(fluidui.ToolCallSucceeded)

### ToolCallProps

```go
type ToolCallProps struct {
	Name, Summary                 string
	Status                        ToolCallStatus
	Input, Output                 string
	InputLanguage, OutputLanguage syntax.Language
	Open, Quiet                   bool
	OnOpenChange                  func(bool)
}
```

ToolCallProps 用于配置 ToolCall。Name 是工具名称（如 Bash 或 Edit），为必填项。Summary 是关于本次调用的单行说明（如命令或文件），过长时会截短以适应可用空间。行展开时会显示 Input 和 Output，并且只在各自包含文本时显示；它们分别使用 InputLanguage 和 OutputLanguage 进行语法高亮：参数使用 syntax.JSON，编辑内容使用 syntax.Diff。Open 使该行初始处于展开状态。用户展开或折叠该行时，会调用 OnOpenChange。Quiet 会移除折叠行的卡片外观，但保留该行及其悬停效果，适用于包含大量调用的时间线；无论是否启用 Quiet，展开的行都会显示边框。

### ToolCallStatus

```go
type ToolCallStatus string
```

ToolCallStatus 表示智能体工具调用当前所处的状态。

```go
const (
	ToolCallRunning   ToolCallStatus = "running"
	ToolCallSucceeded ToolCallStatus = "succeeded"
	ToolCallFailed    ToolCallStatus = "failed"
)
```

空状态即 ToolCallRunning：调用在报告结果前始终处于运行状态。

### ToolCall

```go
type ToolCall struct {
	// contains filtered or unexported fields
}
```

ToolCall 表示智能体时间线中的一次工具调用：它是一个紧凑的行，展开后会显示输入内容和输出结果。

#### 方法

```go
func (c *ToolCall) Open() bool
```

Open 报告该行是否已展开。

```go
func (c *ToolCall) Output() string
```

Output 返回调用的输出。

```go
func (c *ToolCall) Root() *Widget
```

Root 返回该行的可折叠组件。

```go
func (c *ToolCall) SetOpen(open bool)
```

SetOpen 以与用户操作相同的方式展开或折叠该行，因此会调用 OnOpenChange。

```go
func (c *ToolCall) SetOutput(output string)
```

SetOutput 会在结果流式传入时替换输出；输出包含文本后即会显示。此方法会保持读者的滚动位置。

```go
func (c *ToolCall) SetStatus(status ToolCallStatus)
```

SetStatus 更改状态图标和无障碍名称。未知状态会被忽略。

```go
func (c *ToolCall) SetSummary(summary string)
```

SetSummary 替换单行摘要，例如在调用完成后显示“已更改 3 个文件”。

```go
func (c *ToolCall) Status() ToolCallStatus
```

Status 返回调用当前所处的状态。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToolCall`，并使用上面的任意名称。
