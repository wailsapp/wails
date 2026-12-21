---
title: "工作组"
description: "工作组将一连串工具调用折叠为一行，例如“运行了 2 条命令并读取了 2 个文件”，展开后即可查看这些调用。工作运行期间，该行会显示流光效果。"
slug: "experimental/fluidui/reference/components/work-group"
sourcePath: "experimental/fluidui/reference/components/work-group.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/work-group-dark.webp?theme=dark" alt="一个已折叠的工作组，显示“运行了 2 条命令并读取了 2 个文件”；其下方是一个已展开且正在运行的工作组，其中显示一项已完成的 Read 和一项正在运行的 go test" width="794" height="222">
<img src="/assets/fluidui/reference/work-group-light.webp?theme=light" alt="一个已折叠的工作组，显示“运行了 2 条命令并读取了 2 个文件”；其下方是一个已展开且正在运行的工作组，其中显示一项已完成的 Read 和一项正在运行的 go test" width="794" height="222">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func workGroupExample() fluidui.Element {
	step := func(id, name, summary string) fluidui.Element {
		return fluidui.NewToolCall(fluidui.ToolCallProps{Name: name, Summary: summary, Status: fluidui.ToolCallSucceeded, Quiet: true}).ID(id)
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
			step("d1", "Read", "config.go"), step("d2", "Read", "config_test.go"),
			step("d3", "Bash", "go test ./..."), step("d4", "Bash", "go vet ./...")),
		fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test ./...", Active: true, Open: true},
			step("l1", "Read", "main.go"),
			fluidui.NewToolCall(fluidui.ToolCallProps{Name: "Bash", Summary: "go test ./...", Status: fluidui.ToolCallRunning, Quiet: true})))
}
```

## API

### NewWorkGroup

```go
func NewWorkGroup(props WorkGroupProps, entries ...Element) Element
```

NewWorkGroup 将各个条目（即代理执行的步骤，例如 ToolCall 行）折叠到单行摘要和 V 形箭头下。可通过指针、Enter 键或 Space 键展开并列出这些条目。只有一个条目的组没有内容可折叠，因此只显示该条目；当第二个条目加入时，摘要行才会出现。代理工作期间，Append 会添加条目。使用 Into 可访问其\*WorkGroup：

	var work *fluidui.WorkGroup
	fluidui.NewWorkGroup(fluidui.WorkGroupProps{Summary: "Running go test", Active: true}, read, test).Into(&work)
	// when the run ends
	work.SetActive(false)
	work.SetSummary("Ran 1 command and read 1 file")

### WorkGroupProps

```go
type WorkGroupProps struct {
	Summary              string
	Active, Failed, Open bool
	OnOpenChange         func(bool)
}
```

WorkGroupProps 用于配置 WorkGroup。Summary 是代表已折叠条目的行：条目完成后可显示“运行了3条命令并读取了2个文件”等摘要；Active 为 true 时，则可显示“正在运行 go test”等当前步骤。Active 会让流光扫过摘要。若组中最近的步骤失败，Failed 会将摘要显示为错误样式。Open 使组初始处于展开状态。用户展开或折叠组时会调用 OnOpenChange。

### WorkGroup

```go
type WorkGroup struct {
	// contains filtered or unexported fields
}
```

WorkGroup 将代理连续执行的步骤（通常是 ToolCall 行）折叠到一行简洁的摘要下，使一长串操作读起来如同寥寥数句。

#### 方法

```go
func (g *WorkGroup) Active() bool
```

Active 报告组是否显示有正在进行的工作。

```go
func (g *WorkGroup) Append(entries ...Element) error
```

代理继续执行步骤时，Append 会在组末尾添加条目。

```go
func (g *WorkGroup) Len() int
```

Len 报告组中包含的条目数。

```go
func (g *WorkGroup) Open() bool
```

Open 报告组是否列出了其条目。只有一个条目的组始终会显示该条目。

```go
func (g *WorkGroup) Root() *Widget
```

Root 返回组的可折叠控件。

```go
func (g *WorkGroup) SetActive(active bool)
```

SetActive 启动或停止摘要上的流光效果。非活动组不会请求任何帧。

```go
func (g *WorkGroup) SetFailed(failed bool)
```

SetFailed 将摘要设为错误样式，或恢复原样。

```go
func (g *WorkGroup) SetOpen(open bool)
```

SetOpen 像用户操作一样展开或折叠组，因此会调用 OnOpenChange。

```go
func (g *WorkGroup) SetSummary(summary string)
```

SetSummary 替换摘要行。

```go
func (g *WorkGroup) Summary() string
```

Summary 返回代表已折叠条目的行。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewWorkGroup`，并指定上文中的任意名称。
