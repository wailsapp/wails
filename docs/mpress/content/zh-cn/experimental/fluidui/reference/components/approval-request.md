---
title: "审批请求"
description: "审批请求会询问用户是否允许代理执行某项操作，例如运行命令、更改文件或使用某项权限。它会显示完整详情和原因，并提供“拒绝”“批准”，以及菜单中的“在此会话中始终允许”选项。"
slug: "experimental/fluidui/reference/components/approval-request"
sourcePath: "experimental/fluidui/reference/components/approval-request.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/approval-request-dark.webp?theme=dark" alt="命令审批卡片，其中以等宽字体显示 go test 命令及其原因，并显示一行“等待审批”状态，其中包含“拒绝”和“批准”按钮及“更多”菜单，下方还有一行状态信息" width="828" height="217">
<img src="/assets/fluidui/reference/approval-request-light.webp?theme=light" alt="命令审批卡片，其中以等宽字体显示 go test 命令及其原因，并显示一行“等待审批”状态，其中包含“拒绝”和“批准”按钮及“更多”菜单，下方还有一行状态信息" width="828" height="217">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可将其放在窗口树中任何接受该类型值的位置。

```go
func approvalRequestExample() fluidui.Element {
	status := fluidui.NewText("Waiting for a decision", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
			Kind:           fluidui.ApprovalCommand,
			Detail:         "go test ./pkg/config/... -run TestParseConfig -count=1",
			DetailLanguage: syntax.Shell,
			Reason:         "Run the config tests after the change",
			OnDecide:       func(value string) { status.Widget.Text = "Decision: " + value },
		}),
		status)
}
```

## API

### NewApprovalRequest

```go
func NewApprovalRequest(props ApprovalRequestProps) Element
```

NewApprovalRequest 是代理时间线中的一张卡片，用于请求用户允许某项操作：Detail 旁会显示对应 kind 的图标；Detail 会自动换行，超出限定高度后可滚动，并且可以选择和复制；其后依次显示 App 和 Reason；状态行显示“等待审批”，各个回答则以紧凑按钮呈现。淡淡的警告色调使其有别于周围的工具调用。

使用指针、Enter 或 Space 选择回答后，请求会进入忙碌状态，因而无法重复回答，并调用 OnDecide。代理收到回答后，SetDecision 会使卡片进入已处理状态：按钮消失，状态行显示结果，例如“已批准”。如果发送回答失败，SetBusy(false) 可让用户重新选择。使用 Into 可访问其\*ApprovalRequest：

	var request *fluidui.ApprovalRequest
	fluidui.NewApprovalRequest(fluidui.ApprovalRequestProps{
		Kind: fluidui.ApprovalCommand, Detail: "rm -rf ./build", DetailLanguage: syntax.Shell,
		Reason: "Clean the build folder before rebuilding",
		OnDecide: func(value string) {
			go func() {
				err := agent.Respond(id, value)
				view.Post(func() { // back on the UI thread
					if err != nil {
						request.SetBusy(false)
						return
					}
					request.SetDecision(value, "")
				})
			}()
		},
	}).Into(&request)

### ApprovalRequestProps

```go
type ApprovalRequestProps struct {
	Kind           ApprovalKind
	Detail         string
	DetailLanguage syntax.Language
	App, Reason    string
	Options        []ApprovalOption
	OnDecide       func(value string)
}
```

ApprovalRequestProps 用于配置 ApprovalRequest。Detail 是代理想要执行的操作：命令、路径或请求，以等宽字体完整显示，并使用 DetailLanguage 指定的语言进行高亮，例如命令可使用 syntax.Shell。App 表示发出请求的程序或工具，Reason 是代理给出的说明；二者仅在设置后显示。Options 是可选回答；为 nil 时，回答为“拒绝”“在此会话中始终允许”和“批准”。OnDecide 接收用户所选回答的 Value。

### ApprovalKind

```go
type ApprovalKind string
```

ApprovalKind 表示代理请求哪一类权限。它决定请求的图标以及辅助工具为该请求提供的名称。

```go
const (
	// ApprovalCommand asks to run a command. Its Detail is the command line.
	ApprovalCommand ApprovalKind = "command"
	// ApprovalFileChange asks to write a file. Its Detail is the path or a patch.
	ApprovalFileChange ApprovalKind = "file-change"
	// ApprovalFileRead asks to read a file. Its Detail is the path.
	ApprovalFileRead ApprovalKind = "file-read"
	// ApprovalPermission asks for anything else, such as access to a tool.
	ApprovalPermission ApprovalKind = "permission"
)
```

空 kind 表示 ApprovalPermission，即通用请求。

### ApprovalOption

```go
type ApprovalOption struct {
	Value, Label string
	Primary      bool
	Warning      string
}
```

ApprovalOption 是 ApprovalRequest 的一个回答。Value 是 OnDecide 接收的值，Label 是向用户显示的文本；二者均为必填项，且每个 Value 只能使用一次。Primary 标记大多数人会选择的回答，通常是“批准”：该回答会呈现为默认按钮，并且最多只能有一个选项为 primary。Warning 用于说明风险，例如“允许执行所有命令，直到退出”：该选项会显示警告标志，并将这段文本用作工具提示和无障碍说明。

Value 为 "decline"、"deny"、"reject" 或 "cancel" 的选项属于拒绝回答。拒绝回答和 primary 选项会作为按钮显示在请求的状态行中；选项超过两个时，其余选项会列在“更多”菜单下。被拒绝的请求会以叉号表示已处理。

### ApprovalRequest

```go
type ApprovalRequest struct {
	// contains filtered or unexported fields
}
```

ApprovalRequest 表示代理在其时间线中以内联方式请求权限，其中包含代理想要执行的操作以及用户可选择的回答。

#### 方法

```go
func (a *ApprovalRequest) Busy() bool
```

Busy 报告回答是否正在发送；发送期间按钮会被禁用。

```go
func (a *ApprovalRequest) Decision() string
```

Decision 返回请求处理完成时所采用的值；等待期间返回 ""。

```go
func (a *ApprovalRequest) Kind() ApprovalKind
```

Kind 返回请求所申请的权限类型。

```go
func (a *ApprovalRequest) Root() *Widget
```

Root 返回请求的卡片。

```go
func (a *ApprovalRequest) SetBusy(busy bool)
```

SetBusy 会在回答发送期间禁用所有回答，并在盾牌的位置显示加载指示器。用户作出选择后，请求会自行进入忙碌状态；如果发送回答失败，SetBusy(false) 可让用户重新选择。

```go
func (a *ApprovalRequest) SetDecision(value, label string)
```

SetDecision 使用一个回答使请求进入已处理状态：按钮消失，状态行在对勾旁显示 label；如果是拒绝回答，则在叉号旁显示（参见 ApprovalOption）。对于默认回答，空 label 会分别显示“已批准”“已拒绝”或“已在此会话中始终允许”；其他情况下则显示所选选项的标签。回答不必在此处给出：在输入区中给出的回答或从历史记录恢复的回答，都会以相同方式使请求进入已处理状态。SetDecision("", "") 会使请求恢复为等待状态。如果键盘焦点位于即将消失的按钮上，焦点会移至详情。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewApprovalRequest`，并使用上面的任意名称。
